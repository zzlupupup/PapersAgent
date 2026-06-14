package mq

import (
	"context"
	"encoding/json"

	"github.com/redis/go-redis/v9"
	"github.com/rs/zerolog"
)

// Publisher sends messages to Redis pub/sub channels.
type Publisher struct {
	rdb *redis.Client
	log zerolog.Logger
}

func NewPublisher(rdb *redis.Client, log zerolog.Logger) *Publisher {
	return &Publisher{rdb: rdb, log: log}
}

// Publish sends an event to the given channel.
func (p *Publisher) Publish(ctx context.Context, channel string, event interface{}) error {
	data, err := json.Marshal(event)
	if err != nil {
		p.log.Error().Err(err).Str("channel", channel).Msg("marshal event")
		return err
	}

	if err := p.rdb.Publish(ctx, channel, data).Err(); err != nil {
		p.log.Error().Err(err).Str("channel", channel).Msg("publish event")
		return err
	}

	p.log.Debug().Str("channel", channel).Str("payload", string(data)).Msg("event published")
	return nil
}
