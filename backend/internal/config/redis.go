package config

import "subtrack/pkg/env"

type Redis struct {
	addr string
}

func NewRedisConfig() *Redis {
	return &Redis{addr: env.String("REDIS_ADDR", "")}
}

func (c *Redis) Addr() string { return c.addr }
