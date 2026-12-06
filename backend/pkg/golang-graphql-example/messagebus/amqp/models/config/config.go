// Package amqpconfigmodels defines the configuration for the AMQP message bus.
package amqpconfigmodels

import "github.com/oxyno-zeta/golang-graphql-example/pkg/golang-graphql-example/config/credentials"

// AMQPConfig AMQP Message Bus configuration.
type AMQPConfig struct {
	Connection *AMQPConnectionConfig  `mapstructure:"connection" validate:"required"               json:"connection,omitempty"`
	ChannelQos *AMQPChannelQosConfig  `mapstructure:"channelQos" validate:"omitempty"              json:"channelQos,omitempty"`
	Exchanges  []*AMQPExchangeConfig  `mapstructure:"exchanges"  validate:"required,dive,required" json:"exchanges,omitempty"`
	Queues     []*AMQPQueueConfig     `mapstructure:"queues"     validate:"omitempty,dive"         json:"queues,omitempty"`
	QueueBinds []*AMQPQueueBindConfig `mapstructure:"queueBinds" validate:"omitempty,dive"         json:"queueBinds,omitempty"`
}

// AMQPChannelQosConfig AMQP Channel Qos Configuration.
type AMQPChannelQosConfig struct {
	PrefetchCount int  `mapstructure:"prefetchCount" json:"prefetchCount,omitempty"`
	PrefetchSize  int  `mapstructure:"prefetchSize"  json:"prefetchSize,omitempty"`
	Global        bool `mapstructure:"global"        json:"global,omitempty"`
}

// AMQPConnectionConfig AMQP Connection Configuration.
type AMQPConnectionConfig struct {
	URL               *credentials.Config `mapstructure:"url"               validate:"required"               json:"url,omitempty"`
	Username          *credentials.Config `mapstructure:"username"          validate:"required_with=Password" json:"username,omitempty"`
	Password          *credentials.Config `mapstructure:"password"          validate:"required_with=Username" json:"password,omitempty"`
	ExtraArgs         map[string]any      `mapstructure:"extraArgs"                                           json:"extraArgs,omitempty"`
	HeartbeatDuration string              `mapstructure:"heartbeatDuration"                                   json:"heartbeatDuration,omitempty"`
	ChannelMax        uint16              `mapstructure:"channelMax"                                          json:"channelMax,omitempty"`
	FrameSize         int                 `mapstructure:"frameSize"                                           json:"frameSize,omitempty"`
}

// AMQPQueueBindConfig AMQP Message Bus QueueBind Configuration.
type AMQPQueueBindConfig struct {
	ExtraArgs map[string]any `mapstructure:"extraArgs" json:"extraArgs,omitempty"`
	Name      string         `mapstructure:"name"      json:"name,omitempty"      validate:"required"`
	Key       string         `mapstructure:"key"       json:"key,omitempty"       validate:"required"`
	Exchange  string         `mapstructure:"exchange"  json:"exchange,omitempty"  validate:"required"`
	NoWait    bool           `mapstructure:"noWait"    json:"noWait,omitempty"`
}

// AMQPQueueConfig AMQP Message Bus Queue configuration.
type AMQPQueueConfig struct {
	ExtraArgs  map[string]any `mapstructure:"extraArgs"  json:"extraArgs,omitempty"`
	Name       string         `mapstructure:"name"       json:"name,omitempty"       validate:"required"`
	Durable    bool           `mapstructure:"durable"    json:"durable,omitempty"`
	AutoDelete bool           `mapstructure:"autoDelete" json:"autoDelete,omitempty"`
	Exclusive  bool           `mapstructure:"exclusive"  json:"exclusive,omitempty"`
	NoWait     bool           `mapstructure:"noWait"     json:"noWait,omitempty"`
}

// AMQPExchangeConfig AMQP Message Bus Exchange configuration.
type AMQPExchangeConfig struct {
	ExtraArgs  map[string]any `mapstructure:"extraArgs"  json:"extraArgs,omitempty"`
	Name       string         `mapstructure:"name"       json:"name,omitempty"       validate:"required"`
	Type       string         `mapstructure:"type"       json:"type,omitempty"       validate:"required"`
	Durable    bool           `mapstructure:"durable"    json:"durable,omitempty"`
	AutoDelete bool           `mapstructure:"autoDelete" json:"autoDelete,omitempty"`
	Internal   bool           `mapstructure:"internal"   json:"internal,omitempty"`
	NoWait     bool           `mapstructure:"noWait"     json:"noWait,omitempty"`
}
