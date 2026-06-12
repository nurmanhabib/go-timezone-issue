package main

import (
	"fmt"
	"go-timezone-issue/models"
	"net/http"
	"os"
	"time"

	"github.com/labstack/echo/v4"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func main() {
	dsn := os.Getenv("DB_DSN")
	appName := os.Getenv("APP_NAME")
	appPort := os.Getenv("APP_PORT")

	// 1. Set timezone aplikasi secara global (UTC+7)
	loc, err := time.LoadLocation("Asia/Jakarta")
	if err != nil {
		panic(err)
	}
	time.Local = loc

	// 2. Inisiasi koneksi database ke gorm dengan parameter parseTime=true dan set Local (configured via DSN)
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		panic(err)
	}
	db.AutoMigrate(&models.Log{})

	e := echo.New()
	e.POST("/logs", func(c echo.Context) error {
		now := time.Now()
		logEntry := models.Log{
			Host:        appName,
			Expected:    now.Format(time.RFC3339Nano),
			Timestamp:   now,
			Timestamptz: now,
		}
		if err := db.Create(&logEntry).Error; err != nil {
			return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
		}

		return c.JSON(http.StatusOK, logEntry)
	})

	e.GET("/logs/:id", func(c echo.Context) error {
		id := c.Param("id")
		var logEntry models.Log
		if err := db.First(&logEntry, id).Error; err != nil {
			if err == gorm.ErrRecordNotFound {
				return c.JSON(http.StatusNotFound, map[string]string{"error": "Not found"})
			}
			return c.JSON(http.StatusInternalServerError, map[string]string{"error": err.Error()})
		}
		logEntry.Local = logEntry.Timestamp.Local()
		return c.JSON(http.StatusOK, logEntry)
	})

	e.Logger.Fatal(e.Start(fmt.Sprintf(":%s", appPort)))
}
