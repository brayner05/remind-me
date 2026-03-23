package app

import (
	"os/exec"
)

// Implementation detail to send any notification via notify-send:
func sendNotification(title string, content string) error {
	notification_process := exec.Command("notify-send", title, content, "-a", "remind-me")
	err := notification_process.Run()
	if err != nil {
		return err
	}
	return nil
}

// Sends a notification to the user:
func SendReminder(reminder *Reminder) error {
	err := sendNotification("Reminder", reminder.Content)
	if err != nil {
		return err
	}
	return nil
}
