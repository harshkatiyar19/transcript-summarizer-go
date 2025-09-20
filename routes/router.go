package routes

import (
	"example/web-service-gin/handlers"

	"github.com/gin-gonic/gin"
)

func Rout() *gin.Engine {
	router := gin.Default()

	userGroup := router.Group("/user")
	{
		userGroup.POST("/register", handlers.RegisterUser)
		userGroup.POST("/login", handlers.LoginUser)

		// Summary routes nested under user
		summaryGroup := userGroup.Group("/:uid/summary")
		{
			summaryGroup.POST("/generate-summary", handlers.CreateSummary)
			summaryGroup.GET("/list", handlers.GetAllSummaryListByUser)
			summaryGroup.GET("/list/:id", handlers.GetAllSummaryById)
		}
	}
	return router
}
