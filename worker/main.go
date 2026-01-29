package main

import (
	"context"
	"encoding/json"
	"log"
	"notification-app/internal/config"
	"notification-app/internal/notification"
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

	conn, err := rabbitmq.NewConnection(cfg.RabbitURL)
	if err != nil {
		log.Fatal("Rabbit connection error:", err)
	}

	ch, err := rabbitmq.NewChannel(conn)
	if err != nil {
		log.Fatal("Rabbit channel error:", err)
	}

	q, _ := ch.QueueDeclare(cfg.QueueName, true, false, false, false, nil)

	msgs, _ := ch.Consume(q.Name, "", false, false, false, false, nil)

	service := notification.NewService()

	log.Println("Worker started...")

	maxRetry := 3

	for msg := range msgs {
		var payload JobPayload
		json.Unmarshal(msg.Body, &payload)

		err := service.Process(context.Background(), payload.Type, payload.Data)
		if err != nil {
			if payload.RetryCount >= maxRetry {
				log.Println("Send to FAILED queue")

				ch.Publish("", "notification_failed", false, false, amqp.Publishing{Body: msg.Body})

				msg.Ack(false)
				continue
			}

			payload.RetryCount++

			body, _ := json.Marshal(payload)

			log.Println("Retry job, attempt:", payload.RetryCount)

			ch.Publish("", "notification_retry", false, false, amqp.Publishing{Body: body})

			msg.Ack(false)
			continue
		}

		msg.Ack(false)
	}
}
