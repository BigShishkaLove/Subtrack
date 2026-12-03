package client

import (
	"context"
	"crypto/tls"
	"encoding/base64"
	"errors"
	"fmt"
	"net"
	"net/smtp"
	"subtrack/internal/config"
	"subtrack/internal/domain"
	"subtrack/pkg/validate"
	"time"
)

const (
	smtpDialTimeout = 10 * time.Second
	smtpIOTimeout   = 20 * time.Second
	smtpTLSPort     = "465"
	mailFmt         = "From: %s\r\nTo: %s\r\nSubject: Subtrack\r\nMIME-Version: 1.0\r\n" +
		"Content-Type: text/plain; charset=UTF-8\r\nContent-Transfer-Encoding: base64\r\n\r\n%s\r\n"
)

type Mailer struct {
	cfg config.SMTP
}

func NewMailer(cfg config.SMTP) *Mailer { return &Mailer{cfg: cfg} }

func (m *Mailer) Configured() bool { return m.cfg.Host != "" && m.cfg.From != "" }

func (m *Mailer) Send(_ context.Context, to string, r domain.Reminder) error {
	if !validate.Email(to) || !validate.Email(m.cfg.From) {
		return errors.New("invalid mailbox")
	}

	tlsCfg := &tls.Config{ServerName: m.cfg.Host, MinVersion: tls.VersionTLS12}
	dialer := net.Dialer{Timeout: smtpDialTimeout}
	addr := net.JoinHostPort(m.cfg.Host, m.cfg.Port)

	var (
		conn net.Conn
		err  error
	)
	if m.cfg.Port == smtpTLSPort {
		conn, err = tls.DialWithDialer(&dialer, "tcp", addr, tlsCfg)
	} else {
		conn, err = dialer.Dial("tcp", addr)
	}
	if err != nil {
		return err
	}
	defer conn.Close()
	if err := conn.SetDeadline(time.Now().Add(smtpIOTimeout)); err != nil {
		return err
	}

	c, err := smtp.NewClient(conn, m.cfg.Host)
	if err != nil {
		return err
	}
	defer c.Close()

	if m.cfg.Port != smtpTLSPort {
		if err := c.StartTLS(tlsCfg); err != nil {
			return err
		}
	}
	if m.cfg.User != "" {
		if err := c.Auth(smtp.PlainAuth("", m.cfg.User, m.cfg.Password, m.cfg.Host)); err != nil {
			return err
		}
	}
	if err := c.Mail(m.cfg.From); err != nil {
		return err
	}
	if err := c.Rcpt(to); err != nil {
		return err
	}

	w, err := c.Data()
	if err != nil {
		return err
	}
	body := base64.StdEncoding.EncodeToString([]byte(r.Text()))
	if _, err := fmt.Fprintf(w, mailFmt, m.cfg.From, to, body); err != nil {
		return err
	}
	if err := w.Close(); err != nil {
		return err
	}
	return c.Quit()
}
