package handlers

import (
	"backend/config"
	"backend/internal/models"
	"backend/internal/utils"
	"crypto/sha512"
	"fmt"
	"github.com/gin-gonic/gin"
	"github.com/midtrans/midtrans-go"
	"github.com/midtrans/midtrans-go/snap"
	"gorm.io/gorm"
	"net/http"
	"os"
	"strings"
	"time"
)

type CheckRedeemInput struct {
	Code       string `json:"code" binding:"required"`
	TotalPrice int    `json:"total_price" binding:"required"`
}

func GetAllBooking(c *gin.Context) {
	ReleaseExpiredBookings()
	var bookings []models.Booking

	if err := config.DB.Order("created_at DESC").Find(&bookings).Error; err != nil {
		utils.HandleError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status": "success",
		"data":   bookings,
	})
}

func DeleteBooking(c *gin.Context) {
	id := c.Param("id")
	var booking models.Booking
	if err := config.DB.First(&booking, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"status": "error", "error": "Booking tidak ditemukan"})
		return
	}

	err := config.DB.Transaction(func(tx *gorm.DB) error {
		// 1. Hapus data antrean yang terhubung dengan booking_id ini
		if err := tx.Where("booking_id = ?", booking.ID).Delete(&models.Queue{}).Error; err != nil {
			return err
		}

		// 2. (Opsional) Hapus juga data di tabel reports jika ikut dibatalkan
		if err := tx.Where("booking_id = ?", booking.ID).Delete(&models.Report{}).Error; err != nil {
			return err
		}

		// 3. Hapus data booking utamanya
		if err := tx.Delete(&booking).Error; err != nil {
			return err
		}

		return nil
	})

	if err != nil {
		utils.HandleError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":  "success",
		"message": "Booking dan antrean terkait berhasil dihapus",
	})
}

// Endpoint baru untuk tombol "Cek / Confirm Kode" di Frontend
func CheckRedeemCode(c *gin.Context) {
	var input CheckRedeemInput
	if err := c.ShouldBindJSON(&input); err != nil {
		utils.HandleError(c, err)
		return
	}

	code := strings.ToUpper(strings.TrimSpace(input.Code))
	var redeem models.RedeemCode
	if err := config.DB.Where("code = ?", code).First(&redeem).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"status": "error", "error": "Kode redeem tidak ditemukan"})
		return
	}

	if (redeem.IsActive != nil && !*redeem.IsActive) || redeem.UsedCount >= redeem.MaxUses {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "error": "Kode redeem sudah habis atau tidak aktif"})
		return
	}

	discountAmount := 0
	if redeem.DiscountType == "percentage" {
		discountAmount = (input.TotalPrice * redeem.DiscountValue) / 100
	} else {
		discountAmount = redeem.DiscountValue
	}

	finalPrice := input.TotalPrice - discountAmount
	if finalPrice < 0 {
		finalPrice = 0
		discountAmount = input.TotalPrice
	}

	c.JSON(http.StatusOK, gin.H{
		"status": "success",
		"data": gin.H{
			"code":            redeem.Code,
			"discount_type":   redeem.DiscountType,
			"discount_value":  redeem.DiscountValue,
			"discount_amount": discountAmount,
			"final_price":     finalPrice,
		},
	})
}

type CreateBookingInput struct {
	MachineID     uint   `json:"machine_id" binding:"required"`
	PrintCopies   *int   `json:"print_copies"`
	RedeemCode    string `json:"redeem_code"`
	PaymentMethod string `json:"payment_method"` // "qris" atau "cash"
	UserID        *uint  `json:"user_id"`
}

