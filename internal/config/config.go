package config

type Config struct {
	RabbitURL string
	QueueName string
}

func Load() *Config {
	return &Config{
		RabbitURL: "amqp://user:user@localhost:5672/",
		QueueName: "notification_queue",
	}
}
