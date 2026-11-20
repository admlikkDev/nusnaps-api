package handlers

import (
	"backend/config"
	"backend/internal/models"
	"backend/internal/utils"
	"encoding/json"
	"mime/multipart"
	"os"
	"path/filepath"
	"strings"

	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/datatypes"
)

type FrameInput struct {
	Name     string                `form:"name" binding:"required"`
	Image    *multipart.FileHeader `form:"image" binding:"required"`
	IsActive *bool                 `form:"is_active" binding:"required"`
	Size     string                `form:"size" binding:"required"`
}

type FrameInputUpdate struct {
	Name     string                `form:"name"`
	Slots    string                `form:"slots"`
	IsActive *bool                 `form:"is_active"`
	Image    *multipart.FileHeader `form:"image"`
	Size     string                `form:"size"`
}

func CreateFrame(c *gin.Context) {
	var input FrameInput
	if err := c.ShouldBind(&input); err != nil {
		utils.HandleError(c, err)
		return
	}

	// 2. Validasi ekstensi file gambar (biasanya frame photobooth pakai .png transparan)
	ext := strings.ToLower(filepath.Ext(input.Image.Filename))
	if ext != ".png" && ext != ".jpg" && ext != ".jpeg" && ext != ".webp" {
		c.JSON(http.StatusBadRequest, gin.H{
			"status": "error",
			"error":  "Format gambar frame harus .png, .jpg, .jpeg, atau .webp",
		})
		return
	}

	// 3. Buat folder khusus frame jika belum ada
	uploadDir := "./public/uploads/frames"
	if err := os.MkdirAll(uploadDir, os.ModePerm); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"status": "error",
			"error":  "Gagal menyiapkan folder upload",
		})
		return
	}

	// 4. Generate nama file unik & simpan ke disk
	newFileName := utils.GenerateRandomString(12) + ext
	savePath := filepath.Join(uploadDir, newFileName)

	if err := c.SaveUploadedFile(input.Image, savePath); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"status": "error",
			"error":  "Gagal menyimpan file gambar frame",
		})
		return
	}

	frame := models.Frame{
		Name:     input.Name,
		ImageUrl: "/uploads/frames/" + newFileName,
		IsActive: input.IsActive,
		Size:     input.Size,
	}

	if err := config.DB.Create(&frame).Error; err != nil {
		os.Remove(savePath)
		utils.HandleError(c, err)
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"status": "success",
		"data":   frame,
	})
}

func GetAllFrames(c *gin.Context) {
	var frames []models.Frame

	if err := config.DB.Find(&frames).Error; err != nil {
		utils.HandleError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status": "success",
		"data":   frames,
	})
}

func GetDetailFrame(c *gin.Context) {
	id := c.Param("id")
	var frame models.Frame

	if err := config.DB.First(&frame, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"status":  "error",
			"message": "Data frame tidak ditemukan.",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status": "success",
		"data":   frame,
	})
}

func DeleteFrame(c *gin.Context) {
	id := c.Param("id")
	var frame models.Frame

	if err := config.DB.First(&frame, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"status":  "error",
			"message": "Data frame tidak ditemukan.",
		})
		return
	}

	filepath := filepath.Join("./public", frame.ImageUrl)
	_ = os.Remove(filepath)

	config.DB.Delete(&frame)
	c.JSON(http.StatusOK, gin.H{
		"status":  "success",
		"message": "Data frame berhasil dihapus",
	})
}

func UpdateFrame(c *gin.Context) {
	id := c.Param("id")
	var frame models.Frame

	if err := config.DB.First(&frame, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"status": "error", "error": "Data frame tidak ditemukan"})
		return
	}

	var input FrameInputUpdate
	if err := c.ShouldBind(&input); err != nil {
		utils.HandleError(c, err)
		return
	}

	// Siapkan wadah data yang akan di-update sekaligus
	updateData := models.Frame{
		Name:     input.Name,
		IsActive: input.IsActive,
		Size:     input.Size,
	}

	// Proses khusus 1: Jika ada slots baru, validasi & masukkan ke wadah
	if input.Slots != "" {
		if !json.Valid([]byte(input.Slots)) {
			c.JSON(http.StatusBadRequest, gin.H{"status": "error", "error": "Format slots tidak valid"})
			return
		}
		updateData.Slots = datatypes.JSON(input.Slots)
	}

	// Proses khusus 2: Jika ada gambar baru, simpan file & masukkan path-nya ke wadah
	if input.Image != nil {
		ext := strings.ToLower(filepath.Ext(input.Image.Filename))
		if ext != ".png" && ext != ".jpg" && ext != ".jpeg" && ext != ".webp" {
			c.JSON(http.StatusBadRequest, gin.H{"status": "error", "error": "Format gambar tidak didukung"})
			return
		}

		newFileName := utils.GenerateRandomString(12) + ext
		savePath := filepath.Join("./public/uploads/frames", newFileName)

		if err := c.SaveUploadedFile(input.Image, savePath); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"status": "error", "error": "Gagal menyimpan gambar"})
			return
		}

		_ = os.Remove(filepath.Join("./public", frame.ImageUrl))
		updateData.ImageUrl = "/uploads/frames/" + newFileName
	}

	// Langsung update sekaligus dengan .Updates()!
	if err := config.DB.Model(&frame).Updates(updateData).Error; err != nil {
		utils.HandleError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status": "updated",
		"data":   frame,
	})
}
