package handlers

import (
	"backend/config"
	"backend/internal/models"
	"backend/internal/utils"
	"github.com/gin-gonic/gin"
	"net/http"
)

func GetAllReports(c *gin.Context) {
	var reports []models.Report

	if err := config.DB.Preload("Booking").Find(&reports).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"status":  "error",
			"message": "Gagal mengambil data report.",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status": "success",
		"data":   reports,
	})
}

func GetReportById(c *gin.Context) {
	id := c.Param("id")
	var report models.Report

	if err := config.DB.Where("id = ?", id).Preload("Booking").First(&report).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"status":  "error",
			"message": "Data report dengan id " + id + " tidak ada.",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status": "success",
		"data":   report,
	})
}

type ReportInput struct {
	Type        string `json:"type" binding:"required"`
	Price       int    `json:"price" binding:"required,min=1"`
	Description string `json:"description" binding:"required"`
}

func CreateReport(c *gin.Context) {
	var input ReportInput
	if err := c.ShouldBindJSON(&input); err != nil {
		utils.HandleError(c, err)
		return
	}

	report := models.Report{
		Type:        input.Type,
		Price:       input.Price,
		Description: input.Description,
	}

	if err := config.DB.Create(&report).Error; err != nil {
		utils.HandleError(c, err)
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"status": "success",
		"data":   report,
	})
}

type ReportInputUpdate struct {
	Type        string `json:"type"`
	Price       int    `json:"price" binding:"min=1"`
	Description string `json:"description"`
}

func UpdateReport(c *gin.Context) {
	id := c.Param("id")
	var input ReportInputUpdate

	if err := c.ShouldBindJSON(&input); err != nil {
		utils.HandleError(c, err)
		return
	}

	var report models.Report
	if err := config.DB.Where("id = ?", id).First(&report).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"status":  "error",
			"message": "Data report dengan id " + id + " tidak ada.",
		})
		return
	}

	if err := config.DB.Model(&report).Updates(input).Error; err != nil {
		utils.HandleError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status": "success",
		"data":   report,
	})
}

func DeleteReport(c *gin.Context) {
	id := c.Param("id")

	var report models.Report
	if err := config.DB.Where("id = ?", id).First(&report).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"status":  "error",
			"message": "Data report dengan id " + id + " tidak ada.",
		})
		return
	}

	if err := config.DB.Delete(&report).Error; err != nil {
		utils.HandleError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status": "success",
		"message":   "Data report dengan id " + id + " berhasil dihapus.",
	})
}