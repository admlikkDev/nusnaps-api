package handlers

import (
	"backend/config"
	"backend/internal/models"
	"backend/internal/utils"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/datatypes"
)
type BookingCodeInput struct {
	BookingCode string `json:"booking_code" binding:"required"`
}

func CheckBookingCode(c *gin.Context) {
	var input BookingCodeInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"status": "error",
			"error":  "Kode Booking wajib diisi.",
		})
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

	if booking.PaymentStatus != "paid" {
		c.JSON(http.StatusBadRequest, gin.H{
			"status":  "error",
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
		"status":  "success",
		"message": booking,
	})
}

type FrameSelectionInput struct {
	FrameId string `json:"frame_id" binding:"required"`
}

func FrameSelection(c *gin.Context) {
	machineParam := c.Param("machine")
	codeParam := c.Param("code")

	var machine models.Machine
	if err := config.DB.Where("name = ?", machineParam).First(&machine).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"status":  "error",
			"message": "Data mesin tidak ditemukan.",
		})
		return
	}

	if machine.IsActive == false {
		c.JSON(http.StatusNotFound, gin.H{
			"status":  "error",
			"message": "Mesin sedang tidak aktif.",
		})
		return
	}

	var booking models.Booking
	if err := config.DB.Where("booking_code = ?", codeParam).First(&booking).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"status":  "error",
			"message": "Kode booking tidak ditemukan.",
		})
		return
	}

	if booking.PaymentStatus != "paid" {
		c.JSON(http.StatusBadRequest, gin.H{
			"status":  "error",
			"message": "Kode booking belum dibayar atau sudah kedaluwarsa.",
		})
		return
	}

	var input FrameSelectionInput
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"status":  "error",
			"message": "Harap pilih frame terlebih dahulu.",
		})
		return
	}

	var frame models.Frame
	if err := config.DB.Where("id", input.FrameId).First(&frame).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"status":  "error",
			"message": "Frame tidak ditemukan.",
		})
		return
	}

	if err := config.DB.Model(&booking).Update("frame_id", input.FrameId).Error; err != nil {
		utils.HandleError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status": "success",
		"data":   "Berhasil menambahkan frame ke data booking.",
	})
}

func PostAttachment(c *gin.Context) {
	codeParam := strings.ToUpper(strings.TrimSpace(c.Param("code")))

	var booking models.Booking
	if err := config.DB.Where("booking_code = ?", codeParam).First(&booking).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"status":  "error",
			"message": "Kode booking tidak ditemukan.",
		})
		return
	}

	form, err := c.MultipartForm()
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"status":  "error",
			"message": "Format request harus multipart/form-data.",
		})
		return
	}

	rawImageFiles := form.File["raw_images"]
	rawVideoFiles := form.File["raw_videos"]
	gifFile, errGif := c.FormFile("raw_gif")

	// Validasi wajib (required): raw_images, raw_videos, dan raw_gif tidak boleh kosong
	if len(rawImageFiles) == 0 || len(rawVideoFiles) == 0 || errGif != nil || gifFile == nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"status":  "error",
			"message": "Data raw_images, raw_videos, dan raw_gif wajib diisi (tidak boleh kosong).",
		})
		return
	}

	// Siapkan subfolder photo, video, dan gif di dalam folder kode booking
	baseDir := filepath.Join("public", "uploads", "attachments", codeParam)
	photoDir := filepath.Join(baseDir, "photo")
	videoDir := filepath.Join(baseDir, "video")
	gifDir := filepath.Join(baseDir, "gif")

	for _, dir := range []string{photoDir, videoDir, gifDir} {
		if err := os.MkdirAll(dir, os.ModePerm); err != nil {
			utils.HandleError(c, err)
			return
		}
	}

	// 1. Simpan multiple raw_images ke folder .../photo/
	imagePaths := make([]string, 0, len(rawImageFiles))
	for i, file := range rawImageFiles {
		filename := "img_" + strconv.Itoa(i+1) + "_" + strconv.FormatInt(time.Now().UnixNano(), 10) + filepath.Ext(file.Filename)
		savePath := filepath.Join(photoDir, filename)
		if err := c.SaveUploadedFile(file, savePath); err != nil {
			utils.HandleError(c, err)
			return
		}
		imagePaths = append(imagePaths, "/uploads/attachments/"+codeParam+"/photo/"+filename)
	}

	// 2. Simpan multiple raw_videos ke folder .../video/
	videoPaths := make([]string, 0, len(rawVideoFiles))
	for i, file := range rawVideoFiles {
		filename := "vid_" + strconv.Itoa(i+1) + "_" + strconv.FormatInt(time.Now().UnixNano(), 10) + filepath.Ext(file.Filename)
		savePath := filepath.Join(videoDir, filename)
		if err := c.SaveUploadedFile(file, savePath); err != nil {
			utils.HandleError(c, err)
			return
		}
		videoPaths = append(videoPaths, "/uploads/attachments/"+codeParam+"/video/"+filename)
	}

	// 3. Simpan single raw_gif ke folder .../gif/
	gifFilename := "gif_" + strconv.FormatInt(time.Now().UnixNano(), 10) + filepath.Ext(gifFile.Filename)
	gifSavePath := filepath.Join(gifDir, gifFilename)
	if err := c.SaveUploadedFile(gifFile, gifSavePath); err != nil {
		utils.HandleError(c, err)
		return
	}
	gifPath := "/uploads/attachments/" + codeParam + "/gif/" + gifFilename

	// 4. Simpan single final_image (opsional) ke folder .../photo/
	var finalImagePath string
	if finalFile, err := c.FormFile("final_image"); err == nil {
		finalFilename := "final_" + strconv.FormatInt(time.Now().UnixNano(), 10) + filepath.Ext(finalFile.Filename)
		finalSavePath := filepath.Join(photoDir, finalFilename)
		if err := c.SaveUploadedFile(finalFile, finalSavePath); err != nil {
			utils.HandleError(c, err)
			return
		}
		finalImagePath = "/uploads/attachments/" + codeParam + "/photo/" + finalFilename
	}

	rawImagesJSON, _ := json.Marshal(imagePaths)
	rawVideosJSON, _ := json.Marshal(videoPaths)

	attachment := models.Attachments{
		BookingID:     booking.ID,
		FinalImageUrl: finalImagePath,
		RawImages:     datatypes.JSON(rawImagesJSON),
		RawVideos:     datatypes.JSON(rawVideosJSON),
		RawGif:        gifPath,
	}

	if err := config.DB.Create(&attachment).Error; err != nil {
		utils.HandleError(c, err)
		return
	}

	// Perbaikan query & update gallery
	var gallery models.Gallery
	if err := config.DB.Where("booking_id = ?", booking.ID).First(&gallery).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"status":  "error",
			"message": "Data gallery untuk booking_id " + strconv.FormatUint(uint64(booking.ID), 10) + " tidak ditemukan.",
		})
		return
	}

	// Gunakan config.DB.Save(&gallery) atau Updates, bukan gallery.save()
	if err := config.DB.Model(&gallery).Update("attachment_id", attachment.ID).Error; err != nil {
		utils.HandleError(c, err)
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"status":  "success",
		"message": "Semua foto, video, dan GIF berhasil disimpan.",
		"data":    attachment,
	})
}

