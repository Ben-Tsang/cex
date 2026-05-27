package config

import (
	"fmt"
	"strings"
	"sync"

	"github.com/spf13/viper"
)

// AppConfig 全局总配置 → 我加了 InfluxDB
type AppConfig struct {
	App      AppSection      `mapstructure:"app"`
	DB       DBSection       `mapstructure:"db"`
	RabbitMQ RabbitMQSection `mapstructure:"mq"`
	Redis    RedisSection    `mapstructure:"redis"`
	InfluxDB InfluxDBSection `mapstructure:"influxdb"` // ✅ 新增
}

// AppSection / DBSection / RabbitMQSection / RedisSection 完全不变
type AppSection struct {
	Name     string `mapstructure:"name"`
	Env      string `mapstructure:"env"`
	HTTPPort int    `mapstructure:"httpPort"`
}

type DBSection struct {
	Host     string `mapstructure:"host"`
	Port     int    `mapstructure:"port"`
	User     string `mapstructure:"user"`
	Password string `mapstructure:"password"`
	Name     string `mapstructure:"name"`
	SSLMode  string `mapstructure:"sslmode"`
	Timezone string `mapstructure:"timezone"`
}

type RabbitMQSection struct {
	Host     string `mapstructure:"host"`
	Port     int    `mapstructure:"port"`
	User     string `mapstructure:"user"`
	Password string `mapstructure:"password"`
	Vhost    string `mapstructure:"vhost"`

	Exchange struct {
		Order string `mapstructure:"order"`
		Trade string `mapstructure:"trade"`
	} `mapstructure:"exchange"`
	Queue struct {
		OrderPrefix string `mapstructure:"order_prefix"`
		TradePrefix string `mapstructure:"trade_prefix"`
	} `mapstructure:"queue"`
}

type RedisSection struct {
	Host     string `mapstructure:"host"`
	Port     int    `mapstructure:"port"`
	Password string `mapstructure:"password"`
}

// ====================== ✅ 新增：InfluxDB 配置 ======================
type InfluxDBSection struct {
	URL    string `mapstructure:"url"`
	Token  string `mapstructure:"token"`
	Org    string `mapstructure:"org"`
	Bucket string `mapstructure:"bucket"`
}

// ====================== 以下完全不变 ======================
var (
	instance *AppConfig
	once     sync.Once
	initErr  error
)

func Init() error {
	once.Do(func() {
		var cfg AppConfig
		viper.SetConfigName("config")
		viper.SetConfigType("yaml")
		viper.AddConfigPath(".")

		viper.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
		viper.AutomaticEnv()

		if err := viper.ReadInConfig(); err != nil {
			initErr = fmt.Errorf("读取配置失败: %w", err)
			return
		}
		if err := viper.Unmarshal(&cfg); err != nil {
			initErr = fmt.Errorf("解析配置失败: %w", err)
			return
		}

		instance = &cfg
	})
	return initErr
}

func Get() (*AppConfig, error) {
	if initErr != nil {
		return nil, initErr
	}
	if instance == nil {
		return nil, fmt.Errorf("配置未初始化，请先调用config.Init()")
	}
	return instance, nil
}

func (c *DBSection) DSN() string {
	return fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=%s TimeZone=%s",
		c.Host, c.Port, c.User, c.Password, c.Name, c.SSLMode, c.Timezone)
}

func (c *RabbitMQSection) BuildURL() string {
	return fmt.Sprintf("amqp://%s:%s@%s:%d/%s", c.User, c.Password, c.Host, c.Port, c.Vhost)
}
