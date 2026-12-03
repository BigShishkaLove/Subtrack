package subscription

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"subtrack/internal/db"
	"subtrack/internal/domain"
)

type Repo struct {
	db db.SQL
}

func NewRepo(sqlDB db.SQL) *Repo {
	return &Repo{db: sqlDB}
}

func (r *Repo) List(ctx context.Context, userID int64) ([]domain.Subscription, error) {
	rows, err := db.Conn(ctx, r.db).QueryContext(ctx,
		"SELECT id,coalesce(service,''),name,category,amount,months,first_due::text,started::text FROM subscriptions WHERE user_id=$1 ORDER BY id", userID)
	if err != nil {
		return nil, fmt.Errorf("select subscriptions: %w", err)
	}
	defer rows.Close()

	list := []domain.Subscription{}
	for rows.Next() {
		var s domain.Subscription
		if err := rows.Scan(&s.ID, &s.Service, &s.Name, &s.Category, &s.Amount, &s.Months, &s.FirstDue, &s.Started); err != nil {
			return nil, fmt.Errorf("scan subscription: %w", err)
		}
		list = append(list, s)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate subscriptions: %w", err)
	}
	return list, nil
}

func (r *Repo) Create(ctx context.Context, userID int64, s domain.Subscription) (int64, error) {
	var id int64
	err := db.Conn(ctx, r.db).QueryRowContext(ctx,
		"INSERT INTO subscriptions(user_id,service,name,category,amount,months,first_due,started) VALUES($1,nullif($2,''),$3,$4,$5,$6,$7,$8) RETURNING id",
		userID, s.Service, s.Name, s.Category, s.Amount, s.Months, s.FirstDue, s.Started).Scan(&id)
	if err != nil {
		return 0, fmt.Errorf("insert subscription: %w", db.MapError(err))
	}
	return id, nil
}

func (r *Repo) Update(ctx context.Context, userID, id int64, s domain.Subscription) (int64, error) {
	var updated int64
	err := db.Conn(ctx, r.db).QueryRowContext(ctx,
		"UPDATE subscriptions SET service=nullif($2,''),name=$3,category=$4,amount=$5,months=$6,first_due=$7,started=$8 WHERE user_id=$1 AND id=$9 RETURNING id",
		userID, s.Service, s.Name, s.Category, s.Amount, s.Months, s.FirstDue, s.Started, id).Scan(&updated)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, domain.ErrNotFound
	}
	if err != nil {
		return 0, fmt.Errorf("update subscription: %w", db.MapError(err))
	}
	return updated, nil
}

// Delete возвращает false, если подписка не найдена у этого пользователя.
func (r *Repo) Delete(ctx context.Context, userID, id int64) (bool, error) {
	res, err := db.Conn(ctx, r.db).ExecContext(ctx,
		"DELETE FROM subscriptions WHERE id=$1 AND user_id=$2", id, userID)
	if err != nil {
		return false, fmt.Errorf("delete subscription: %w", err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return false, fmt.Errorf("delete subscription rows: %w", err)
	}
	return n > 0, nil
}
