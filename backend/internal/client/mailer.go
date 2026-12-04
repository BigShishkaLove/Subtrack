package client

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/tls"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"mime"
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
	b64LineWidth    = 76
)

type Mailer struct {
	cfg config.SMTP
}

func NewMailer(cfg config.SMTP) *Mailer { return &Mailer{cfg: cfg} }

func (m *Mailer) Configured() bool { return m.cfg.Host != "" && m.cfg.From != "" }

func (m *Mailer) Send(_ context.Context, to string, r domain.Reminder) error {
	subject, textBody, htmlBody, err := renderReminderEmail(r)
	if err != nil {
		return err
	}
	return m.sendMail(to, subject, textBody, htmlBody)
}

func (m *Mailer) SendVerificationCode(_ context.Context, to, name, code string, ttlMinutes int) error {
	subject, textBody, htmlBody, err := renderVerificationEmail(name, code, ttlMinutes)
	if err != nil {
		return err
	}
	return m.sendMail(to, subject, textBody, htmlBody)
}

func (m *Mailer) sendMail(to, subject, textBody, htmlBody string) error {
	if !validate.Email(to) || !validate.Email(m.cfg.From) {
		return errors.New("invalid mailbox")
	}

	msg, err := buildMIME(m.cfg.From, to, subject, textBody, htmlBody)
	if err != nil {
		return err
	}

	c, err := m.dialSMTP()
	if err != nil {
		return err
	}
	defer c.Close()

	return m.deliverSMTP(c, to, msg)
}

func (m *Mailer) dialSMTP() (*smtp.Client, error) {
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
		return nil, err
	}
	if err := conn.SetDeadline(time.Now().Add(smtpIOTimeout)); err != nil {
		_ = conn.Close()
		return nil, err
	}

	c, err := smtp.NewClient(conn, m.cfg.Host)
	if err != nil {
		_ = conn.Close()
		return nil, err
	}
	if err := m.prepareSMTP(c, tlsCfg); err != nil {
		_ = c.Close()
		return nil, err
	}
	return c, nil
}

func (m *Mailer) prepareSMTP(c *smtp.Client, tlsCfg *tls.Config) error {
	if m.cfg.Port != smtpTLSPort {
		if ok, _ := c.Extension("STARTTLS"); ok {
			if err := c.StartTLS(tlsCfg); err != nil {
				return err
			}
		}
	}
	if m.cfg.User != "" {
		return c.Auth(smtp.PlainAuth("", m.cfg.User, m.cfg.Password, m.cfg.Host))
	}
	return nil
}

func (m *Mailer) deliverSMTP(c *smtp.Client, to string, msg []byte) error {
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
	if _, err := w.Write(msg); err != nil {
		return err
	}
	if err := w.Close(); err != nil {
		return err
	}
	return c.Quit()
}

func buildMIME(from, to, subject, textBody, htmlBody string) ([]byte, error) {
	b := make([]byte, 12)
	if _, err := rand.Read(b); err != nil {
		return nil, err
	}
	boundary := "subtrack-" + hex.EncodeToString(b)

	var buf bytes.Buffer
	fmt.Fprintf(&buf, "From: Subtrack <%s>\r\n", from)
	fmt.Fprintf(&buf, "To: %s\r\n", to)
	fmt.Fprintf(&buf, "Subject: %s\r\n", mime.BEncoding.Encode("utf-8", subject))
	fmt.Fprintf(&buf, "Date: %s\r\n", time.Now().UTC().Format(time.RFC1123Z))
	buf.WriteString("MIME-Version: 1.0\r\n")
	fmt.Fprintf(&buf, "Content-Type: multipart/alternative; boundary=%q\r\n\r\n", boundary)

	writePart := func(contentType, body string) {
		fmt.Fprintf(&buf, "--%s\r\n", boundary)
		fmt.Fprintf(&buf, "Content-Type: %s; charset=UTF-8\r\n", contentType)
		buf.WriteString("Content-Transfer-Encoding: base64\r\n\r\n")
		buf.WriteString(wrapBase64(body))
		buf.WriteString("\r\n")
	}

	writePart("text/plain", textBody)
	writePart("text/html", htmlBody)
	fmt.Fprintf(&buf, "--%s--\r\n", boundary)

	return buf.Bytes(), nil
}

func wrapBase64(s string) string {
	enc := base64.StdEncoding.EncodeToString([]byte(s))
	var buf bytes.Buffer
	for i := 0; i < len(enc); i += b64LineWidth {
		end := min(i+b64LineWidth, len(enc))
		buf.WriteString(enc[i:end])
		buf.WriteString("\r\n")
	}
	return buf.String()
}