func PostFinalImage(c *gin.Context) {
	codeParam := strings.ToUpper(strings.TrimSpace(c.Param("code")))

	var booking models.Booking
	if err := config.DB.Where("booking_code = ?", codeParam).First(&booking).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"status": "error", "message": "Kode booking tidak ditemukan."})
		return
	}

	var attachment models.Attachments
	if err := config.DB.Where("booking_id = ?", booking.ID).Order("id desc").First(&attachment).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"status": "error", "message": "Data attachment belum ditemukan."})
		return
	}

	finalFile, err := c.FormFile("final_image")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "message": "File final_image wajib dikirim."})
		return
	}

	photoDir := filepath.Join("public", "uploads", "attachments", codeParam, "photo")
	if err := os.MkdirAll(photoDir, os.ModePerm); err != nil {
		utils.HandleError(c, err)
		return
	}

	finalFilename := "final_" + strconv.FormatInt(time.Now().UnixNano(), 10) + filepath.Ext(finalFile.Filename)
	savePath := filepath.Join(photoDir, finalFilename)

	if err := c.SaveUploadedFile(finalFile, savePath); err != nil {
		utils.HandleError(c, err)
		return
	}

	finalURL := "/uploads/attachments/" + codeParam + "/photo/" + finalFilename
	if err := config.DB.Model(&attachment).Update("final_image_url", finalURL).Error; err != nil {
		utils.HandleError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":          "success",
		"message":         "Hasil frame berhasil disimpan.",
		"final_image_url": finalURL,
	})
}

func GetBookingByCode(c *gin.Context) {
	codeParam := strings.ToUpper(strings.TrimSpace(c.Param("code")))

	var booking models.Booking
	if err := config.DB.Where("booking_code = ?", codeParam).First(&booking).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"status":  "error",
			"message": "Kode booking tidak ditemukan.",
		})
		return
	}

	var attachment models.Attachments
	config.DB.Where("booking_id = ?", booking.ID).Order("id desc").First(&attachment)

	c.JSON(http.StatusOK, gin.H{
		"status": "success",
		"data": gin.H{
			"booking":    booking,
			"attachment": attachment,
		},
	})
}

