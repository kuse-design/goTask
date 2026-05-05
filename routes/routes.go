package routes

import (
	"github.com/gin-gonic/gin"
	"gotask/handlers"
)

func SetupRoutes(r *gin.Engine) {
	api := r.Group("/api/v1")
	{
		tasks := api.Group("/tasks")
		{
			tasks.GET("", handlers.GetTasks)
			tasks.POST("", handlers.CreateTask)
			tasks.Get("/:id", handlers.GetTask)
		}
	}
}
