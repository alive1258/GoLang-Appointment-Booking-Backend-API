package notification

import (
	"context"
	"log"
	"time"

	"github.com/hibiken/asynq"
)

const (
    TaskReminder = "appointment:reminder"
    TaskConfirm  = "appointment:confirmation"
)

func EnqueueReminder(client *asynq.Client, appointmentID, email string, delaySeconds int) error {
    payload := []byte(`{"appointment_id":"` + appointmentID + `","email":"` + email + `"}`)
    task := asynq.NewTask(TaskReminder, payload)
    _, err := client.Enqueue(task, asynq.ProcessIn(secondsToDuration(delaySeconds)))
    return err
}

func secondsToDuration(seconds int) (d time.Duration) {
    return time.Duration(seconds) * time.Second
}

func HandleReminderTask(ctx context.Context, t *asynq.Task) error {
    log.Printf("sending reminder: %s", string(t.Payload()))
    return nil
}

// Helper import fix
var _ = context.Background