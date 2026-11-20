package middlewares

import (
	"backend/internal/utils"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 1. Ambil header Authorization (format: "Bearer <token>")
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, gin.H{
				"status": "error",
				"error":  "Header Authorization wajib diisi",
			})
			c.Abort() // Hentikan proses agar tidak masuk ke handler
			return
		}

		// 2. Pisahkan kata "Bearer" dan string token-nya
		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || parts[0] != "Bearer" {
			c.JSON(http.StatusUnauthorized, gin.H{
				"status": "error",
				"error":  "Format token harus: Bearer <token>",
			})
			c.Abort()
			return
		}

		tokenString := parts[1]

		// 3. Cek validitas & masa berlaku (expired) token
		claims, err := utils.ValidateToken(tokenString)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{
				"status": "error",
				"error":  "Token tidak valid atau sudah expired",
				"detail": err.Error(),
			})
			c.Abort()
			return
		}

		// 4. Simpan data user (user_id & role) ke context agar bisa dipakai di handler
		c.Set("user_id", claims.UserID)
		c.Set("role", claims.Role)

		// Lanjut ke handler tujuan
		c.Next()
	}
}