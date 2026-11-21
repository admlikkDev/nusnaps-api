package handlers

import (
	"backend/config"
	"backend/internal/models"
	"backend/internal/utils"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

type BookingCodeInput struct {
	BookingCode string `json:"booking_code" binding:"required"`
} 

func CheckBookingCode(c *gin.Context) {
	var input BookingCodeInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"status": "error",
			"error": "Kode Booking wajib diisi.",
		})
		return
	}

	code := strings.ToUpper(strings.TrimSpace(input.BookingCode))

	var booking models.Booking

	if err := config.DB.Where("booking_code = ?", code).First(&booking).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"status": "error",
			"message": "Kode booking tidak ditemukan.",
		})
		return
	}

	if booking.PaymentStatus != "paid" {
		c.JSON(http.StatusBadRequest, gin.H{
			"status": "error",
			"message": "Kode booking belum dibayar atau sudah kedaluwarsa.",
		})
	}

	var queue models.Queue
	if err := config.DB.Where("booking_id = ?", booking.ID).First(&queue).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"status":  "error",
			"message": "Antrean dengan kode booking tersebut tidak ada.",
		})
		return
	}

	if queue.Status == "in_progress" || queue.Status == "done" {
		c.JSON(http.StatusBadRequest, gin.H{
			"status":  "error",
			"message": "Kode booking sudah digunakan atau sesi sedang berlangsung.",
		})
		return
	}

	if err := config.DB.Model(&queue).Update("status", "in_progress").Error; err != nil {
		utils.HandleError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status": "success",
		"message": booking,
	})
}