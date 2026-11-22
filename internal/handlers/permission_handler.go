package handlers

import (
	"backend/config"
	"backend/internal/models"
	"backend/internal/utils"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

type PermissionInput struct {
	BookingCode string `json:"booking_code" binding:"required"`
	IsPublic    *bool  `json:"is_public" binding:"required"`
}

func CreatePermission(c *gin.Context) {
	var input PermissionInput
	if err := c.ShouldBindJSON(&input); err != nil {
		utils.HandleError(c, err)
		return
	}

	code := strings.ToUpper(strings.TrimSpace(input.BookingCode))

	var booking models.Booking
	if err := config.DB.Where("booking_code = ?", code).First(&booking).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"status":  "error",
			"message": "Kode booking tidak ditemukan.",
		})
		return
	}

	// Gunakan map agar GORM tidak menyisipkan nilai 0 pada kolom foreign key lain
	galleryData := map[string]interface{}{
		"booking_id": booking.ID,
		"is_public":  *input.IsPublic,
	}

	if err := config.DB.Model(&models.Gallery{}).Create(galleryData).Error; err != nil {
		utils.HandleError(c, err)
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"status":  "success",
		"message": "Permission galeri berhasil disimpan.",
		"data":    galleryData,
	})
}