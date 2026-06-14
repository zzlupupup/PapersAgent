package mq

import (
	"context"
	"fmt"

	"github.com/redis/go-redis/v9"
	"github.com/rs/zerolog"
)

// Handler is a callback that processes a raw message payload.
type Handler func(ctx context.Context, payload []byte) error

// Consumer subscribes to Redis pub/sub channels and routes messages.
type Consumer struct {
	rdb      *redis.Client
	log      zerolog.Logger
	handlers map[string]Handler
}

func NewConsumer(rdb *redis.Client, log zerolog.Logger) *Consumer {
	return &Consumer{
		rdb:      rdb,
		log:      log,
		handlers: make(map[string]Handler),
	}
}

// Register binds a handler to a channel.
func (c *Consumer) Register(channel string, h Handler) {
	c.handlers[channel] = h
}

// Start begins listening on all registered channels. Blocks until ctx is done.
func (c *Consumer) Start(ctx context.Context) error {
	channels := make([]string, 0, len(c.handlers))
	for ch := range c.handlers {
		channels = append(channels, ch)
	}

	if len(channels) == 0 {
		return fmt.Errorf("no channels registered")
	}

	pubsub := c.rdb.Subscribe(ctx, channels...)
	defer pubsub.Close()

	ch := pubsub.Channel()
	c.log.Info().Strs("channels", channels).Msg("consumer started")

	for {
		select {
		case <-ctx.Done():
			c.log.Info().Msg("consumer stopped")
			return ctx.Err()
		case msg := <-ch:
			handler, ok := c.handlers[msg.Channel]
			if !ok {
				continue
			}
			if err := handler(ctx, []byte(msg.Payload)); err != nil {
				c.log.Error().Err(err).Str("channel", msg.Channel).Msg("handle message")
			}
		}
	}
}