// Helper: Bebaskan booking QRIS pending > 2 menit & kembalikan kuota redeem
func ReleaseExpiredBookings() {
	cutoff := time.Now().Add(-2 * time.Minute)
	var expiredList []models.Booking
	config.DB.Where("payment_status = ? AND status = ? AND created_at <= ?", "pending", "booked", cutoff).
		Find(&expiredList)

	for _, b := range expiredList {
		config.DB.Model(&b).Updates(map[string]interface{}{
			"payment_status": "expired",
			"status":         "cancelled",
		})
		if b.RedeemCodeID != nil {
			config.DB.Model(&models.RedeemCode{}).
				Where("id = ? AND used_count > 0", *b.RedeemCodeID).
				Update("used_count", gorm.Expr("used_count - 1"))
		}
	}
}

func CreateBooking(c *gin.Context) {
	ReleaseExpiredBookings()

	var input CreateBookingInput
	if err := c.ShouldBindJSON(&input); err != nil {
		utils.HandleError(c, err)
		return
	}

	method := strings.ToLower(strings.TrimSpace(input.PaymentMethod))
	if method == "" {
		method = "qris"
	}
	if method != "qris" && method != "cash" {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "error": "payment_method harus 'qris' atau 'cash'"})
		return
	}

	var machine models.Machine
	if err := config.DB.First(&machine, input.MachineID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"status": "error", "error": "Mesin tidak ditemukan"})
		return
	}
	if !machine.IsActive {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "error": "Mesin sedang tidak aktif"})
		return
	}

	copies := 2
	if input.PrintCopies != nil && *input.PrintCopies >= 2 {
		copies = *input.PrintCopies
	}
	totalPrice := int(machine.Price) + (copies-2)*5000

	var redeemCodeID *uint
	if input.RedeemCode != "" {
		code := strings.ToUpper(strings.TrimSpace(input.RedeemCode))
		var redeem models.RedeemCode
		if err := config.DB.Where("code = ?", code).First(&redeem).Error; err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"status": "error", "error": "Kode redeem tidak valid"})
			return
		}
		if (redeem.IsActive != nil && !*redeem.IsActive) || redeem.UsedCount >= redeem.MaxUses {
			c.JSON(http.StatusBadRequest, gin.H{"status": "error", "error": "Kode redeem sudah habis atau tidak aktif"})
			return
		}

		if redeem.DiscountType == "percentage" {
			totalPrice -= (totalPrice * redeem.DiscountValue) / 100
		} else {
			totalPrice -= redeem.DiscountValue
		}
		if totalPrice < 0 {
			totalPrice = 0
		}

		redeemCodeID = &redeem.ID
		config.DB.Model(&redeem).Update("used_count", redeem.UsedCount+1)
	}

	now := time.Now()
	duration := machine.SlotDuration
	if duration <= 0 {
		duration = 10
	}

	bookingCode := "NS-" + utils.GenerateRandomString(6)
	booking := models.Booking{
		BookingCode:   bookingCode,
		MachineID:     input.MachineID,
		RedeemCodeID:  redeemCodeID,
		TotalPrice:    totalPrice,
		PrintCopies:   copies,
		PaymentMethod: method,
		PaymentStatus: "pending",
		Status:        "booked",
		ActiveAt:      now,
		DeactiveAt:    now.Add(time.Duration(duration) * time.Minute),
	}

	var actorUserID *uint = input.UserID
	if uidVal, exists := c.Get("user_id"); exists {
		if uidUint, ok := uidVal.(uint); ok {
			actorUserID = &uidUint
		} else if uidFloat, ok := uidVal.(float64); ok {
			u := uint(uidFloat)
			actorUserID = &u
		}
	}

	// 1. Jika totalPrice == 0 (Gratis 100% dari kode promo), langsung lunas & buat Queue + Report
	if totalPrice == 0 {
		booking.PaymentStatus = "paid"
		booking.PaidAt = &now

		err := config.DB.Transaction(func(tx *gorm.DB) error {
			if err := tx.Create(&booking).Error; err != nil {
				return err
			}
			return finalizePaidBooking(tx, &booking, actorUserID)
		})
		if err != nil {
			utils.HandleError(c, err)
			return
		}

		c.JSON(http.StatusCreated, gin.H{
			"status":  "created",
			"message": "Sesi gratis terdaftar, antrean & laporan otomatis dibuat",
			"data":    booking,
		})
		return
	}

	// 2. Jika metode pembayaran CASH, simpan sebagai PENDING sampai dikonfirmasi kasir/owner
	if method == "cash" {
		booking.PaymentStatus = "pending"
		booking.Status = "booked"

		if err := config.DB.Create(&booking).Error; err != nil {
			utils.HandleError(c, err)
			return
		}

		c.JSON(http.StatusCreated, gin.H{
			"status":     "created",
			"expires_in": 120,
			"message":    "Booking cash dibuat, silakan lakukan pembayaran ke kasir dalam 2 menit",
			"data":       booking,
		})
		return
	}

	// 3. Jika metode pembayaran QRIS, buat transaksi Midtrans Snap (batas bayar 2 menit)
	var s snap.Client
	s.New(os.Getenv("MIDTRANS_SERVER_KEY"), midtrans.Sandbox)

	snapReq := &snap.Request{
		TransactionDetails: midtrans.TransactionDetails{
			OrderID:  bookingCode,
			GrossAmt: int64(totalPrice),
		},
		EnabledPayments: []snap.SnapPaymentType{"other_qris"},
		Expiry: &snap.ExpiryDetails{
			StartTime: now.Format("2006-01-02 15:04:05 -0700"),
			Unit:      "minute",
			Duration:  2,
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
	if err := config.DB.Create(&booking).Error; err != nil {
		utils.HandleError(c, err)
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"status":     "created",
		"expires_in": 120,
		"snap_token": snapResp.Token,
		"data":       booking,
	})
}

