package handlers

import (
	"backend/config"
	"backend/internal/models"
	"backend/internal/utils"
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func GetAllQueue(c *gin.Context) {
	var queues []models.Queue
	query := config.DB.Order("queue_date DESC, machine_id ASC, queue_number ASC")

	if machineID := c.Query("machine_id"); machineID != "" {
		query = query.Where("machine_id = ?", machineID)
	}
	if queueDate := c.Query("queue_date"); queueDate != "" {
		query = query.Where("queue_date = ?", queueDate)
	}

	if err := query.Find(&queues).Error; err != nil {
		utils.HandleError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status": "success",
		"data":   queues,
	})
}

type UpdateQueueInput struct {
	MachineID   *uint   `json:"machine_id"`   // Opsional jika pindah booth/mesin
	QueueNumber *int    `json:"queue_number"` // Nomor urut baru di mesin tersebut
	Status      *string `json:"status"`       // Opsional: "waiting", "in_progress", "done"
}

func UpdateQueue(c *gin.Context) {
	id := c.Param("id")

	var input UpdateQueueInput
	if err := c.ShouldBindJSON(&input); err != nil {
		utils.HandleError(c, err)
		return
	}

	var target models.Queue
	if err := config.DB.First(&target, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"status": "error", "error": "Antrean tidak ditemukan"})
		return
	}

	// Normalisasi format queue_date dari "2026-11-20T00:00:00+07:00" menjadi "2026-11-20"
	cleanDate := target.QueueDate
	if len(cleanDate) >= 10 {
		cleanDate = cleanDate[:10]
	}

	err := config.DB.Transaction(func(tx *gorm.DB) error {
		targetMachineID := target.MachineID
		if input.MachineID != nil {
			targetMachineID = *input.MachineID
		}

		// Jika queue_number diubah atau pindah mesin
		if input.QueueNumber != nil {
			newNum := *input.QueueNumber
			if newNum < 1 {
				newNum = 1
			}

			var conflict models.Queue
			errConflict := tx.Where(
				"machine_id = ? AND DATE(queue_date) = ? AND queue_number = ? AND id != ?",
				targetMachineID, cleanDate, newNum, target.ID,
			).First(&conflict).Error

			if errConflict == nil {
				if targetMachineID == target.MachineID {
					if err := tx.Model(&conflict).Update("queue_number", target.QueueNumber).Error; err != nil {
						return err
					}
				} else {
					if err := tx.Model(&models.Queue{}).
						Where("machine_id = ? AND DATE(queue_date) = ? AND queue_number >= ?", targetMachineID, cleanDate, newNum).
						Update("queue_number", gorm.Expr("queue_number + 1")).Error; err != nil {
						return err
					}
				}
			}

			target.MachineID = targetMachineID
			target.QueueNumber = newNum
		} else if input.MachineID != nil && *input.MachineID != target.MachineID {
			var maxQueue int
			tx.Model(&models.Queue{}).
				Where("machine_id = ? AND DATE(queue_date) = ?", targetMachineID, cleanDate).
				Select("COALESCE(MAX(queue_number), 0)").
				Scan(&maxQueue)

			target.MachineID = targetMachineID
			target.QueueNumber = maxQueue + 1
		}

		if input.Status != nil && *input.Status != "" {
			target.Status = *input.Status
		}

		// Simpan hanya field yang diperbarui dengan format tanggal bersih (YYYY-MM-DD)
		return tx.Model(&target).Updates(map[string]interface{}{
			"machine_id":   target.MachineID,
			"queue_number": target.QueueNumber,
			"queue_date":   cleanDate,
			"status":       target.Status,
		}).Error
	})

	if err != nil {
		utils.HandleError(c, err)
		return
	}

	target.QueueDate = cleanDate
	c.JSON(http.StatusOK, gin.H{
		"status":  "success",
		"message": "Antrean berhasil diperbarui",
		"data":    target,
	})
}

func DeleteQueue(c *gin.Context) {
	id := c.Param("id")
	var queue models.Queue
	if err := config.DB.First(&queue, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"status": "error", "error": "Antrian tidak ditemukan"})
		return
	}

	cleanDate := queue.QueueDate
	if len(cleanDate) >= 10 {
		cleanDate = cleanDate[:10]
	}

	err := config.DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Delete(&queue).Error; err != nil {
			return err
		}
		return tx.Model(&models.Queue{}).
			Where("machine_id = ? AND DATE(queue_date) = ? AND queue_number > ?", queue.MachineID, cleanDate, queue.QueueNumber).
			Update("queue_number", gorm.Expr("queue_number - 1")).Error
	})

	if err != nil {
		utils.HandleError(c, err)
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"status":  "success",
		"message": "Antrean berhasil dihapus",
	})
}