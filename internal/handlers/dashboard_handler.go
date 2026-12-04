package handlers

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"backend/config"
	"backend/internal/models"
)

type DashboardSummary struct {
	TodayIncome     int64 `json:"today_income"`
	MonthIncome     int64 `json:"month_income"`
	MonthExpend     int64 `json:"month_expend"`
	TodaySessions   int64 `json:"today_sessions"`
	TodayPrints     int64 `json:"today_prints"`
	ActiveMachines  int64 `json:"active_machines"`
	TotalMachines   int64 `json:"total_machines"`
	WaitingQueues   int64 `json:"waiting_queues"`
}

type ChartPoint struct {
	Date     string `json:"date"`
	Income   int64  `json:"income"`
	Expend   int64  `json:"expend"`
	Sessions int64  `json:"sessions"`
}

type MachineLiveStatus struct {
	ID                 uint       `json:"id"`
	Name               string     `json:"name"`
	Price              int64      `json:"price"`
	IsActive           bool       `json:"is_active"`
	IsBusy             bool       `json:"is_busy"`
	CurrentBookingCode string     `json:"current_booking_code"`
	DeactiveAt         *time.Time `json:"deactive_at"`
}

type PopularItem struct {
	ID         uint   `json:"id"`
	Name       string `json:"name"`
	UsageCount int64  `json:"usage_count"`
}

type PopularStats struct {
	TopFrames  []PopularItem `json:"top_frames"`
	TopFilters []PopularItem `json:"top_filters"`
}

func GetDashboard(c *gin.Context) {
	db := config.DB
	now := time.Now()

	// Batas waktu hari ini & awal bulan ini (WIB / sesuai timezone server)
	startOfToday := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	endOfToday := startOfToday.Add(24 * time.Hour)
	startOfMonth := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())

	var summary DashboardSummary

	// 1. Pendapatan Hari Ini (dari tabel reports type = 'income')
	db.Model(&models.Report{}).
		Select("COALESCE(SUM(price), 0)").
		Where("type = ? AND created_at >= ? AND created_at < ?", "income", startOfToday, endOfToday).
		Scan(&summary.TodayIncome)

	// 2. Pendapatan & Pengeluaran Bulan Ini
	db.Model(&models.Report{}).
		Select("COALESCE(SUM(price), 0)").
		Where("type = ? AND created_at >= ?", "income", startOfMonth).
		Scan(&summary.MonthIncome)

	db.Model(&models.Report{}).
		Select("COALESCE(SUM(price), 0)").
		Where("type = ? AND created_at >= ?", "expend", startOfMonth).
		Scan(&summary.MonthExpend)

	// 3. Sesi Booking Terbayar Hari Ini & Total Cetak
	db.Model(&models.Booking{}).
		Where("payment_status = ? AND created_at >= ? AND created_at < ?", "paid", startOfToday, endOfToday).
		Count(&summary.TodaySessions)

	db.Model(&models.Booking{}).
		Select("COALESCE(SUM(print_copies), 0)").
		Where("payment_status = ? AND created_at >= ? AND created_at < ?", "paid", startOfToday, endOfToday).
		Scan(&summary.TodayPrints)

	// 4. Status Mesin & Antrean Booth Menunggu
	db.Model(&models.Machine{}).Count(&summary.TotalMachines)
	db.Model(&models.Machine{}).Where("is_active = ?", true).Count(&summary.ActiveMachines)

	db.Model(&models.Booking{}).
		Where("payment_status = ? AND status IN ?", "paid", []string{"booked", "waiting"}).
		Count(&summary.WaitingQueues)

	// 5. Data Grafik 7 Hari Terakhir
	var chart []ChartPoint
	for i := 6; i >= 0; i-- {
		dayStart := startOfToday.AddDate(0, 0, -i)
		dayEnd := dayStart.Add(24 * time.Hour)

		var inc, exp, sess int64
		db.Model(&models.Report{}).
			Select("COALESCE(SUM(price), 0)").
			Where("type = ? AND created_at >= ? AND created_at < ?", "income", dayStart, dayEnd).
			Scan(&inc)

		db.Model(&models.Report{}).
			Select("COALESCE(SUM(price), 0)").
			Where("type = ? AND created_at >= ? AND created_at < ?", "expend", dayStart, dayEnd).
			Scan(&exp)

		db.Model(&models.Booking{}).
			Where("payment_status = ? AND created_at >= ? AND created_at < ?", "paid", dayStart, dayEnd).
			Count(&sess)

		chart = append(chart, ChartPoint{
			Date:     dayStart.Format("2006-01-02"),
			Income:   inc,
			Expend:   exp,
			Sessions: sess,
		})
	}

	// 6. Monitor Live Mesin
	var machines []models.Machine
	db.Order("id ASC").Find(&machines)

	var machinesLive []MachineLiveStatus
	for _, m := range machines {
		var activeBooking models.Booking
		err := db.Where("machine_id = ? AND payment_status = ? AND active_at <= ? AND deactive_at >= ?", m.ID, "paid", now, now).
			Order("id DESC").
			First(&activeBooking).Error

		isBusy := err == nil && activeBooking.ID != 0
		var deactivePtr *time.Time
		if isBusy {
			t := activeBooking.DeactiveAt
			deactivePtr = &t
		}

		machinesLive = append(machinesLive, MachineLiveStatus{
			ID:                 m.ID,
			Name:               m.Name,
			Price:              int64(m.Price),
			IsActive:           m.IsActive,
			IsBusy:             isBusy,
			CurrentBookingCode: activeBooking.BookingCode,
			DeactiveAt:         deactivePtr,
		})
	}

	// 7. Top 3 Frame & Filter Terpopuler
	var topFrames []PopularItem
	db.Table("bookings").
		Select("frames.id, frames.name, COUNT(bookings.id) as usage_count").
		Joins("JOIN frames ON frames.id = bookings.frame_id").
		Where("bookings.payment_status = ?", "paid").
		Group("frames.id, frames.name").
		Order("usage_count DESC").
		Limit(3).
		Scan(&topFrames)

	var topFilters []PopularItem
	db.Table("bookings").
		Select("filters.id, filters.name, COUNT(bookings.id) as usage_count").
		Joins("JOIN filters ON filters.id = bookings.filter_id").
		Where("bookings.payment_status = ?", "paid").
		Group("filters.id, filters.name").
		Order("usage_count DESC").
		Limit(3).
		Scan(&topFilters)

	// 8. 6 Transaksi Booking Terbaru
	var recentBookings []models.Booking
	db.Order("created_at DESC").Limit(6).Find(&recentBookings)

	c.JSON(http.StatusOK, gin.H{
		"status": "success",
		"data": gin.H{
			"summary":       summary,
			"chart":         chart,
			"machines_live": machinesLive,
			"popular": PopularStats{
				TopFrames:  topFrames,
				TopFilters: topFilters,
			},
			"recent_bookings": recentBookings,
		},
	})
}