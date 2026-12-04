package handlers

import (
	"backend/config"
	"backend/internal/models"
	// "backend/internal/utils"
	"github.com/gin-gonic/gin"
	"net/http"
)

func GetAllAttachments(c *gin.Context) {
	var galleries []models.Gallery
	if err := config.DB.Preload("Booking").Preload("Attachment").Find(&galleries).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"status":  "error",
			"message": "Gagal mengambil data gallery.",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status": "success",
		"data":   galleries,
	})
}

func GetAttachmentById(c *gin.Context) {
	id := c.Param("id")
	var gallery models.Gallery
	if err := config.DB.Preload("Booking").Preload("Attachment").First(&gallery, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"status":  "error",
			"message": "Data attachment dengan id " + id + " tidak ada.",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status": "success",
		"data":   gallery,
	})
}

func GetAttachmentByCodeBooking(c *gin.Context) {
	code := c.Param("code")

	var booking models.Booking
	if err := config.DB.Where("booking_code = ?", code).First(&booking).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"status":  "error",
			"message": "Data booking dengan code " + code + " tidak ditemukan.",
		})
		return
	}

	var attachment models.Attachments
	if err := config.DB.Where("booking_id = ?", booking.ID).Preload("Booking").First(&attachment).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"status":  "error",
			"message": "Data attachment dengan id " + string(attachment.ID) + " tidak ditemukan.",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status": "success",
		"data":   attachment,
	})
}
