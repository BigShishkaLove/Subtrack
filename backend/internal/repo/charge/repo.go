package charge

import (
	"context"
	"fmt"
	"subtrack/internal/db"
	"subtrack/internal/domain"
)

const monthlyQuery = `WITH future AS (
 SELECT (s.first_due + make_interval(months => n*s.months))::date AS due,s.amount FROM subscriptions s,
 LATERAL generate_series(
   greatest(0,(($2-extract(year from s.first_due)::int)*12-extract(month from s.first_due)::int)/s.months),
   greatest(0,(($2-extract(year from s.first_due)::int)*12+12)/s.months)
 ) n
 WHERE s.user_id=$1
 ), year_charges AS (
 SELECT due,amount FROM charges WHERE user_id=$1 UNION ALL SELECT due,amount FROM future WHERE due>current_date
 ) SELECT extract(month from due)::int,sum(amount)::float8 FROM year_charges
 WHERE due>=make_date($2,1,1) AND due<make_date($2+1,1,1) GROUP BY 1`

type Repo struct {
	db db.SQL
}

func NewRepo(sqlDB db.SQL) *Repo {
	return &Repo{db: sqlDB}
}

// Record фиксирует календарные начисления пользователя по текущую дату включительно.
func (r *Repo) Record(ctx context.Context, userID int64) error {
	_, err := db.Conn(ctx, r.db).ExecContext(ctx,
		"SELECT record_charges(s) FROM subscriptions s WHERE user_id=$1", userID)
	if err != nil {
		return fmt.Errorf("record charges: %w", err)
	}
	return nil
}

// Monthly возвращает сумму списаний по месяцам года: историю и будущие платежи.
func (r *Repo) Monthly(ctx context.Context, userID int64, year int) (domain.MonthlyTotals, error) {
	var totals domain.MonthlyTotals

	rows, err := db.Conn(ctx, r.db).QueryContext(ctx, monthlyQuery, userID, year)
	if err != nil {
		return totals, fmt.Errorf("select monthly charges: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var (
			month int
			sum   float64
		)
		if err := rows.Scan(&month, &sum); err != nil {
			return totals, fmt.Errorf("scan monthly charge: %w", err)
		}
		totals[month-1] = sum
	}
	if err := rows.Err(); err != nil {
		return totals, fmt.Errorf("iterate monthly charges: %w", err)
	}
	return totals, nil
}
