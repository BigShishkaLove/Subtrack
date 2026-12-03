package config

import (
	"errors"
	"fmt"
)

type Config struct {
	App     *App
	DB      *DB
	Redis   *Redis
	Session *Session
	Notify  *Notify
}

func NewConfig() (*Config, error) {
	conf := &Config{
		App:     NewAppConfig(),
		DB:      NewDBConfig(),
		Redis:   NewRedisConfig(),
		Session: NewSessionConfig(),
		Notify:  NewNotifyConfig(),
	}

	if err := conf.validate(); err != nil {
		return nil, fmt.Errorf("invalid config: %w", err)
	}
	return conf, nil
}

func (c *Config) validate() error {
	var errs []error

	if c.DB.Host() == "" || c.DB.Name() == "" || c.DB.User() == "" {
		errs = append(errs, errors.New("DB_HOST, DB_NAME and DB_USERNAME are required"))
	}
	if c.DB.Pass() == "" {
		errs = append(errs, errors.New("DB_PASSWORD is required"))
	}
	if c.Redis.Addr() == "" {
		errs = append(errs, errors.New("REDIS_ADDR is required"))
	}
	if c.Session.TTLDays < 1 {
		errs = append(errs, errors.New("SESSION_TTL_DAYS must be at least 1"))
	}
	return errors.Join(errs...)
}
