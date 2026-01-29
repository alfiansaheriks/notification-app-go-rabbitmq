package notification

import (
	"context"
	"log"
)

type EmailHandler struct{}

func NewEmailHandler() *EmailHandler {
	return &EmailHandler{}
}

func (h *EmailHandler) Handle(ctx context.Context, data map[string]interface{}) error {
	log.Println("Sending EMAIL:", data)
	return nil
}