func SelectAttachmentImages(c *gin.Context) {
	codeParam := strings.ToUpper(strings.TrimSpace(c.Param("code")))

	var booking models.Booking
	if err := config.DB.Where("booking_code = ?", codeParam).First(&booking).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"status":  "error",
			"message": "Kode booking tidak ditemukan.",
		})
		return
	}

	var attachment models.Attachments
	if err := config.DB.Where("booking_id = ?", booking.ID).Order("id desc").First(&attachment).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"status":  "error",
			"message": "Data attachment belum ditemukan.",
		})
		return
	}

	var input struct {
		SelectImages interface{} `json:"select_images" binding:"required"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"status":  "error",
			"message": "Data select_images wajib dikirim.",
		})
		return
	}

	selectImagesJSON, err := json.Marshal(input.SelectImages)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"status":  "error",
			"message": "Gagal memproses format select_images.",
		})
		return
	}

	if err := config.DB.Model(&attachment).Update("select_images", string(selectImagesJSON)).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"status":  "error",
			"message": "Gagal menyimpan pilihan foto ke attachments.",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":        "success",
		"message":       "Pilihan foto berhasil disimpan ke select_images.",
		"select_images": input.SelectImages,
	})
}

func SaveBookingFilter(c *gin.Context) {
	codeParam := strings.ToUpper(strings.TrimSpace(c.Param("code")))

	var booking models.Booking
	if err := config.DB.Where("booking_code = ?", codeParam).First(&booking).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"status":  "error",
			"message": "Kode booking tidak ditemukan.",
		})
		return
	}

	var attachment models.Attachments
	if err := config.DB.Where("booking_id = ?", booking.ID).Order("id desc").First(&attachment).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"status":  "error",
			"message": "Data attachment tidak ditemukan.",
		})
		return
	}

	// 1. Simpan file hasil akhir gabungan (foto + filter + frame)
	file, err := c.FormFile("image")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"status":  "error",
			"message": "File image wajib dikirim.",
		})
		return
	}

	saveDir := filepath.Join("public", "uploads", "attachments", codeParam, "photo")
	if err := os.MkdirAll(saveDir, os.ModePerm); err != nil {
		utils.HandleError(c, err)
		return
	}

	filename := fmt.Sprintf("final_%d.png", time.Now().UnixNano())
	fullPath := filepath.Join(saveDir, filename)

	if err := c.SaveUploadedFile(file, fullPath); err != nil {
		utils.HandleError(c, err)
		return
	}

	finalImageURL := "/uploads/attachments/" + codeParam + "/photo/" + filename

	// 2. Update final_image_url di tabel attachments
	if err := config.DB.Model(&attachment).Update("final_image_url", finalImageURL).Error; err != nil {
		utils.HandleError(c, err)
		return
	}

	// 3. Update filter_id di tabel bookings
	filterIDStr := strings.TrimSpace(c.PostForm("filter_id"))
	if filterIDStr != "" {
		if filterID, err := strconv.Atoi(filterIDStr); err == nil && filterID > 0 {
			if err := config.DB.Model(&booking).Update("filter_id", filterID).Error; err != nil {
				utils.HandleError(c, err)
				return
			}
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"status":          "success",
		"message":         "Filter dan hasil akhir foto berhasil disimpan.",
		"final_image_url": finalImageURL,
		"filter_id":       filterIDStr,
	})
}

func GetDetailAttachment(c *gin.Context) {
	machine := strings.TrimSpace(c.Param("machine"))
	code := strings.ToUpper(strings.TrimSpace(c.Param("code")))

	if machine == "" || code == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"status":  "error",
			"message": "Parameter machine dan booking code wajib diisi.",
		})
		return
	}

	var booking models.Booking
	if err := config.DB.
		Where("booking_code = ?", code).
		First(&booking).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"status":  "error",
			"message": "Data booking tidak ditemukan.",
		})
		return
	}

	var attachment models.Attachments
	if err := config.DB.Where("booking_id = ?", booking.ID).First(&attachment).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"status":  "error",
			"message": "Data attachment belum tersedia.",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":  "success",
		"machine": machine,
		"data": gin.H{
			"booking":    booking,
			"attachment": attachment,
		},
	})
}

func FinishBooth(c *gin.Context) {
	machine := strings.TrimSpace(c.Param("machine"))
	code := strings.ToUpper(strings.TrimSpace(c.Param("code")))

	if machine == "" || code == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"status":  "error",
			"message": "Parameter machine dan booking code wajib diisi.",
		})
		return
	}

	var booking models.Booking
	if err := config.DB.
		Where("booking_code = ?", code).
		First(&booking).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"status":  "error",
			"message": "Data booking tidak ditemukan.",
		})
		return
	}

	var queue models.Queue
	if err := config.DB.
		Where("booking_id = ?", booking.ID).
		First(&queue).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"status":  "error",
			"message": "Data queue tidak ditemukan.",
		})
		return
	}

	if err := config.DB.Model(&queue).Update("status", "done").Error; err != nil {
		utils.HandleError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status": "success",
		"message": "Data berhasil diupdate.",
	})
}