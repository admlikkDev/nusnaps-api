package handlers

import (
	"backend/config"
	"backend/internal/models"
	"backend/internal/utils"
	"net/http"
	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

type MachineInput struct {
	Name     string `json:"name" binding:"required"`
	IsActive *bool  `json:"is_active" binding:"required"`
	Price    int    `json:"price" binding:"required,min=1"`
}

type MachineInputUpdate struct {
	Name     string `json:"name"`
	IsActive *bool  `json:"is_active"`
	Price    int    `json:"price" binding:"omitempty,min=1"`
}

func GetMachines(c *gin.Context) {
	var machines []models.Machine

	if err := config.DB.Find(&machines).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"status": "error",
			"error": "Gagal mengambil data mesin",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status": "success",
		"data": machines,
	})
}

func GetDetailMachine(c *gin.Context) {
	id := c.Param("id")
	var machine models.Machine

	if err := config.DB.First(&machine, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"status": "error",
			"error": "Data mesin tidak ditemukan",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status": "success",
		"data": machine,
	})
}

func CreateMachine(c *gin.Context) {
	var input MachineInput
	if err := c.ShouldBindJSON(&input); err != nil {
		utils.HandleError(c, err)
		return
	}

	machine := models.Machine{
		Name: input.Name,
		IsActive: *input.IsActive,
		Price: float64(input.Price),
	}

	if err := config.DB.Create(&machine).Error; err != nil {
		utils.HandleError(c, err)
		return
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(input.Name), bcrypt.DefaultCost)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengenkripsi password"})
		return
	}

	user := models.User{
		Username: input.Name,
		Role: "machine",
		Password: string(hashedPassword),
	}

	if err := config.DB.Create(&user).Error; err != nil {
		utils.HandleError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status": "success",
		"data": machine,
	})
}

func UpdateMachine(c *gin.Context) {
	id := c.Param("id")
	var machine models.Machine

	if err := config.DB.First(&machine, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"status": "error",
			"error": "Data mesin tidak ditemukan",
		})
		return
	}

	var input MachineInputUpdate
	if err := c.ShouldBindJSON(&input); err != nil {
		utils.HandleError(c, err)
		return
	}

	if err := config.DB.Model(&machine).Updates(input).Error; err != nil {
		utils.HandleError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status": "success",
		"data": machine,
	})
}

func DeleteMachine(c *gin.Context) {
	id := c.Param("id")
	var machine models.Machine

	if err := config.DB.First(&machine, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"status": "error",
			"error": "Data mesin tidak ditemukan.", 
		})
		return
	}

	if err := config.DB.Delete(&machine).Error; err != nil {
		utils.HandleError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status": "success",
		"message": "Data mesin berhasil dihapus",
	})
}