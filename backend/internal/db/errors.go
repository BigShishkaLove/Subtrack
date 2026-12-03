package db

import (
	"errors"

	"github.com/jackc/pgx/v5/pgconn"

	"subtrack/internal/domain"
)

const (
	pgUniqueViolation     = "23505"
	pgForeignKeyViolation = "23503"
)

// MapError переводит известные ошибки PostgreSQL в ошибки предметной области.
func MapError(err error) error {
	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) {
		return err
	}
	switch pgErr.Code {
	case pgUniqueViolation:
		return domain.Conflict("Этот логин уже занят")
	case pgForeignKeyViolation:
		return domain.Invalid("Сервис не найден")
	}
	return err
}
