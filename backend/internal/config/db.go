package config

import (
	"net"
	"net/url"
	"strconv"

	"subtrack/pkg/env"
)

const (
	defaultPostgresPort   = 5432
	defaultDBMaxOpenConns = 20
	defaultDBSSLMode      = "disable"
)

type DB struct {
	host         string
	port         int
	user         string
	pass         string
	name         string
	sslMode      string
	maxOpenConns int
}

func NewDBConfig() *DB {
	return &DB{
		host:         env.String("DB_HOST", ""),
		port:         env.Int("DB_PORT", defaultPostgresPort),
		user:         env.String("DB_USERNAME", ""),
		pass:         env.String("DB_PASSWORD", ""),
		name:         env.String("DB_NAME", ""),
		sslMode:      env.String("DB_SSLMODE", defaultDBSSLMode),
		maxOpenConns: env.Int("DB_MAX_OPEN_CONNS", defaultDBMaxOpenConns),
	}
}

func (c *DB) Host() string      { return c.host }
func (c *DB) Port() int         { return c.port }
func (c *DB) User() string      { return c.user }
func (c *DB) Pass() string      { return c.pass }
func (c *DB) Name() string      { return c.name }
func (c *DB) MaxOpenConns() int { return c.maxOpenConns }

// DSN возвращает строку подключения в формате URL (спецсимволы экранируются).
func (c *DB) DSN() string {
	u := url.URL{
		Scheme:   "postgres",
		User:     url.UserPassword(c.user, c.pass),
		Host:     net.JoinHostPort(c.host, strconv.Itoa(c.port)),
		Path:     "/" + c.name,
		RawQuery: url.Values{"sslmode": {c.sslMode}}.Encode(),
	}
	return u.String()
}
