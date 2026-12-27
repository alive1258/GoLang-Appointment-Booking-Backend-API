package notification

import (
	"context"

	"github.com/hibiken/asynq"
)

type Service struct {
	client *asynq.Client
}

func NewService(client *asynq.Client) *Service {
	return &Service{client: client}
}

func (s *Service) EnqueueConfirmation(ctx context.Context, appointmentID, email string) error {
	if s.client == nil {
		return nil
	}
	task := asynq.NewTask(TaskConfirm, []byte(`{"appointment_id":"`+appointmentID+`","email":"`+email+`"}`))
	_, err := s.client.Enqueue(task)
	return err
}

func (s *Service) EnqueueReminder(ctx context.Context, appointmentID, email string, delaySeconds int) error {
	if s.client == nil {
		return nil
	}
	task := asynq.NewTask(TaskReminder, []byte(`{"appointment_id":"`+appointmentID+`","email":"`+email+`"}`))
	_, err := s.client.Enqueue(task, asynq.ProcessIn(timeFromSeconds(delaySeconds)))
	return err
}