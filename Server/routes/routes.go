package routes

import (
    "github.com/gin-gonic/gin"
    handlers "ChefArena/handlers"
)

func TestRoutes(router *gin.Engine) {
    router.GET("/health", handlers.HealthCheck)
}