func finalizePaidBooking(tx *gorm.DB, booking *models.Booking, userID *uint) error {
	var existingQueue models.Queue
	if err := tx.Where("booking_id = ?", booking.ID).First(&existingQueue).Error; err == nil {
		return nil
	}

	// Gunakan FixedZone WIB (+7) agar tidak panic di Windows jika tzdata tidak terinstall
	loc, err := time.LoadLocation("Asia/Jakarta")
	if err != nil || loc == nil {
		loc = time.FixedZone("WIB", 7*3600)
	}
	queueDate := time.Now().In(loc).Format("2006-01-02")

	var maxQueue int
	tx.Model(&models.Queue{}).
		Where("machine_id = ? AND queue_date = ?", booking.MachineID, queueDate).
		Select("COALESCE(MAX(queue_number), 0)").
		Scan(&maxQueue)

	queue := models.Queue{
		BookingID:   booking.ID,
		MachineID:   booking.MachineID,
		QueueNumber: maxQueue + 1,
		QueueDate:   queueDate,
		Status:      "waiting",
	}
	if err := tx.Create(&queue).Error; err != nil {
		fmt.Println("[ERROR CREATE QUEUE]:", err)
		return err
	}

	report := models.Report{
		Type:        "income",
		Price:       booking.TotalPrice,
		Description: fmt.Sprintf("Sesi %s (%s) - %d cetak", booking.BookingCode, strings.ToUpper(booking.PaymentMethod), booking.PrintCopies),
		BookingID:   &booking.ID,
		UserID:      userID,
	}
	if err := tx.Create(&report).Error; err != nil {
		fmt.Println("[ERROR CREATE REPORT]:", err)
		return err
	}

	return nil
}

