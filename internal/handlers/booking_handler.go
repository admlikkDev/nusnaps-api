package handlers

import (
	"backend/config"
	"backend/internal/models"
	"backend/internal/utils"
	"net/http"
	"os"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/midtrans/midtrans-go"
	"github.com/midtrans/midtrans-go/snap"
)

type CreateBookingInput struct {
	MachineID   uint   `json:"machine_id" binding:"required"`
	ActiveAt    string `json:"active_at" binding:"required"` // Format RFC3339: "2026-11-20T14:00:00+07:00"
	PrintCopies *int   `json:"print_copies"`                 // Opsional, jika kosong otomatis 2
	RedeemCode  string `json:"redeem_code"`                  // Opsional, user kirim kode string-nya
}

func CreateBooking(c *gin.Context) {
	var input CreateBookingInput
	if err := c.ShouldBindJSON(&input); err != nil {
		utils.HandleError(c, err)
		return
	}

	// 1. Parse waktu active_at & hitung otomatis deactive_at (+10 menit)
	activeAt, err := time.Parse(time.RFC3339, input.ActiveAt)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"status": "error",
			"error":  "Format active_at harus ISO8601/RFC3339 (contoh: 2026-11-20T14:00:00+07:00)",
		})
		return
	}
	deactiveAt := activeAt.Add(10 * time.Minute)

	// 2. Cek apakah mesin ada & aktif
	var machine models.Machine
	if err := config.DB.First(&machine, input.MachineID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"status": "error", "error": "Mesin tidak ditemukan"})
		return
	}
	if machine.IsActive != nil && !*machine.IsActive {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "error": "Mesin sedang tidak aktif"})
		return
	}

	// 3. Cek bentrok jadwal di mesin tersebut pada jam yang dipilih
	var conflictCount int64
	config.DB.Model(&models.Booking{}).
		Where("machine_id = ? AND status != ? AND payment_status != ?", input.MachineID, "cancelled", "expired").
		Where("active_at < ? AND deactive_at > ?", deactiveAt, activeAt).
		Count(&conflictCount)

	if conflictCount > 0 {
		c.JSON(http.StatusConflict, gin.H{
			"status": "error",
			"error":  "Slot jam tersebut sudah dibooking orang lain",
		})
		return
	}

	// 4. Hitung total harga (Harga Mesin + Extra Print Copies)
	copies := 2
	if input.PrintCopies != nil && *input.PrintCopies >= 2 {
		copies = *input.PrintCopies
	}
	extraCopiesPrice := (copies - 2) * 5000
	totalPrice := machine.Price + extraCopiesPrice

	// 5. Cek & terapkan Redeem Code jika diisi
	var redeemCodeID *uint
	if input.RedeemCode != "" {
		var redeem models.RedeemCode
		if err := config.DB.Where("code = ?", input.RedeemCode).First(&redeem).Error; err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"status": "error", "error": "Kode redeem tidak valid"})
			return
		}
		if (redeem.IsActive != nil && !*redeem.IsActive) || redeem.UsedCount >= redeem.MaxUses {
			c.JSON(http.StatusBadRequest, gin.H{"status": "error", "error": "Kode redeem sudah habis atau tidak aktif"})
			return
		}

		// Potong harga sesuai tipe diskon
		if redeem.DiscountType == "percentage" {
			discount := (totalPrice * redeem.DiscountValue) / 100
			totalPrice -= discount
		} else {
			// Default fixed nominal
			totalPrice -= redeem.DiscountValue
		}
		if totalPrice < 0 {
			totalPrice = 0
		}

		redeemCodeID = &redeem.ID
		// Tambah used_count
		config.DB.Model(&redeem).Update("used_count", redeem.UsedCount+1)
	}

	// 6. Buat booking_code acak & siapkan objek Booking
	bookingCode := "NS-" + utils.GenerateRandomString(6)

	booking := models.Booking{
		BookingCode:   bookingCode,
		MachineID:     input.MachineID,
		RedeemCodeID:  redeemCodeID,
		TotalPrice:    totalPrice,
		PrintCopies:   copies,
		PaymentMethod: "qris",
		PaymentStatus: "pending",
		Status:        "booked",
		ActiveAt:      activeAt,
		DeactiveAt:    deactiveAt,
	}

	// 7. Request URL Pembayaran QRIS ke Midtrans Snap
	var s snap.Client
	s.New(os.Getenv("MIDTRANS_SERVER_KEY"), midtrans.Sandbox)

	snapReq := &snap.Request{
		TransactionDetails: midtrans.TransactionDetails{
			OrderID:  bookingCode,
			GrossAmt: int64(totalPrice),
		},
		EnabledPayments: []snap.SnapPaymentType{
			"other_qris",
		},
	}

	snapResp, midtransErr := s.CreateTransaction(snapReq)
	if midtransErr != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"status": "error",
			"error":  "Gagal membuat transaksi Midtrans: " + midtransErr.Message,
		})
		return
	}

	booking.PaymentURL = snapResp.RedirectURL

	// 8. Simpan ke database
	if err := config.DB.Create(&booking).Error; err != nil {
		utils.HandleError(c, err)
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"status": "created",
		"data":   booking,
	})
}

