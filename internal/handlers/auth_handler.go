package handlers

import (
	"backend/config"
	"backend/internal/models"
	"backend/internal/utils"
	"net/http"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

type RegisterInput struct {
	Username string `json:"username" binding:"required"`
	Role     string `json:"role" binding:"required,oneof=admin cashier"` // otomatis hanya terima admin/cashier
	Password string `json:"password" binding:"required,min=6"`
}

type LoginInput struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

func Register(c *gin.Context) {
	var input RegisterInput

	if err := c.ShouldBindJSON(&input); err != nil {
		utils.HandleError(c, err)
		return
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal mengenkripsi password"})
		return
	}

	user := models.User{
		Username: input.Username,
		Role:     input.Role,
		Password: string(hashedPassword),
	}

	// 1. Simpan user dulu agar user.ID terisi otomatis dari MySQL
	if err := config.DB.Create(&user).Error; err != nil {
		utils.HandleError(c, err)
		return
	}

	// 2. Generate JWT Token menggunakan user.ID yang baru dibuat
	tokenString, err := utils.GenerateToken(user.ID, user.Role)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "User berhasil dibuat, tapi gagal membuat token"})
		return
	}

	// 3. Simpan token ke kolom 'token' di tabel users
	user.Token = &tokenString
	config.DB.Save(&user)

	// 4. Kembalikan response beserta token
	c.JSON(http.StatusCreated, gin.H{
		"status": "created",
		"data":   user,
	})
}

func Login(c *gin.Context) {
	var input LoginInput

	// 1. Validasi input JSON
	if err := c.ShouldBindJSON(&input); err != nil {
		utils.HandleError(c, err)
		return
	}

	// 2. Cari user berdasarkan username di MySQL
	var user models.User
	if err := config.DB.Where("username = ?", input.Username).First(&user).Error; err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{
			"status": "error",
			"error":  "Username atau password salah",
		})
		return
	}

	// 3. Cocokkan password input dengan hash bcrypt di database
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(input.Password)); err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{
			"status": "error",
			"error":  "Username atau password salah",
		})
		return
	}

	// 4. Generate JWT Token
	tokenString, err := utils.GenerateToken(user.ID, user.Role)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal membuat token"})
		return
	}

	// 5. Simpan token ke kolom 'token' di tabel users MySQL
	user.Token = &tokenString
	config.DB.Save(&user)

	// 6. Kirim response sukses beserta token ke frontend
	c.JSON(http.StatusOK, gin.H{
		"status": "success",
		"data":   user,
	})
}

func GetUserLogin(c *gin.Context) {
	// 1. Ambil user_id yang disimpan oleh AuthMiddleware dari token
	userID, exists := c.Get("user_id")
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"status": "error",
			"error":  "Unauthorized",
		})
		return
	}

	// 2. Query seluruh data user dari database berdasarkan user_id
	var user models.User
	if err := config.DB.First(&user, userID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{
			"status": "error",
			"error":  "User tidak ditemukan",
		})
		return
	}

	// 3. Kembalikan seluruh data user (password otomatis disembunyikan karena tag json:"-")
	c.JSON(http.StatusOK, gin.H{
		"status": "valid",
		"data":   user,
	})
}