package main

import (
	"encoding/json"
	"log"
	"net/http"
	"notification-app/internal/config"
	"notification-app/internal/queue"
	"notification-app/internal/rabbitmq"

	amqp "github.com/rabbitmq/amqp091-go"
)

type JobPayload struct {
	Type       string                 `json:"type"`
	Data       map[string]interface{} `json:"data"`
	RetryCount int                    `json:"retry_count"`
}

func main() {
	cfg := config.Load()

	conn, _ := rabbitmq.NewConnection(cfg.RabbitURL)
	ch, _ := rabbitmq.NewChannel(conn)

	ch.QueueDeclare(cfg.QueueName, true, false, false, false, nil)

	ch.QueueDeclare("notification_failed", true, false, false, false, nil)

	retryArgs := amqp.Table{
		"x-message-ttl":             int32(5000),
		"x-dead-letter-exchange":    "",
		"x-dead-letter-routing-key": cfg.QueueName,
	}

	ch.QueueDeclare("notification_retry", true, false, false, false, retryArgs)

	publisher := queue.NewPublisher(ch, cfg.QueueName)

	http.HandleFunc("/notify", func(w http.ResponseWriter, r *http.Request) {
		var payload JobPayload
		json.NewDecoder(r.Body).Decode(&payload)

		err := publisher.Publish(payload)
		if err != nil {
			w.WriteHeader(500)
			return
		}

		w.WriteHeader(202)
	})

	log.Println("API running :8085")
	http.ListenAndServe(":8085", nil)
}
