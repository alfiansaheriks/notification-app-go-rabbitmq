package notification

import (
	"context"
	"log"
)

type PushHandler struct{}

func NewPushHandler() *PushHandler {
	return &PushHandler{}
}

func (h *PushHandler) Handle(ctx context.Context, data map[string]interface{}) error {
	log.Println("Sending PUSH:", data)
	return nil
}
