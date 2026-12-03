package reminder

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"subtrack/internal/db"
	"subtrack/internal/domain"
	"time"
)

const (
	billsQuery = `SELECT s.id,s.name,s.amount::text,s.first_due,s.months,u.notify_days,
		u.email,u.telegram,u.whatsapp,u.email_on,u.telegram_on,u.whatsapp_on
		FROM subscriptions s JOIN users u ON u.id=s.user_id
		WHERE (email_on OR telegram_on OR whatsapp_on) AND started<=CURRENT_DATE`

	claimQuery = `INSERT INTO reminders(subscription_id,due,channel,lease_until)
		VALUES($1,$2,$3,now()+interval '10 minutes')
		ON CONFLICT(subscription_id,due,channel) DO UPDATE SET lease_until=excluded.lease_until
		WHERE reminders.sent_at IS NULL AND reminders.lease_until<now()
		RETURNING 1`
)

type Repo struct {
	db db.SQL
}

func NewRepo(sqlDB db.SQL) *Repo {
	return &Repo{db: sqlDB}
}

// Bills возвращает подписки владельцев, у которых включён хотя бы один канал напоминаний.
func (r *Repo) Bills(ctx context.Context) ([]domain.Bill, error) {
	rows, err := db.Conn(ctx, r.db).QueryContext(ctx, billsQuery)
	if err != nil {
		return nil, fmt.Errorf("select bills: %w", err)
	}
	defer rows.Close()

	var bills []domain.Bill
	for rows.Next() {
		var b domain.Bill
		if err := rows.Scan(&b.ID, &b.Name, &b.Amount, &b.Anchor, &b.Months, &b.Days,
			&b.Email.To, &b.Telegram.To, &b.WhatsApp.To,
			&b.Email.On, &b.Telegram.On, &b.WhatsApp.On); err != nil {
			return nil, fmt.Errorf("scan bill: %w", err)
		}
		bills = append(bills, b)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate bills: %w", err)
	}
	return bills, nil
}

// Claim занимает отправку на десять минут. false — уже отправлено или занято другим обработчиком.
func (r *Repo) Claim(ctx context.Context, subscriptionID int64, due time.Time, channel domain.Channel) (bool, error) {
	var claimed int
	err := db.Conn(ctx, r.db).QueryRowContext(ctx, claimQuery, subscriptionID, due, string(channel)).Scan(&claimed)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("claim reminder: %w", err)
	}
	return true, nil
}

func (r *Repo) MarkSent(ctx context.Context, subscriptionID int64, due time.Time, channel domain.Channel) error {
	_, err := db.Conn(ctx, r.db).ExecContext(ctx,
		"UPDATE reminders SET sent_at=now() WHERE subscription_id=$1 AND due=$2 AND channel=$3",
		subscriptionID, due, string(channel))
	if err != nil {
		return fmt.Errorf("mark reminder sent: %w", err)
	}
	return nil
}
