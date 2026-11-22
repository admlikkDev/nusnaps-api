package handlers

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	// Sesuaikan import path config & models dengan nama module go.mod kamu
	"backend/config"
	"backend/internal/models"
)

// GET /api/filters (Bisa difilter ?active_only=true untuk sisi kiosk user)
func GetFilters(c *gin.Context) {
	var filters []models.Filter
	query := config.DB.Order("id asc")

	if c.Query("active_only") == "true" {
		query = query.Where("is_active = ?", true)
	}

	if err := query.Find(&filters).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"status": "error", "message": "Gagal mengambil data filter"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status": "success",
		"data":   filters,
	})
}

// POST /api/filters
func CreateFilter(c *gin.Context) {
	var input struct {
		Name      string `json:"name" binding:"required"`
		CssFilter string `json:"css_filter" binding:"required"`
		IsActive  *bool  `json:"is_active"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "Nama dan CSS filter wajib diisi"})
		return
	}

	isActive := true
	if input.IsActive != nil {
		isActive = *input.IsActive
	}

	filter := models.Filter{
		Name:      strings.TrimSpace(input.Name),
		CssFilter: strings.TrimSpace(input.CssFilter),
		IsActive:  isActive,
	}

	if err := config.DB.Create(&filter).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"status": "error", "message": "Gagal menyimpan filter"})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"status":  "success",
		"message": "Filter berhasil ditambahkan",
		"data":    filter,
	})
}

// PUT /api/filters/:id
func UpdateFilter(c *gin.Context) {
	id := c.Param("id")
	var filter models.Filter

	if err := config.DB.First(&filter, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"status": "error", "message": "Filter tidak ditemukan"})
		return
	}

	var input struct {
		Name      string `json:"name"`
		CssFilter string `json:"css_filter"`
		IsActive  *bool  `json:"is_active"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "Format data tidak valid"})
		return
	}

	if strings.TrimSpace(input.Name) != "" {
		filter.Name = strings.TrimSpace(input.Name)
	}
	if strings.TrimSpace(input.CssFilter) != "" {
		filter.CssFilter = strings.TrimSpace(input.CssFilter)
	}
	if input.IsActive != nil {
		filter.IsActive = *input.IsActive
	}

	if err := config.DB.Save(&filter).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"status": "error", "message": "Gagal memperbarui filter"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":  "success",
		"message": "Filter berhasil diperbarui",
		"data":    filter,
	})
}

// DELETE /api/filters/:id
func DeleteFilter(c *gin.Context) {
	id := c.Param("id")
	if err := config.DB.Delete(&models.Filter{}, id).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"status": "error", "message": "Gagal menghapus filter"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":  "success",
		"message": "Filter berhasil dihapus",
	})
}