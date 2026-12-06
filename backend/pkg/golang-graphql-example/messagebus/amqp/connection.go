package amqpbusmessage

import (
	"net/url"
	"os"
	"strings"
	"time"

	"emperror.dev/errors"
	"github.com/rabbitmq/amqp091-go"
	"github.com/samber/lo"

	"github.com/oxyno-zeta/golang-graphql-example/pkg/golang-graphql-example/log"
	amqpconfigmodels "github.com/oxyno-zeta/golang-graphql-example/pkg/golang-graphql-example/messagebus/amqp/models/config"
	"github.com/oxyno-zeta/golang-graphql-example/pkg/golang-graphql-example/metrics"
	"github.com/oxyno-zeta/golang-graphql-example/pkg/golang-graphql-example/signalhandler"
	"github.com/oxyno-zeta/golang-graphql-example/pkg/golang-graphql-example/tracing"
)

const rabbitmqAlreadyClosedErrorMessage = "CHANNEL_ERROR - expected 'channel.open'"

type amqpService struct {
	Logger               log.Logger                          `validate:"required,nostructlevel"`
	ConfigProvider       func() *amqpconfigmodels.AMQPConfig `validate:"required"`
	TracingService       tracing.Service                     `validate:"required,nostructlevel"`
	SignalHandlerService signalhandler.Service               `validate:"required,nostructlevel"`
	MetricsService       metrics.Service                     `validate:"required,nostructlevel"`
	publisherConnection  *amqp091.Connection
	publisherChannel     *amqp091.Channel
	consumerConnection   *amqp091.Connection
	consumerChannel      *amqp091.Channel
	consumerTags         []string
}

func (as *amqpService) Reconnect() error {
	// Close connection and channels
	err := as.Close()
	// Check error
	if err != nil {
		return err
	}

	// Reconnect
	return as.Connect()
}

func (as *amqpService) Close() error {
	// Check if consumer channel is opened
	if as.consumerChannel != nil && !as.consumerChannel.IsClosed() {
		// Closing channel
		err := as.consumerChannel.Close()
		// Check error
		if err != nil && !errors.Is(err, amqp091.ErrClosed) &&
			!strings.Contains(err.Error(), rabbitmqAlreadyClosedErrorMessage) {
			return errors.WithStack(err)
		}
	}

	// Check if publish channel is opened
	if as.publisherChannel != nil && !as.publisherChannel.IsClosed() {
		// Just closing publisher channel as no consumer are in
		err := as.publisherChannel.Close()
		// Check error
		if err != nil && !errors.Is(err, amqp091.ErrClosed) &&
			!strings.Contains(err.Error(), rabbitmqAlreadyClosedErrorMessage) {
			return errors.WithStack(err)
		}
	}

	// Check if publisher connection is opened
	if as.publisherConnection != nil && !as.publisherConnection.IsClosed() {
		// Closing publisher connection
		err := as.publisherConnection.Close()
		// Check error
		if err != nil && !errors.Is(err, amqp091.ErrClosed) {
			return errors.WithStack(err)
		}
	}

	// Check if consumer connection is opened
	if as.consumerConnection != nil && !as.consumerConnection.IsClosed() {
		// Closing consumer connection
		err := as.consumerConnection.Close()
		// Check error
		if err != nil && !errors.Is(err, amqp091.ErrClosed) {
			return errors.WithStack(err)
		}
	}

	// Default
	return nil
}

func (as *amqpService) Connect() error {
	as.Logger.Debugf("Trying to connect AMQP bus")

	// Connect publisher
	err := as.connectPublisher()
	// Check error
	if err != nil {
		return err
	}

	// Connect consumer
	err = as.connectConsumer()
	// Check error
	if err != nil {
		return err
	}

	// Start reconnect as routine
	go as.reconnect(
		func() *amqp091.Connection { return as.publisherConnection },
		as.connectPublisher,
	)
	go as.reconnect(func() *amqp091.Connection { return as.consumerConnection }, as.connectConsumer)

	as.Logger.Info("Successfully connected to AMQP broker")

	// Default
	return nil
}

// Reconnect channel if disconnected when timeout on consume have been reached for example.
func (as *amqpService) reconnectChannel(
	getChannel func() *amqp091.Channel,
	getConnection func() *amqp091.Connection,
	connect func() error,
) {
	// Infinite loop
	for {
		// Listen for closed events
		errReason := <-getChannel().NotifyClose(make(chan *amqp091.Error))

		// Check if reason is set, if not set, it is because the close is coming from application side
		// Due to a reconnect on connection for example
		if errReason == nil {
			as.Logger.Debug(
				"Reconnection channel handler have detected an application closing channel event => skip channel reconnection",
			)

			break
		}
		// Check if connection is alive
		if getConnection().IsClosed() {
			// Stop
			as.Logger.Info(
				"Reconnection channel handler have detected that channel connection is closed => skip channel reconnection",
			)

			break
		}

		as.Logger.Error(
			errors.Wrap(
				errReason,
				"Attempting to reconnect to AMQP channel because channel was closed due to error",
			),
		)

		// Loop for reconnect
		for {
			// Check if connection is alive (again)
			if getConnection().IsClosed() {
				// Stop
				as.Logger.Info(
					"Reconnection channel handler have detected that channel connection is closed => skip channel reconnection",
				)

				break
			}
			// Wait a bit
			time.Sleep(defaultReconnectWaitingDuration)
			// Call connect
			err := connect()
			// Check if error is empty, meaning that connection is done
			if err == nil {
				// Reconnect is done
				as.Logger.Info("Reconnection to AMQP channel successful")

				break
			}

			as.Logger.Error(errors.Wrap(err, "Reconnection to AMQP channel failed"))
		}
	}
}

