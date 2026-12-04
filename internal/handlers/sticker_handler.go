package handlers

import (
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"backend/config"
	"backend/internal/models"
	"github.com/gin-gonic/gin"
	// Sesuaikan import config & models project kamu
)

// GET /api/stickers (bisa filter ?category=cute atau ?active=true)
func GetAllStickers(c *gin.Context) {
	var stickers []models.Sticker
	query := config.DB.Order("id DESC")

	if category := strings.TrimSpace(c.Query("category")); category != "" && category != "all" {
		query = query.Where("category = ?", category)
	}
	if activeOnly := c.Query("active"); activeOnly == "true" {
		query = query.Where("is_active = ?", true)
	}

	if err := query.Find(&stickers).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"status":  "error",
			"message": "Gagal mengambil data stiker.",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status": "success",
		"data":   stickers,
	})
}

// POST /api/stickers (multipart/form-data: name, category, is_active, image)
func CreateSticker(c *gin.Context) {
	name := strings.TrimSpace(c.PostForm("name"))
	category := strings.TrimSpace(c.DefaultPostForm("category", "general"))
	isActiveStr := c.DefaultPostForm("is_active", "true")
	isActive := isActiveStr == "true" || isActiveStr == "1"

	if name == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"status":  "error",
			"message": "Nama stiker wajib diisi.",
		})
		return
	}

	file, err := c.FormFile("image")
	if err != nil || file == nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"status":  "error",
			"message": "File gambar stiker (.png) wajib diunggah.",
		})
		return
	}

	uploadDir := filepath.Join("public", "uploads", "stickers")
	if err := os.MkdirAll(uploadDir, os.ModePerm); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"status":  "error",
			"message": "Gagal membuat direktori upload stiker.",
		})
		return
	}

	filename := "sticker_" + strconv.FormatInt(time.Now().UnixNano(), 10) + filepath.Ext(file.Filename)
	savePath := filepath.Join(uploadDir, filename)
	if err := c.SaveUploadedFile(file, savePath); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"status":  "error",
			"message": "Gagal menyimpan file stiker.",
		})
		return
	}

	sticker := models.Sticker{
		Name:     name,
		Category: category,
		ImageUrl: "/uploads/stickers/" + filename,
		IsActive: isActive,
	}

	if err := config.DB.Create(&sticker).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"status":  "error",
			"message": "Gagal menyimpan data stiker ke database.",
		})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"status":  "success",
		"message": "Stiker berhasil ditambahkan.",
		"data":    sticker,
	})
}

// PUT /api/stickers/:id (Update nama, kategori, status aktif, dan gambar opsional)
func UpdateSticker(c *gin.Context) {
	id := c.Param("id")
	var sticker models.Sticker
	if err := config.DB.First(&sticker, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"status":  "error",
			"message": "Stiker tidak ditemukan.",
		})
		return
	}

	if name := strings.TrimSpace(c.PostForm("name")); name != "" {
		sticker.Name = name
	}
	if category := strings.TrimSpace(c.PostForm("category")); category != "" {
		sticker.Category = category
	}
	if isActiveStr := c.PostForm("is_active"); isActiveStr != "" {
		sticker.IsActive = isActiveStr == "true" || isActiveStr == "1"
	}

	// Jika admin mengunggah file gambar pengganti
	if file, err := c.FormFile("image"); err == nil && file != nil {
		uploadDir := filepath.Join("public", "uploads", "stickers")
		_ = os.MkdirAll(uploadDir, os.ModePerm)

		filename := "sticker_" + strconv.FormatInt(time.Now().UnixNano(), 10) + filepath.Ext(file.Filename)
		savePath := filepath.Join(uploadDir, filename)
		if err := c.SaveUploadedFile(file, savePath); err == nil {
			// Hapus file lama
			oldFile := filepath.Join("public", filepath.FromSlash(sticker.ImageUrl))
			_ = os.Remove(oldFile)
			sticker.ImageUrl = "/uploads/stickers/" + filename
		}
	}

	if err := config.DB.Save(&sticker).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"status":  "error",
			"message": "Gagal memperbarui data stiker.",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":  "success",
		"message": "Stiker berhasil diperbarui.",
		"data":    sticker,
	})
}

// DELETE /api/stickers/:id
func DeleteSticker(c *gin.Context) {
	id := c.Param("id")
	var sticker models.Sticker
	if err := config.DB.First(&sticker, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"status":  "error",
			"message": "Stiker tidak ditemukan.",
		})
		return
	}

	// Hapus file fisik dari folder public/uploads/stickers
	oldFile := filepath.Join("public", filepath.FromSlash(sticker.ImageUrl))
	_ = os.Remove(oldFile)

	if err := config.DB.Delete(&sticker).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"status":  "error",
			"message": "Gagal menghapus stiker.",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":  "success",
		"message": "Stiker berhasil dihapus.",
	})
}
