package utils

import (
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"github.com/go-sql-driver/mysql"
)

// HandleError otomatis memformat error validasi Gin maupun error Unique/FK dari MySQL
func HandleError(c *gin.Context, err error) {
	// 1. Cek jika error berasal dari Validator Gin (binding:"...")
	var ve validator.ValidationErrors
	if errors.As(err, &ve) {
		out := make(map[string]string)
		for _, fe := range ve {
			field := strings.ToLower(fe.Field())
			switch fe.Tag() {
			case "required":
				out[field] = fmt.Sprintf("%s wajib diisi", field)
			case "min":
				out[field] = fmt.Sprintf("%s minimal %s karakter", field, fe.Param())
			case "max":
				out[field] = fmt.Sprintf("%s maksimal %s karakter", field, fe.Param())
			case "oneof":
				out[field] = fmt.Sprintf("%s harus salah satu dari: %s", field, fe.Param())
			default:
				out[field] = fmt.Sprintf("%s tidak valid", field)
			}
		}
		c.JSON(http.StatusBadRequest, gin.H{"status": "error", "errors": out})
		return
	}

	// 2. Cek jika error berasal dari MySQL (seperti Unique / Duplicate Entry)
	var mysqlErr *mysql.MySQLError
	if errors.As(err, &mysqlErr) {
		switch mysqlErr.Number {
		case 1062: // Kode error MySQL untuk Duplicate Entry (Unique)
			// Pesan asli MySQL biasanya: Duplicate entry 'admin' for key 'users.username'
			field := "data"
			if strings.Contains(mysqlErr.Message, "username") {
				field = "username"
			} else if strings.Contains(mysqlErr.Message, "booking_code") {
				field = "booking_code"
			} else if strings.Contains(mysqlErr.Message, "code") {
				field = "code"
			}

			c.JSON(http.StatusConflict, gin.H{
				"status": "error",
				"errors": gin.H{
					field: fmt.Sprintf("%s is unique (sudah digunakan)", field),
				},
			})
			return
		case 1452: // Kode error jika Foreign Key tidak ditemukan (misal machine_id tidak ada)
			c.JSON(http.StatusBadRequest, gin.H{
				"status": "error",
				"error":  "Data relasi (foreign key) tidak ditemukan",
			})
			return
		}
	}

	// 3. Error umum lainnya (misal format JSON salah)
	c.JSON(http.StatusBadRequest, gin.H{
		"status": "error",
		"error":  err.Error(),
	})
}