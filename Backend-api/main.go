package main

import (
	database "Backend-api/DB"
	"Backend-api/routes"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()

	// Allow React to call backend
	r.Use(cors.Default())

	database.ConnectDB()
	database.CreateTable()
	database.CreateFacultyTable()
	database.CreateMarksTable()
	database.CreateFeeTable()
	routes.SetupRoutes(r)

	r.Run(":8080")
}
