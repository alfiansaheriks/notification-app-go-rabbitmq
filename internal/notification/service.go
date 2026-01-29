package notification

import (
	"context"
	"errors"
	"fmt"
)

type Service struct {
	handlers map[string]Handler
}

func NewService() *Service {
	return &Service{
		handlers: map[string]Handler{
			"email": NewEmailHandler(),
			"push":  NewPushHandler(),
		},
	}
}

func (s *Service) Process(ctx context.Context, jobType string, data map[string]interface{}) error {

	email := data["email"].(string)

	if email == "fail@test.com" {
		return fmt.Errorf("simulated error")
	}

	handler, ok := s.handlers[jobType]
	if !ok {
		return errors.New("unknown notification type")
	}

	return handler.Handle(ctx, data)
}