func GetAvailableSlots(c *gin.Context) {
	machineID := c.Query("machine_id")
	dateStr := c.Query("date") // Format: "2026-11-20"

	loc, _ := time.LoadLocation("Asia/Jakarta")
	startOfDay, err := time.ParseInLocation("2006-01-02", dateStr, loc)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "error": "Format date harus YYYY-MM-DD"})
		return
	}

	// Ambil semua booking aktif di tanggal & mesin tersebut
	var existingBookings []models.Booking
	endOfDay := startOfDay.Add(24 * time.Hour)
	config.DB.Where("machine_id = ? AND status != ? AND payment_status != ?", machineID, "cancelled", "expired").
		Where("active_at >= ? AND active_at < ?", startOfDay, endOfDay).
		Find(&existingBookings)

	// Generate slot setiap 10 menit dari jam 10:00 sampai 21:00
	var slots []gin.H
	current := startOfDay.Add(10 * time.Hour)
	closeTime := startOfDay.Add(21 * time.Hour)

	for current.Before(closeTime) {
		slotEnd := current.Add(10 * time.Minute)
		isAvailable := true

		for _, b := range existingBookings {
			if b.ActiveAt.Before(slotEnd) && b.DeactiveAt.After(current) {
				isAvailable = false
				break
			}
		}

		slots = append(slots, gin.H{
			"time":         current.Format("15:04"),
			"active_at":    current.Format(time.RFC3339),
			"deactive_at":  slotEnd.Format(time.RFC3339),
			"is_available": isAvailable,
		})
		current = slotEnd
	}

	c.JSON(http.StatusOK, gin.H{
		"status": "success",
		"data":   slots,
	})
}

func MidtransNotification(c *gin.Context) {
	var notificationPayload map[string]interface{}
	if err := c.ShouldBindJSON(&notificationPayload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error"})
		return
	}

	orderID, _ := notificationPayload["order_id"].(string)
	transactionStatus, _ := notificationPayload["transaction_status"].(string)

	var booking models.Booking
	if err := config.DB.Where("booking_code = ?", orderID).First(&booking).Error; err != nil {
		// Tetap balas 200 OK agar tombol "Test notification URL" di Midtrans sukses
		c.JSON(http.StatusOK, gin.H{
			"status":  "ignored",
			"message": "Order ID tidak ditemukan (kemungkinan test notification)",
		})
		return
	}

	now := time.Now()
	if transactionStatus == "settlement" || transactionStatus == "capture" {
		booking.PaymentStatus = "paid"
		booking.PaidAt = &now
	} else if transactionStatus == "expire" {
		booking.PaymentStatus = "expired"
		booking.Status = "cancelled"
	} else if transactionStatus == "cancel" || transactionStatus == "deny" {
		booking.PaymentStatus = "failed"
		booking.Status = "cancelled"
	}

	config.DB.Save(&booking)
	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}