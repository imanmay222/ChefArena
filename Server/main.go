package main

import (
	"github.com/gin-gonic/gin"
	"ChefArena/routes"
	"github.com/gin-contrib/cors"
	"ChefArena/config"
	"github.com/joho/godotenv"
	"os"
)

func main(){
	app := gin.Default()

	err := godotenv.Load()
	if err!=nil{
		panic(err)
	}
	config.ConnectDB(os.Getenv("DATABASE_URL"))


	app.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:3000"},
		AllowMethods:     []string{"POST", "GET", "OPTIONS", "PUT", "DELETE", "PATCH"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
	}))

	routes.TestRoutes(app)
	app.Run(":8090")
}