package main

import (
	"bytes"
	"context"
	"crypto/tls"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"net/smtp"
	"os"
	"strings"
	"time"
)

func configured(channel string) bool {
	switch channel {
	case "email":
		return os.Getenv("SMTP_HOST") != "" && os.Getenv("SMTP_FROM") != ""
	case "telegram":
		return os.Getenv("TELEGRAM_BOT_TOKEN") != ""
	case "whatsapp":
		return os.Getenv("WHATSAPP_ACCESS_TOKEN") != "" && os.Getenv("WHATSAPP_PHONE_ID") != "" && os.Getenv("WHATSAPP_TEMPLATE") != ""
	}
	return false
}

// Clamp to the last day of the target month, preserving the original billing day.
func nextDate(anchor, today time.Time, months int) time.Time {
	if !anchor.Before(today) {
		return anchor
	}
	delta := (today.Year()-anchor.Year())*12 + int(today.Month()-anchor.Month())
	at := func(n int) time.Time {
		first := time.Date(anchor.Year(), anchor.Month()+time.Month(n*months), 1, 0, 0, 0, 0, time.UTC)
		last := first.AddDate(0, 1, -1).Day()
		return first.AddDate(0, 0, min(anchor.Day(), last)-1)
	}
	n := delta / months
	d := at(n)
	if d.Before(today) {
		return at(n + 1)
	}
	return d
}

type bill struct {
	id               int64
	name, amount     string
	anchor           time.Time
	months, days     int
	email, tg, wa    string
	emOn, tgOn, waOn bool
}

