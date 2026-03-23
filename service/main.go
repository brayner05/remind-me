package main

import (
	"log"
	"remind-me-service/api"
	"remind-me-service/app"

	"github.com/gin-gonic/gin"
)

func main() {
	scheduler := app.Scheduler{}
	go scheduler.Process()

	router := gin.Default()
	router.GET("/api/reminders", api.ListReminders(&scheduler))
	router.POST("/api/reminders", api.AppendReminder(&scheduler))

	port := ":5001"
	log.Printf("Attempting to start HTTP server on port %s.\n", port)
	if err := router.Run(port); err != nil {
		log.Fatalf("Could not start HTTP server on port %s.\n", port)
	}
}
