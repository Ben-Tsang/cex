package rabbitmq

import (
	"cex_backend/internal/infra/config"
	"github.com/streadway/amqp"
)

type Publisher struct {
	ch  *amqp.Channel
	cfg config.RabbitMQSection
}

func NewPublisher(ch *amqp.Channel, cfg config.RabbitMQSection) *Publisher {
	return &Publisher{ch: ch, cfg: cfg}
}

// PublishOrder 发送订单消息
func (p *Publisher) PublishOrder(queue string, body []byte) error {
	return p.publish(p.cfg.Exchange.Order, queue, body)
}

// PublishTrade 发送成交消息
func (p *Publisher) PublishTrade(queue string, body []byte) error {
	return p.publish(p.cfg.Exchange.Trade, queue, body)
}

func (p *Publisher) publish(exchange, queue string, body []byte) error {
	return p.ch.Publish(
		exchange,
		queue,
		false,
		false,
		amqp.Publishing{
			ContentType:  "application/json",
			DeliveryMode: amqp.Persistent,
			Body:         body,
		},
	)
}
