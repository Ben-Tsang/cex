package rabbitmq

import (
	"cex_backend/internal/infra/logger"
	"github.com/streadway/amqp"
)

type Consumer struct {
	ch         *amqp.Channel
	dispatcher *Dispatcher
	queueName  string
}

func NewConsumer(ch *amqp.Channel, dispatcher *Dispatcher, queueName string) *Consumer {
	return &Consumer{
		ch:         ch,
		dispatcher: dispatcher,
		queueName:  queueName,
	}
}

func (c *Consumer) Consume() (<-chan amqp.Delivery, error) {
	logger.L.Info("开始消费队列: " + c.queueName)
	return c.ch.Consume(
		c.queueName,
		"",
		false, // 手动确认（生产必须）
		false,
		false,
		false,
		nil,
	)
}

func (c *Consumer) Process(msgs <-chan amqp.Delivery) {
	for msg := range msgs {
		err := c.dispatcher.Dispatch(c.queueName, msg.Body)
		if err == nil {
			_ = msg.Ack(false)
		} else {
			_ = msg.Nack(false, true)
		}
	}
}
