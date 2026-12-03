package config

import "subtrack/pkg/env"

const defaultSessionTTLDays = 30

type Session struct {
	TTLDays      int
	CookieSecure bool
}

func NewSessionConfig() *Session {
	return &Session{
		TTLDays:      env.Int("SESSION_TTL_DAYS", defaultSessionTTLDays),
		CookieSecure: env.Bool("COOKIE_SECURE", false),
	}
}

// CookieMaxAge возвращает время жизни cookie в секундах.
func (s *Session) CookieMaxAge() int { return s.TTLDays * 24 * 60 * 60 }