func MidtransNotification(c *gin.Context) {
	var payload map[string]interface{}
	if err := c.ShouldBindJSON(&payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "error": "Payload tidak valid"})
		return
	}

	fmt.Println("[MIDTRANS WEBHOOK MASUK]:", payload)

	orderID, _ := payload["order_id"].(string)
	statusCode, _ := payload["status_code"].(string)
	grossAmount, _ := payload["gross_amount"].(string)
	signatureKey, _ := payload["signature_key"].(string)
	transactionStatus, _ := payload["transaction_status"].(string)

	// Verifikasi Signature Key hanya jika MIDTRANS_SERVER_KEY terisi di env
	serverKey := strings.TrimSpace(os.Getenv("MIDTRANS_SERVER_KEY"))
	if serverKey != "" && signatureKey != "" {
		rawSignature := orderID + statusCode + grossAmount + serverKey
		expectedSignature := fmt.Sprintf("%x", sha512.Sum512([]byte(rawSignature)))
		if signatureKey != expectedSignature {
			fmt.Printf("[MIDTRANS SIGNATURE MISMATCH] got: %s | expected: %s | raw: %s\n", signatureKey, expectedSignature, rawSignature)
			c.JSON(http.StatusUnauthorized, gin.H{"status": "error", "error": "Signature tidak valid"})
			return
		}
	}

	var booking models.Booking
	if err := config.DB.Where("booking_code = ?", orderID).First(&booking).Error; err != nil {
		c.JSON(http.StatusOK, gin.H{
			"status":  "ignored",
			"message": "Order ID tidak ditemukan",
		})
		return
	}

	now := time.Now()
	if transactionStatus == "settlement" || transactionStatus == "capture" {
		err := config.DB.Transaction(func(tx *gorm.DB) error {
			booking.PaymentStatus = "paid"
			booking.Status = "booked"
			booking.PaidAt = &now
			if err := tx.Save(&booking).Error; err != nil {
				return err
			}
			return finalizePaidBooking(tx, &booking, nil)
		})
		if err != nil {
			fmt.Println("[MIDTRANS TX ERROR]:", err)
			c.JSON(http.StatusInternalServerError, gin.H{"status": "error", "error": err.Error()})
			return
		}
		fmt.Println("[MIDTRANS SUKSES] Booking paid + Queue & Report dibuat untuk:", orderID)
	} else if transactionStatus == "expire" || transactionStatus == "cancel" || transactionStatus == "deny" {
		if booking.PaymentStatus != "expired" {
			booking.PaymentStatus = "expired"
			if transactionStatus != "expire" {
				booking.PaymentStatus = "failed"
			}
			booking.Status = "cancelled"
			config.DB.Save(&booking)

			if booking.RedeemCodeID != nil {
				config.DB.Model(&models.RedeemCode{}).
					Where("id = ? AND used_count > 0", *booking.RedeemCodeID).
					Update("used_count", gorm.Expr("used_count - 1"))
			}
		}
	}

	c.JSON(http.StatusOK, gin.H{"status": "ok"})
}

func ConfirmBookingPayment(c *gin.Context) {
	bookingCode := c.Param("code")

	var booking models.Booking
	if err := config.DB.Where("booking_code = ?", bookingCode).First(&booking).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"status": "error", "error": "Booking tidak ditemukan"})
		return
	}

	if booking.PaymentStatus == "expired" || booking.Status == "cancelled" {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "error": "Booking sudah kedaluwarsa (melebihi 2 menit)"})
		return
	}

	if booking.PaymentStatus == "paid" {
		c.JSON(http.StatusOK, gin.H{"status": "success", "data": booking})
		return
	}

	// Ambil ID Kasir/Owner jika dikonfirmasi lewat dashboard admin
	var actorUserID *uint
	if uidVal, exists := c.Get("user_id"); exists {
		if uidUint, ok := uidVal.(uint); ok {
			actorUserID = &uidUint
		} else if uidFloat, ok := uidVal.(float64); ok {
			u := uint(uidFloat)
			actorUserID = &u
		}
	}

	now := time.Now()
	err := config.DB.Transaction(func(tx *gorm.DB) error {
		booking.PaymentStatus = "paid"
		booking.Status = "booked"
		booking.PaidAt = &now
		if err := tx.Save(&booking).Error; err != nil {
			return err
		}
		return finalizePaidBooking(tx, &booking, actorUserID)
	})

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"status": "error", "error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":  "success",
		"message": "Pembayaran dikonfirmasi, antrean & laporan berhasil dibuat",
		"data":    booking,
	})
}
