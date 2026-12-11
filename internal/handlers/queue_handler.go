package handlers

import (
	"backend/config"
	"backend/internal/models"
	"backend/internal/utils"
	"net/http"
	"strings"
	"time"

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
	Status      *string `json:"status"`       // Opsional: "waiting", "active"/"in_progress", "done"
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

type QueueTVItem struct {
	ID          uint   `json:"id"`
	BookingID   uint   `json:"booking_id"`
	BookingCode string `json:"booking_code"`
	MachineID   uint   `json:"machine_id"`
	MachineName string `json:"machine_name"`
	QueueNumber int    `json:"queue_number"`
	QueueDate   string `json:"queue_date"`
	Status      string `json:"status"`
}

type BoothTVQueue struct {
	MachineID   uint         `json:"machine_id"`
	MachineName string       `json:"machine_name"`
	Current     *QueueTVItem `json:"current"` // Sedang jalan di booth (atau antrean pertama jika belum ada yang active)
	NextUp      *QueueTVItem `json:"next_up"` // Antrean berikutnya untuk booth ini
}

// GetTVQueue mengembalikan antrean aktif & berikutnya per booth + daftar tunggu untuk layar TV
// GET /api/queues/tv?queue_date=YYYY-MM-DD&machine_id=1,2
func GetTVQueue(c *gin.Context) {
	queueDate := c.Query("queue_date")
	if queueDate == "" {
		queueDate = time.Now().Format("2006-01-02")
	} else if len(queueDate) >= 10 {
		queueDate = queueDate[:10]
	}

	var machines []models.Machine
	machineQuery := config.DB.Where("is_active = ?", true).Order("id ASC")
	if machineFilter := strings.TrimSpace(c.Query("machine_id")); machineFilter != "" {
		ids := strings.Split(machineFilter, ",")
		machineQuery = machineQuery.Where("id IN ?", ids)
	}
	if err := machineQuery.Find(&machines).Error; err != nil {
		utils.HandleError(c, err)
		return
	}

	var rows []QueueTVItem
	if err := config.DB.Table("queues").
		Select(`
			queues.id,
			queues.booking_id,
			bookings.booking_code,
			queues.machine_id,
			machines.name AS machine_name,
			queues.queue_number,
			DATE(queues.queue_date) AS queue_date,
			queues.status
		`).
		Joins("JOIN bookings ON bookings.id = queues.booking_id").
		Joins("JOIN machines ON machines.id = queues.machine_id").
		Where("DATE(queues.queue_date) = ? AND queues.status IN ?", queueDate, []string{"waiting", "active", "in_progress"}).
		Order("queues.queue_number ASC, queues.id ASC").
		Scan(&rows).Error; err != nil {
		utils.HandleError(c, err)
		return
	}

	activeByMachine := make(map[uint]*QueueTVItem)
	waitingByMachine := make(map[uint][]QueueTVItem)
	waitingAll := make([]QueueTVItem, 0)

	for i := range rows {
		item := rows[i]
		switch item.Status {
		case "active", "in_progress":
			if activeByMachine[item.MachineID] == nil {
				copyItem := item
				activeByMachine[item.MachineID] = &copyItem
			}
		case "waiting":
			waitingAll = append(waitingAll, item)
			waitingByMachine[item.MachineID] = append(waitingByMachine[item.MachineID], item)
		}
	}

	booths := make([]BoothTVQueue, 0, len(machines))
	for _, m := range machines {
		current := activeByMachine[m.ID]
		machineWaiting := waitingByMachine[m.ID]

		var nextUp *QueueTVItem
		if len(machineWaiting) > 0 {
			copyNext := machineWaiting[0]
			nextUp = &copyNext
		}

		// Jika belum ada antrean berstatus active di booth ini, tampilkan antrean waiting pertama di tengah
		if current == nil && nextUp != nil {
			copyCurrent := *nextUp
			current = &copyCurrent

			if len(machineWaiting) > 1 {
				copySecond := machineWaiting[1]
				nextUp = &copySecond
			} else {
				nextUp = nil
			}
		}

		booths = append(booths, BoothTVQueue{
			MachineID:   m.ID,
			MachineName: m.Name,
			Current:     current,
			NextUp:      nextUp,
		})
	}

	c.JSON(http.StatusOK, gin.H{
		"status": "success",
		"data": gin.H{
			"queue_date": queueDate,
			"updated_at": time.Now(),
			"booths":     booths,
			"waiting":    waitingAll,
		},
	})
}

// CallNextQueue menyelesaikan antrean aktif di booth tertentu dan mengaktifkan antrean waiting berikutnya
// POST /api/queues/call/:machine_id
func CallNextQueue(c *gin.Context) {
	machineID := c.Param("machine_id")
	queueDate := time.Now().Format("2006-01-02")

	var nextQueue models.Queue

	err := config.DB.Transaction(func(tx *gorm.DB) error {
		// Tandai antrean yang sedang aktif di mesin ini sebagai done
		if err := tx.Model(&models.Queue{}).
			Where("machine_id = ? AND DATE(queue_date) = ? AND status IN ?", machineID, queueDate, []string{"active", "in_progress"}).
			Update("status", "done").Error; err != nil {
			return err
		}

		// Ambil antrean waiting paling awal untuk mesin ini
		err := tx.Where("machine_id = ? AND DATE(queue_date) = ? AND status = ?", machineID, queueDate, "waiting").
			Order("queue_number ASC, id ASC").
			First(&nextQueue).Error
		if err != nil {
			if err == gorm.ErrRecordNotFound {
				return nil
			}
			return err
		}

		if err := tx.Model(&nextQueue).Update("status", "active").Error; err != nil {
			return err
		}

		// Sinkronkan status booking menjadi active jika masih booked
		_ = tx.Model(&models.Booking{}).
			Where("id = ? AND status = ?", nextQueue.BookingID, "booked").
			Update("status", "active").Error

		nextQueue.Status = "active"
		return nil
	})

	if err != nil {
		utils.HandleError(c, err)
		return
	}

	var currentData interface{}
	if nextQueue.ID != 0 {
		currentData = nextQueue
	}

	c.JSON(http.StatusOK, gin.H{
		"status":  "success",
		"message": "Antrean berikutnya dipanggil",
		"data":    currentData,
	})
}