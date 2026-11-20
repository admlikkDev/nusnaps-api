package routes

import (
	"backend/internal/handlers"
	"backend/internal/middlewares"

	"github.com/gin-gonic/gin"
)

func AppRoutes() {
	r := gin.Default()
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
		api.GET("/bookings/available-slots", handlers.GetAvailableSlots)
		api.POST("/bookings", handlers.CreateBooking)
		api.POST("/midtrans/notification", handlers.MidtransNotification)
		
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
			protected.DELETE("/frames/:id", handlers.DeleteFrame)
			protected.PUT("/frames/:id", handlers.UpdateFrame)

		}
	}

	r.Run(":8080")
}