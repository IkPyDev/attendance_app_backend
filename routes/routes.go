package routes

import (
	"ikrombek-backend/handlers"
	"ikrombek-backend/middleware"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

func Setup(r *gin.Engine, jwtSecret, refreshSecret, uploadDir string) {
	auth := &handlers.AuthHandler{
		JWTSecret:     jwtSecret,
		RefreshSecret: refreshSecret,
		UploadDir:     uploadDir,
	}
	admin := &handlers.AdminHandler{}
	location := &handlers.LocationHandler{}
	attendance := &handlers.AttendanceHandler{}

	r.Static("/uploads", uploadDir)
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	api := r.Group("/api")
	{
		authGroup := api.Group("/auth")
		{
			authGroup.POST("/register", auth.Register)
			authGroup.POST("/login", auth.Login)
			authGroup.POST("/refresh", auth.Refresh)
		}

		protected := api.Group("/", middleware.Auth(jwtSecret))
		{
			protected.GET("/location", location.GetLocation)

			att := protected.Group("/attendance")
			{
				att.POST("/checkin", attendance.CheckIn)
				att.POST("/checkout", attendance.CheckOut)
				att.GET("/daily", middleware.AdminOnly(), attendance.DailyReport)
			}

			adminGroup := protected.Group("/admin", middleware.AdminOnly())
			{
				adminGroup.GET("/users", admin.ListUsers)
				adminGroup.POST("/approve/:id", admin.Approve)
				adminGroup.POST("/reject/:id", admin.Reject)
			}
		}
	}
}
