package handlers

import (
	"backend/config"
	"backend/internal/models"
	"backend/internal/utils"
	"encoding/json"
	"net/http"
	"path/filepath"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/datatypes"
)

func GetAllFrames(c *gin.Context) {
	var frames []models.Frame
	if err := config.DB.Order("created_at DESC").Find(&frames).Error; err != nil {
		utils.HandleError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status": "success",
		"data":   frames,
	})
}

func CreateFrame(c *gin.Context) {
	name := c.PostForm("name")
	if name == "" {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "error": "Nama frame wajib diisi"})
		return
	}

	file, err := c.FormFile("image")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "error": "File gambar frame (PNG) wajib diunggah"})
		return
	}

	filename := strconv.FormatInt(time.Now().UnixNano(), 10) + filepath.Ext(file.Filename)
	savePath := filepath.Join("public/uploads", "frames", filename)
	if err := c.SaveUploadedFile(file, savePath); err != nil {
		utils.HandleError(c, err)
		return
	}

	isActive := c.DefaultPostForm("is_active", "true") == "true"
	slotsRaw := c.DefaultPostForm("slots", "[]")

	frame := models.Frame{
		Name:     name,
		ImageUrl: "/uploads/frames/" + filename,
		Slots:    datatypes.JSON(slotsRaw), // String JSON array: [{"x":10,"y":15,"w":80,"h":25}]
		IsActive: &isActive,
	}

	if err := config.DB.Create(&frame).Error; err != nil {
		utils.HandleError(c, err)
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"status":  "created",
		"message": "Frame berhasil ditambahkan",
		"data":    frame,
	})
}

func GetDetailFrame(c *gin.Context) {
	id := c.Param("id")
	var frame models.Frame

	if err := config.DB.Where("id = ?", id).First(&frame).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"status": "error",
			"message": "Frame tidak ditemukan.",
		})
		return
	} 

	c.JSON(http.StatusOK, gin.H{
		"status": "success",
		"data": frame,
	})
}

type UpdateFrameInput struct {
	Name     *string `json:"name"`
	IsActive *bool   `json:"is_active"`
	Slots    any     `json:"slots"` // Menerima array object [{x, y, w, h}] atau string JSON
}

func UpdateFrame(c *gin.Context) {
	id := c.Param("id")
	var frame models.Frame
	if err := config.DB.First(&frame, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"status": "error", "error": "Frame tidak ditemukan"})
		return
	}

	var input UpdateFrameInput
	if err := c.ShouldBindJSON(&input); err != nil {
		utils.HandleError(c, err)
		return
	}

	updates := map[string]interface{}{}
	if input.Name != nil {
		updates["name"] = *input.Name
	}
	if input.IsActive != nil {
		updates["is_active"] = *input.IsActive
	}
	if input.Slots != nil {
		switch v := input.Slots.(type) {
		case string:
			updates["slots"] = v
		default:
			bytes, err := json.Marshal(v)
			if err == nil {
				updates["slots"] = string(bytes)
			}
		}
	}

	if err := config.DB.Model(&frame).Updates(updates).Error; err != nil {
		utils.HandleError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":  "success",
		"message": "Frame & koordinat slot berhasil diperbarui",
		"data":    frame,
	})
}

func DeleteFrame(c *gin.Context) {
	id := c.Param("id")
	var frame models.Frame
	if err := config.DB.First(&frame, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"status": "error", "error": "Frame tidak ditemukan"})
		return
	}

	if err := config.DB.Delete(&frame).Error; err != nil {
		utils.HandleError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "success", "message": "Frame berhasil dihapus"})
}