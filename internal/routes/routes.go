package routes

import (
	"backend/internal/handlers"
	"backend/internal/middlewares"
	"time"

	"github.com/gin-gonic/gin"
)

func AppRoutes() {
	r := gin.Default()

	// Tambahkan Middleware CORS ini di paling atas:
	// r.Use(func(c *gin.Context) {
	// 	c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
	// 	c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
	// 	c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, accept, origin, Cache-Control, X-Requested-With, ngrok-skip-browser-warning")
	// 	c.Writer.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS, GET, PUT, DELETE")

	// 	if c.Request.Method == "OPTIONS" {
	// 		c.AbortWithStatus(204)
	// 		return
	// 	}

	// 	c.Next()
	// })

	r.Use(func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, accept, origin, Cache-Control, X-Requested-With, ngrok-skip-browser-warning")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS, GET, PUT, DELETE")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	})

	r.MaxMultipartMemory = 8 << 20
	r.Static("/uploads", "./public/uploads")

	r.GET("/ping", func(c *gin.Context) {
		c.JSON(200, gin.H{"message": "Server Photobooth Siap!"})
	})

	api := r.Group("/api")
	{
		api.POST("/login", handlers.Login)
		api.POST("/register", handlers.Register)
		api.GET("/machines", handlers.GetMachines)
		api.GET("/redeem-codes", handlers.GetReedemCode)
		api.GET("/frames", handlers.GetAllFrames)
		api.GET("/frames/:id", handlers.GetDetailFrame)
		// api.GET("/bookings/available-slots", handlers.GetAvailableSlots)
		api.POST("/bookings", handlers.CreateBooking)
		api.POST("/midtrans/notification", handlers.MidtransNotification)
		api.POST("/redeem/check", handlers.CheckRedeemCode)
		api.POST("/bookings/:code/confirm", handlers.ConfirmBookingPayment)
		api.GET("/queues", handlers.GetAllQueue)
		api.POST("/attachments/:code/select-images", handlers.SelectAttachmentImages)
		api.GET("/bookings/:code", handlers.GetBookingByCode)
		api.POST("/attachments/:code/final-image", handlers.PostFinalImage)

		//photo session
		api.POST("/check-booking-code", handlers.CheckBookingCode)
		api.PUT("/:machine/select-frame/:code", handlers.FrameSelection)
		api.POST("/attachments/:code", handlers.PostAttachment)

		//filter
		api.GET("/filters", handlers.GetFilters)
		api.POST("/bookings/:code/save-filter", handlers.SaveBookingFilter)

		//permission
		api.POST("/permission", handlers.CreatePermission)

		//result / attachment by booking code
		api.GET("/:machine/attachment/:code", handlers.GetDetailAttachment)
		api.PUT("/:machine/finish/:code", handlers.FinishBooth)

		//attachment for customer
		api.GET("/attachments/:code", handlers.GetAttachmentByCodeBooking)

		//sticker endpoint for cust
		api.GET("/stickers", handlers.GetAllStickers)

		//camera endpoint
		api.GET("/camera/live-view", handlers.StreamLiveView)
		api.POST("/camera/capture/:code", handlers.CaptureDSLR)

		//queue endpoint
		api.GET("/queue/tv", handlers.GetTVQueue)
		api.POST("/queue/call/:machine_id", handlers.CallNextQueue)

		protected := api.Group("/")
		protected.Use(middlewares.AuthMiddleware())
		{
			protected.GET("/me", handlers.GetUserLogin)

			//machine endpoint
			protected.POST("/machines", handlers.CreateMachine)
			protected.GET("/machines/:id", handlers.GetDetailMachine)
			protected.PUT("/machines/:id", handlers.UpdateMachine)
			protected.DELETE("/machines/:id", handlers.DeleteMachine)

			//redeem code endpoint
			protected.GET("/redeem-codes/:id", handlers.GetDetailRedeemCode)
			protected.POST("/redeem-codes", handlers.CreateRedeemCode)
			protected.PUT("/redeem-codes/:id", handlers.UpdateRedeemCode)
			protected.DELETE("/redeem-codes/:id", handlers.DeleteRedeemCode)

			//frame endpoint
			protected.POST("/frames", handlers.CreateFrame)
			protected.PUT("/frames/:id", handlers.UpdateFrame)
			protected.DELETE("/frames/:id", handlers.DeleteFrame)

			//booking endpoint
			protected.GET("/bookings", handlers.GetAllBooking)
			protected.DELETE("/bookings/:id", handlers.DeleteBooking)

			//queue endpoint
			protected.PUT("/queues/:id", handlers.UpdateQueue)
			protected.DELETE("/queues/:id", handlers.DeleteQueue)

			//filter endpoint
			protected.POST("/filters", handlers.CreateFilter)
			protected.PUT("/filters/:id", handlers.UpdateFilter)
			protected.DELETE("/filters/:id", handlers.DeleteFilter)

			//report endpoint
			protected.GET("/reports", handlers.GetAllReports)
			protected.GET("/reports/:id", handlers.GetReportById)
			protected.POST("/reports", handlers.CreateReport)
			protected.PUT("/reports/:id", handlers.UpdateReport)
			protected.DELETE("/reports/:id", handlers.DeleteReport)

			//galleries endpoint
			protected.GET("/galleries", handlers.GetAllAttachments)
			protected.GET("/galleries/:id", handlers.GetAttachmentById)

			//dashboard endpoint
			protected.GET("dashboard", handlers.GetDashboard)

			//stiker endpoint
			protected.POST("/stickers", handlers.CreateSticker)
			protected.PUT("/stickers/:id", handlers.UpdateSticker)
			protected.DELETE("/stickers/:id", handlers.DeleteSticker)
		}

	}

	go func() {
		ticker := time.NewTicker(30 * time.Second)
		for range ticker.C {
			handlers.ReleaseExpiredBookings() // Ubah huruf awal menjadi kapital jika dipanggil dari package main
		}
	}()

	r.Run(":8080")
}
