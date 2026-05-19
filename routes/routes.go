package routes
 
import (
    "github.com/gin-gonic/gin"
    "gotask/handlers"
    "gotask/middleware"
)
 
func SetupRoutes(r *gin.Engine) {
    api := r.Group("/api/v1")
 
   d
    auth := api.Group("/auth")
    {
        auth.POST("/register", handlers.RegisterUser)
        auth.POST("/login",    handlers.LoginUser)
    }
 
   
    tasks := api.Group("/tasks")
    tasks.Use(middleware.RequireAuth)
    {
        tasks.GET("",      handlers.GetTasks)
        tasks.POST("",     handlers.CreateTask)
        tasks.GET("/:id",  handlers.GetTask)
        tasks.PUT("/:id",  handlers.UpdateTask)
        tasks.DELETE("/:id", handlers.DeleteTask)
    }
}