package rabbitmq

import (
	"cex_backend/internal/infra/config"

	"github.com/streadway/amqp"
)

// RabbitMQConnection 保存连接 + 配置
type RabbitMQConnection struct {
	Connection *amqp.Connection
	Channel    *amqp.Channel
	cfg        config.RabbitMQSection // 持有配置
}

// Connect 传入配置
func Connect(mqCfg config.RabbitMQSection) (*RabbitMQConnection, error) {
	conn, err := amqp.Dial(mqCfg.BuildURL())
	if err != nil {
		return nil, err
	}

	ch, err := conn.Channel()
	if err != nil {
		return nil, err
	}

	// 声明交换机（从配置读取）
	err = declareExchanges(ch, mqCfg)
	if err != nil {
		return nil, err
	}

	// ==============================================
	// 我在这里帮你加了 logger_queue 自动声明！
	// ==============================================
	_, err = ch.QueueDeclare(
		"logger_queue", // 你的报错队列名
		true,           // 持久化
		false,          // 自动删除
		false,          // 独占
		false,          // 无额外参数
		nil,
	)
	if err != nil {
		return nil, err
	}

	return &RabbitMQConnection{
		Connection: conn,
		Channel:    ch,
		cfg:        mqCfg,
	}, nil
}

// 声明交易所标准两个交换机
func declareExchanges(ch *amqp.Channel, cfg config.RabbitMQSection) error {
	// 订单交换机
	if err := ch.ExchangeDeclare(
		cfg.Exchange.Order,
		"direct",
		true,
		false,
		false,
		false,
		nil,
	); err != nil {
		return err
	}

	// 成交交换机
	return ch.ExchangeDeclare(
		cfg.Exchange.Trade,
		"direct",
		true,
		false,
		false,
		false,
		nil,
	)
}

// DeclareSymbolQueues 为交易对创建 2 个队列
// 返回：orderQueue, tradeQueue, error
func (r *RabbitMQConnection) DeclareSymbolQueues(symbol string) (string, string, error) {
	orderQueue := r.cfg.Queue.OrderPrefix + symbol
	tradeQueue := r.cfg.Queue.TradePrefix + symbol

	// 订单队列
	_, err := r.Channel.QueueDeclare(orderQueue, true, false, false, false, nil)
	if err != nil {
		return "", "", err
	}
	r.Channel.QueueBind(orderQueue, orderQueue, r.cfg.Exchange.Order, false, nil)

	// 成交队列
	_, err = r.Channel.QueueDeclare(tradeQueue, true, false, false, false, nil)
	if err != nil {
		return "", "", err
	}
	r.Channel.QueueBind(tradeQueue, tradeQueue, r.cfg.Exchange.Trade, false, nil)

	return orderQueue, tradeQueue, nil
}

func (r *RabbitMQConnection) Close() {
	if r.Channel != nil {
		r.Channel.Close()
	}
	if r.Connection != nil {
		r.Connection.Close()
	}
}
