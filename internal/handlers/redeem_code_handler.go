package handlers

import (
	"backend/config"
	"backend/internal/models"
	"backend/internal/utils"

	"github.com/gin-gonic/gin"
	"net/http"
)

type RedeemCodeinput struct {
	Code string `json:"code" binding:"required"`
	DiscountType string `json:"discount_type" binding:"required"`
	DiscountValue int `json:"discount_value" binding:"required"`
	MaxUses int `json:"max_uses" binding:"required,min=1"`
	IsActive *bool `json:"is_active" binding:"required"`
}

type RedeemCodeinputUpdate struct {
	Code string `json:"code"`
	DiscountType string `json:"discount_type"`
	DiscountValue int `json:"discount_value"`
	MaxUses int `json:"max_uses" binding:"min=1"`
	IsActive *bool `json:"is_active"`
	UsedCount int `json:"used_count"`
}

func GetReedemCode(c *gin.Context) {
	var reedemCodes []models.RedeemCode

	if err := config.DB.Find(&reedemCodes).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"status":  "error",
			"message": "Gagal mengambil data redeem codes",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status": "success",
		"data":   reedemCodes,
	})
}

func GetDetailRedeemCode(c *gin.Context) {
	id := c.Param("id")
	var redeemCode models.RedeemCode

	if err := config.DB.First(&redeemCode, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"status": "error",
			"message": "Data reedem code tidak ditemukan.",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status": "success",
		"data": redeemCode, 
	})
}

func CreateRedeemCode(c *gin.Context) {
	var input RedeemCodeinput
	if err := c.ShouldBindJSON(&input); err != nil {
		utils.HandleError(c, err)
		return
	}

	// randomString := utils.GenerateRandomString(6)

	redeemCode := models.RedeemCode{
		Code: input.Code,
		DiscountType: input.DiscountType,
		DiscountValue: input.DiscountValue,
		MaxUses: input.MaxUses,
		UsedCount: 0,
		IsActive: input.IsActive,
	}

	if err := config.DB.Create(&redeemCode).Error; err != nil {
		utils.HandleError(c, err)
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"status": "success",
		"data": redeemCode,
	})
}

func UpdateRedeemCode(c *gin.Context) {
	id := c.Param("id")
	var redeemCode models.RedeemCode

	if err := config.DB.First(&redeemCode, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"status": "error",
			"message": "Data reedem code tidak ditemukan.",
		})
		return
	}

	var input RedeemCodeinputUpdate
	if err := c.ShouldBindJSON(&input); err != nil {
		utils.HandleError(c, err)
		return
	}

	if err := config.DB.Model(&redeemCode).Updates(input).Error; err != nil {
		utils.HandleError(c, err)
		return
	}	

	c.JSON(http.StatusOK, gin.H{
		"status": "success",
		"data": redeemCode,
	})
}

func DeleteRedeemCode(c *gin.Context) {
	id := c.Param("id")
	var redeemCode models.RedeemCode

	if err := config.DB.First(&redeemCode, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"status": "error",
			"message": "Data reedem code tidak ditemukan.",
		})
		return
	} 

	if err := config.DB.Delete(&redeemCode, id).Error; err != nil {
		utils.HandleError(c, err)
		return
	} 

	c.JSON(http.StatusOK, gin.H{
		"status": "success",
		"message": "Berhasil menghapus data redeem code.",
	})
}