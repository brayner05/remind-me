package api

import (
	"net/http"
	"remind-me-service/app"

	"github.com/gin-gonic/gin"
)

// HTTP API Call to add a reminder to a scheduler:
func AppendReminder(s *app.Scheduler) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		var reminder app.Reminder
		if err := ctx.BindJSON(&reminder); err != nil {
			ctx.JSON(http.StatusInternalServerError, gin.H{"error": err})
			return
		}
		s.Enqueue(reminder)
		ctx.JSON(http.StatusAccepted, reminder)
	}
}

func ListReminders(s *app.Scheduler) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		reminders := s.List()
		ctx.JSON(http.StatusOK, gin.H{"data": reminders})
	}
}