// Reconnect only the connection.
// Channels cannot die if not closed by application itself or when timeout is reached on consume for example.
func (as *amqpService) reconnect(getConnection func() *amqp091.Connection, connect func() error) {
	// Infinite loop
	for {
		// Listen for closed events
		errReason := <-getConnection().NotifyClose(make(chan *amqp091.Error))

		// Check if reason is set, if not set, it is because the close is coming from application side
		if errReason == nil {
			as.Logger.Debug(
				"Reconnection handler have detected an application closing connection event => skip reconnection",
			)

			break
		}

		as.Logger.Error(
			errors.Wrap(
				errReason,
				"Attempting to reconnect to AMQP broker because connection was closed due to error",
			),
		)

		// Loop for reconnect
		for {
			// Wait a bit
			time.Sleep(defaultReconnectWaitingDuration)
			// Call connect
			err := connect()
			// Check if error is empty, meaning that connection is done
			if err == nil {
				// Reconnect is done
				as.Logger.Info("Reconnection to AMQP broker successful")

				break
			}

			as.Logger.Error(errors.Wrap(err, "Reconnection to AMQP broker failed"))
		}
	}
}

func (as *amqpService) connectPublisher() error {
	// Call internal connect
	conn, err := as.connect()
	// Check error
	if err != nil {
		return err
	}

	// Call internal connect channel
	chann, err := as.connectChannelPublisher(conn)
	// Check error
	if err != nil {
		// Defer the connection close to avoid having ghost connections
		defer func() {
			err2 := conn.Close()
			// Check error
			if err2 != nil {
				as.Logger.Error(
					errors.Wrap(err2, "connection close error created by channel creation error"),
				)
			}
		}()

		return err
	}

	// Save result
	as.publisherConnection = conn
	as.publisherChannel = chann

	// Run a goroutine to reconnect channel if disconnected
	go as.reconnectChannel(
		func() *amqp091.Channel { return as.publisherChannel },
		func() *amqp091.Connection { return as.publisherConnection },
		func() error {
			// Call internal connect channel
			chann, err := as.connectChannelPublisher(as.publisherConnection)
			// Check error
			if err != nil {
				return err
			}
			// Save channel
			as.publisherChannel = chann
			// Default result
			return nil
		},
	)

	return nil
}

func (as *amqpService) connectConsumer() error {
	// Call internal connect
	conn, err := as.connect()
	// Check error
	if err != nil {
		return err
	}

	// Call internal connect channel
	chann, err := as.connectChannelDefault(conn)
	// Check error
	if err != nil {
		// Defer the connection close to avoid having ghost connections
		defer func() {
			err2 := conn.Close()
			// Check error
			if err2 != nil {
				as.Logger.Error(
					errors.Wrap(err2, "connection close error created by channel creation error"),
				)
			}
		}()

		return err
	}

	// Save result
	as.consumerConnection = conn
	as.consumerChannel = chann

	// Run a goroutine to reconnect channel if disconnected
	go as.reconnectChannel(
		func() *amqp091.Channel { return as.consumerChannel },
		func() *amqp091.Connection { return as.consumerConnection },
		func() error {
			// Call internal connect channel
			chann, err := as.connectChannelDefault(as.consumerConnection)
			// Check error
			if err != nil {
				return err
			}
			// Save channel
			as.consumerChannel = chann
			// Default result
			return nil
		},
	)

	return nil
}

func (as *amqpService) connectChannelPublisher(conn *amqp091.Connection) (*amqp091.Channel, error) {
	// Call internal connect
	chann, err := as.connectChannelDefault(conn)
	// Check error
	if err != nil {
		return nil, err
	}

	// Configure channel to be in confirm publish messages mode
	// This will allow the notify channel to work
	err = chann.Confirm(false)
	// Check error
	if err != nil {
		return nil, errors.WithStack(err)
	}

	return chann, nil
}

func (as *amqpService) connectChannelDefault(conn *amqp091.Connection) (*amqp091.Channel, error) {
	amqpCfg := as.ConfigProvider()
	if amqpCfg == nil {
		return nil, errors.New("AMQP configuration is missing")
	}

	as.Logger.Debugf("Trying to create a channel on connection to AMQP bus")
	// Create channel with configuration
	chann, err := as.createConfiguredChannel(conn, amqpCfg.ChannelQos)
	// Check error
	if err != nil {
		return nil, err
	}

	// Apply setup
	err = as.setup(amqpCfg, chann)
	// Check error
	if err != nil {
		return nil, err
	}

	return chann, nil
}