func reminders(ctx context.Context) {
	for {
		if err := scanDue(ctx); err != nil {
			log.Print("reminder scan: ", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(5 * time.Minute):
		}
	}
}
func scanDue(ctx context.Context) error {
	today := time.Now().UTC().Truncate(24 * time.Hour)
	rows, e := db.QueryContext(ctx, `SELECT s.id,s.name,s.amount::text,s.first_due,s.months,u.notify_days,u.email,u.telegram,u.whatsapp,u.email_on,u.telegram_on,u.whatsapp_on FROM subscriptions s JOIN users u ON u.id=s.user_id WHERE (email_on OR telegram_on OR whatsapp_on) AND started<=CURRENT_DATE`)
	if e != nil {
		return e
	}
	defer rows.Close()
	for rows.Next() {
		var b bill
		if e = rows.Scan(&b.id, &b.name, &b.amount, &b.anchor, &b.months, &b.days, &b.email, &b.tg, &b.wa, &b.emOn, &b.tgOn, &b.waOn); e != nil {
			return e
		}
		due := nextDate(b.anchor, today, b.months)
		if due.After(today.AddDate(0, 0, b.days)) {
			continue
		}
		for _, ch := range []struct {
			name, to string
			on       bool
		}{{"email", b.email, b.emOn}, {"telegram", b.tg, b.tgOn}, {"whatsapp", b.wa, b.waOn}} {
			if !ch.on || ch.to == "" || !configured(ch.name) {
				continue
			}
			var claimed int
			e = db.QueryRowContext(ctx, `INSERT INTO reminders(subscription_id,due,channel,lease_until) VALUES($1,$2,$3,now()+interval '10 minutes') ON CONFLICT(subscription_id,due,channel) DO UPDATE SET lease_until=excluded.lease_until WHERE reminders.sent_at IS NULL AND reminders.lease_until<now() RETURNING 1`, b.id, due, ch.name).Scan(&claimed)
			if errors.Is(e, sql.ErrNoRows) {
				continue
			}
			if e != nil {
				return e
			}
			if err := sendReminder(ctx, ch.name, ch.to, b.name, b.amount, due.Format("02.01.2006")); err != nil {
				log.Printf("reminder delivery failed: subscription=%d channel=%s", b.id, ch.name)
				continue
			}
			if _, e = db.ExecContext(ctx, "UPDATE reminders SET sent_at=now() WHERE subscription_id=$1 AND due=$2 AND channel=$3", b.id, due, ch.name); e != nil {
				return e
			}
		}
	}
	return rows.Err()
}
func sendReminder(ctx context.Context, channel, to, name, amount, date string) error {
	message := fmt.Sprintf("Subtrack · %s\nСледующее списание %s ₽ запланировано на %s.", name, amount, date)
	if channel == "email" {
		return sendMail(to, message)
	}
	endpoint := ""
	var payload any
	if channel == "telegram" {
		endpoint = "https://api.telegram.org/bot" + os.Getenv("TELEGRAM_BOT_TOKEN") + "/sendMessage"
		payload = map[string]any{"chat_id": to, "text": message}
	} else {
		endpoint = "https://graph.facebook.com/v23.0/" + os.Getenv("WHATSAPP_PHONE_ID") + "/messages"
		lang := os.Getenv("WHATSAPP_LANGUAGE")
		if lang == "" {
			lang = "ru"
		}
		args := []map[string]string{}
		for _, p := range []string{name, amount, date} {
			args = append(args, map[string]string{"type": "text", "text": p})
		}
		payload = map[string]any{"messaging_product": "whatsapp", "to": strings.TrimPrefix(to, "+"), "type": "template", "template": map[string]any{"name": os.Getenv("WHATSAPP_TEMPLATE"), "language": map[string]string{"code": lang}, "components": []any{map[string]any{"type": "body", "parameters": args}}}}
	}
	b, e := json.Marshal(payload)
	if e != nil {
		return e
	}
	req, e := http.NewRequestWithContext(ctx, "POST", endpoint, bytes.NewReader(b))
	if e != nil {
		return e
	}
	req.Header.Set("Content-Type", "application/json")
	if channel == "whatsapp" {
		req.Header.Set("Authorization", "Bearer "+os.Getenv("WHATSAPP_ACCESS_TOKEN"))
	}
	resp, e := (&http.Client{Timeout: 15 * time.Second}).Do(req)
	if e != nil {
		return e
	}
	defer resp.Body.Close()
	if resp.StatusCode/100 != 2 {
		return fmt.Errorf("provider HTTP %d", resp.StatusCode)
	}
	return nil
}
func sendMail(to, message string) error {
	host := os.Getenv("SMTP_HOST")
	port := os.Getenv("SMTP_PORT")
	if port == "" {
		port = "587"
	}
	from := os.Getenv("SMTP_FROM")
	if !validEmail(to) || !validEmail(from) {
		return errors.New("invalid mailbox")
	}
	d := net.Dialer{Timeout: 10 * time.Second}
	cfg := &tls.Config{ServerName: host, MinVersion: tls.VersionTLS12}
	var conn net.Conn
	var e error
	if port == "465" {
		conn, e = tls.DialWithDialer(&d, "tcp", net.JoinHostPort(host, port), cfg)
	} else {
		conn, e = d.Dial("tcp", net.JoinHostPort(host, port))
	}
	if e != nil {
		return e
	}
	defer conn.Close()
	conn.SetDeadline(time.Now().Add(20 * time.Second))
	c, e := smtp.NewClient(conn, host)
	if e != nil {
		return e
	}
	defer c.Close()
	if port != "465" {
		if e = c.StartTLS(cfg); e != nil {
			return e
		}
	}
	if user := os.Getenv("SMTP_USER"); user != "" {
		if e = c.Auth(smtp.PlainAuth("", user, os.Getenv("SMTP_PASSWORD"), host)); e != nil {
			return e
		}
	}
	if e = c.Mail(from); e != nil {
		return e
	}
	if e = c.Rcpt(to); e != nil {
		return e
	}
	w, e := c.Data()
	if e != nil {
		return e
	}
	_, e = fmt.Fprintf(w, "From: %s\r\nTo: %s\r\nSubject: Subtrack\r\nMIME-Version: 1.0\r\nContent-Type: text/plain; charset=UTF-8\r\nContent-Transfer-Encoding: base64\r\n\r\n%s\r\n", from, to, base64.StdEncoding.EncodeToString([]byte(message)))
	if e != nil {
		return e
	}
	if e = w.Close(); e != nil {
		return e
	}
	return c.Quit()
}
