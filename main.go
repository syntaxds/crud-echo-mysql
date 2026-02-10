package main

import (
	"crud-echo-mysql/config"
	"crud-echo-mysql/models"
	"crud-echo-mysql/routes"

	"github.com/labstack/echo/v4"
)

func main() {
	e := echo.New()

	config.ConnectDatabase()
	config.DB.AutoMigrate(&models.Product{})

	routes.SetupRoutes(e)

	e.Start(":8081")
}