func (as *amqpService) connect() (*amqp091.Connection, error) {
	amqpCfg := as.ConfigProvider()
	if amqpCfg == nil || amqpCfg.Connection == nil || amqpCfg.Connection.URL == nil {
		return nil, errors.New("AMQP connection URL configuration is missing")
	}

	// Initialize heartbeat
	var heartbeat time.Duration
	// Check if heartbeat is configured
	if amqpCfg.Connection.HeartbeatDuration != "" {
		// Parse
		heartbeatP, err := time.ParseDuration(amqpCfg.Connection.HeartbeatDuration)
		// Check error
		if err != nil {
			return nil, errors.WithStack(err)
		}

		// Save
		heartbeat = heartbeatP
	}

	// Initialize extra args
	extraArgs := amqpCfg.Connection.ExtraArgs
	// Check if it is set
	if extraArgs == nil {
		extraArgs = map[string]any{}
	}
	// Check if connection_name exists in the connection extra args
	// If it doesn't, override to add hostname as connection_name
	if _, ok := extraArgs["connection_name"]; !ok {
		// Get hostname
		hostname, err := os.Hostname()
		// Check error
		if err != nil {
			return nil, errors.WithStack(err)
		}

		extraArgs["connection_name"] = hostname
	}

	// Create AMQP connection configuration
	connACfg := amqp091.Config{
		FrameSize:  amqpCfg.Connection.FrameSize,
		ChannelMax: amqpCfg.Connection.ChannelMax,
		Heartbeat:  heartbeat,
		Properties: extraArgs,
	}
	// Check if heartbeat duration is set
	if amqpCfg.Connection.HeartbeatDuration != "" {
		// Try to parse
		dur, err := time.ParseDuration(amqpCfg.Connection.HeartbeatDuration)
		// Check error
		if err != nil {
			return nil, errors.WithStack(err)
		}

		// Save
		connACfg.Heartbeat = dur
	}

	// Trim url
	bURL := strings.TrimSpace(amqpCfg.Connection.URL.Value)
	// Parse url
	fullURL, err := url.Parse(bURL)
	// Check error
	if err != nil {
		return nil, errors.WithStack(err)
	}

	// Check if configuration have a username and a password declared
	if amqpCfg.Connection.Username != nil && amqpCfg.Connection.Password != nil {
		fullURL.User = url.UserPassword(
			amqpCfg.Connection.Username.Value,
			amqpCfg.Connection.Password.Value,
		)
	}

	as.Logger.Debugf("Trying to establish connection to AMQP bus")
	// Connect
	conn, err := amqp091.DialConfig(fullURL.String(), connACfg)
	// Check error
	if err != nil {
		return nil, errors.WithStack(err)
	}

	return conn, nil
}

func (*amqpService) createConfiguredChannel(
	conn *amqp091.Connection,
	channelQosCfg *amqpconfigmodels.AMQPChannelQosConfig,
) (*amqp091.Channel, error) {
	// Create channel
	chann, err := conn.Channel()
	// Check error
	if err != nil {
		return nil, errors.WithStack(err)
	}

	// Apply Qos if possible
	// Check if Qos configuration is set
	if channelQosCfg != nil {
		// Apply configuration
		err = chann.Qos(
			channelQosCfg.PrefetchCount,
			channelQosCfg.PrefetchSize,
			channelQosCfg.Global,
		)
		// Check error
		if err != nil {
			return nil, errors.WithStack(err)
		}
	}

	// Default
	return chann, nil
}

func (as *amqpService) CancelAllConsumers() error {
	// Loop over all consumer tags
	for _, ct := range as.consumerTags {
		// Cancel consumer
		// Note: There isn't any error when there is a cancel on a tag that
		// doesn't exists.
		err := as.consumerChannel.Cancel(ct, false)
		// Check error
		if err != nil {
			return err
		}
	}

	// Default
	return nil
}

func (as *amqpService) Ping() error {
	// Check if in progress or disconnected management in progress
	if as.publisherConnection == nil || as.consumerConnection == nil {
		return errors.New("connection to AMQP broker is closed or not initialized")
	}

	// Get publisher connection status
	isPublisherConnClosed := as.publisherConnection.IsClosed()
	// Get consumer connection status
	isConsumerConnClosed := as.consumerConnection.IsClosed()
	// Check status
	if isPublisherConnClosed || isConsumerConnClosed {
		return errors.New("connection to AMQP broker is closed")
	}

	// Get publisher channel status
	isPublisherChannClosed := as.publisherChannel.IsClosed()
	// Get consumer channel status
	isConsumerChannClosed := as.consumerChannel.IsClosed()
	// Check status
	if isPublisherChannClosed || isConsumerChannClosed {
		return errors.New("channel in connect to AMQP broker is closed")
	}

	// Default case
	return nil
}

func (as *amqpService) appendToConsumerTags(newConsumerTag string) {
	// Add it only if array isn't containing data
	if !lo.Contains(as.consumerTags, newConsumerTag) {
		as.consumerTags = append(as.consumerTags, newConsumerTag)
	}
}
