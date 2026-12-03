package catalog

import (
	"context"
	"encoding/json"
	"fmt"

	"subtrack/internal/db"
)

type Repo struct {
	db db.SQL
}

func NewRepo(sqlDB db.SQL) *Repo {
	return &Repo{db: sqlDB}
}

// Search возвращает payload сервисов, в названии которых есть подстрока q (в нижнем регистре).
func (r *Repo) Search(ctx context.Context, q string) ([]json.RawMessage, error) {
	rows, err := db.Conn(ctx, r.db).QueryContext(ctx,
		"SELECT payload FROM catalog WHERE strpos(lower(name),$1)>0 ORDER BY CASE id WHEN 'spotify' THEN 0 WHEN 'netflix' THEN 1 WHEN 'youtube' THEN 2 ELSE 3 END,name", q)
	if err != nil {
		return nil, fmt.Errorf("select catalog: %w", err)
	}
	defer rows.Close()

	items := []json.RawMessage{}
	for rows.Next() {
		var b []byte
		if err := rows.Scan(&b); err != nil {
			return nil, fmt.Errorf("scan catalog item: %w", err)
		}
		items = append(items, b)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate catalog: %w", err)
	}
	return items, nil
}
