package controllers

import (
	"crud-echo-mysql/config"
	"crud-echo-mysql/models"
	"net/http"

	"github.com/labstack/echo/v4"
)

func GetAllProducts(c echo.Context) error {
	var products []models.Product
	config.DB.Find(&products)
	return c.JSON(http.StatusOK, map[string]interface{}{"data": products})
}

func GetProduct(c echo.Context) error {
	var product models.Product
	if err := config.DB.Where("id = ?", c.Param("id")).First(&product).Error; err != nil {
		return c.JSON(http.StatusNotFound, map[string]interface{}{"error": "Product not found"})
	}
	return c.JSON(http.StatusOK, map[string]interface{}{"data": product})
}

func CreateProduct(c echo.Context) error {
	var product models.Product
	if err := c.Bind(&product); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{"error": err.Error()})
	}
	config.DB.Create(&product)
	return c.JSON(http.StatusCreated, map[string]interface{}{"data": product})
}

func UpdateProduct(c echo.Context) error {
	var product models.Product
	if err := config.DB.Where("id = ?", c.Param("id")).First(&product).Error; err != nil {
		return c.JSON(http.StatusNotFound, map[string]interface{}{"error": "Product not found"})
	}
	if err := c.Bind(&product); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{"error": err.Error()})
	}
	config.DB.Save(&product)
	return c.JSON(http.StatusOK, map[string]interface{}{"data": product})
}

func DeleteProduct(c echo.Context) error {
	var product models.Product
	if err := config.DB.Where("id = ?", c.Param("id")).First(&product).Error; err != nil {
		return c.JSON(http.StatusNotFound, map[string]interface{}{"error": "Product not found"})
	}
	config.DB.Delete(&product)
	return c.JSON(http.StatusOK, map[string]interface{}{"message": "Product deleted"})
}
