package notification

import "context"

type Handler interface {
	Handle(ctx context.Context, data map[string]interface{}) error
}
