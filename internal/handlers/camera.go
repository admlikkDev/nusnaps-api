package handlers

import (
	"bytes"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

var (
	cameraMutex   sync.Mutex
	liveViewCmd   *exec.Cmd
	liveViewMutex sync.Mutex
)

// Membersihkan otomatis proses OS/kamera yang mengunci port USB
func cleanupCameraLocks() {
	_ = exec.Command("pkill", "-9", "-f", "gphoto2").Run()
	_ = exec.Command("pkill", "-f", "gvfs-gphoto2").Run()
	_ = exec.Command("pkill", "-f", "kiod").Run()
	_ = exec.Command("gphoto2", "--reset").Run()
}

// Otomatis jalan sekali saat backend Golang pertama kali menyala
func init() {
	cleanupCameraLocks()
}

// Menghentikan proses Live View dengan bersih
func stopLiveViewInternal() {
	liveViewMutex.Lock()
	defer liveViewMutex.Unlock()

	if liveViewCmd != nil && liveViewCmd.Process != nil {
		_ = liveViewCmd.Process.Kill()
		liveViewCmd = nil
	}
	cleanupCameraLocks()
}

// GET /api/camera/live-view
func StreamLiveView(c *gin.Context) {
	// 1. Kirim header stream SEGERA agar fetch() di browser langsung mendapat status 200 OK
	c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
	c.Writer.Header().Set("Content-Type", "multipart/x-mixed-replace; boundary=frame")
	c.Writer.Header().Set("Cache-Control", "no-cache, no-store, must-revalidate")
	c.Writer.Header().Set("Pragma", "no-cache")
	c.Writer.Header().Set("Connection", "keep-alive")
	c.Writer.WriteHeader(http.StatusOK)
	c.Writer.Flush()

	stopLiveViewInternal()

	cameraMutex.Lock()
	defer cameraMutex.Unlock()

	cleanupCameraLocks()
	time.Sleep(300 * time.Millisecond)

	cmd := exec.Command("gphoto2", "--capture-movie", "--stdout")
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		fmt.Println("[LIVEVIEW PIPE ERROR]", err)
		return
	}

	cmd.Stderr = os.Stderr
	if err := cmd.Start(); err != nil {
		fmt.Println("[LIVEVIEW START ERROR]", err)
		return
	}

	liveViewMutex.Lock()
	liveViewCmd = cmd
	liveViewMutex.Unlock()

	defer stopLiveViewInternal()

	buf := make([]byte, 0, 256*1024)
	tmp := make([]byte, 32*1024)

	for {
		select {
		case <-c.Request.Context().Done():
			return
		default:
			n, err := stdout.Read(tmp)
			if n > 0 {
				buf = append(buf, tmp[:n]...)

				for {
					start := bytes.Index(buf, []byte{0xFF, 0xD8})
					if start == -1 {
						buf = buf[:0]
						break
					}

					end := bytes.Index(buf[start:], []byte{0xFF, 0xD9})
					if end == -1 {
						if start > 0 {
							buf = append([]byte{}, buf[start:]...)
						}
						break
					}

					endIdx := start + end + 2
					frame := buf[start:endIdx]

					_, wErr := fmt.Fprintf(
						c.Writer,
						"--frame\r\nContent-Type: image/jpeg\r\nContent-Length: %d\r\n\r\n",
						len(frame),
					)
					if wErr != nil {
						return
					}
					if _, wErr = c.Writer.Write(frame); wErr != nil {
						return
					}
					_, _ = c.Writer.Write([]byte("\r\n"))
					c.Writer.Flush()

					buf = append([]byte{}, buf[endIdx:]...)
				}
			}
			if err != nil {
				return
			}
		}
	}
}

// POST /api/camera/capture/:code (Jepret Resolusi Penuh & Kirim Binary JPG)
func CaptureDSLR(c *gin.Context) {
	codeParam := strings.ToUpper(strings.TrimSpace(c.Param("code")))
	if codeParam == "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"status":  "error",
			"message": "Kode booking wajib diisi.",
		})
		return
	}

	stopLiveViewInternal()

	cameraMutex.Lock()
	defer cameraMutex.Unlock()

	cleanupCameraLocks()
	time.Sleep(400 * time.Millisecond)

	// Tutup mode Live View (cermin turun) pada EOS 4000D sebelum memotret
	_ = exec.Command("gphoto2", "--set-config", "viewfinder=0").Run()
	time.Sleep(200 * time.Millisecond)

	filename := fmt.Sprintf("dslr_%s_%d.jpg", codeParam, time.Now().UnixNano())
	tempPath := filepath.Join(os.TempDir(), filename)
	defer os.Remove(tempPath)

	cmd := exec.Command(
		"gphoto2",
		"--capture-image-and-download",
		"--filename", tempPath,
		"--force-overwrite",
	)

	output, err := cmd.CombinedOutput()
	if err != nil {
		fmt.Printf("[CAPTURE ERROR] %v | Output: %s\n", err, string(output))
		c.JSON(http.StatusInternalServerError, gin.H{
			"status":  "error",
			"message": fmt.Sprintf("Kamera gagal memotret: %s", strings.TrimSpace(string(output))),
		})
		return
	}

	c.Header("Content-Type", "image/jpeg")
	c.File(tempPath)
}