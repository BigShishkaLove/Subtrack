package user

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

// IDByToken возвращает владельца действующей сессии по хешу токена.
func (r *Repo) IDByToken(ctx context.Context, tokenHash string) (int64, error) {
	var id int64
	err := db.Conn(ctx, r.db).QueryRowContext(ctx,
		"SELECT id FROM users WHERE token=$1 AND expires_at>now()", tokenHash).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, domain.ErrNotFound
	}
	if err != nil {
		return 0, fmt.Errorf("select user by token: %w", err)
	}
	return id, nil
}

func (r *Repo) Account(ctx context.Context, id int64) (domain.Account, error) {
	var a domain.Account
	err := db.Conn(ctx, r.db).QueryRowContext(ctx,
		"SELECT name,login,email,telegram,whatsapp,notify_days,email_on,telegram_on,whatsapp_on,onboarded FROM users WHERE id=$1", id).
		Scan(&a.Name, &a.Login, &a.Email, &a.Telegram, &a.Whatsapp, &a.NotifyDays, &a.EmailOn, &a.TelegramOn, &a.WhatsappOn, &a.Onboarded)
	if errors.Is(err, sql.ErrNoRows) {
		return a, domain.ErrNotFound
	}
	if err != nil {
		return a, fmt.Errorf("select account: %w", err)
	}
	return a, nil
}

func (r *Repo) Create(ctx context.Context, reg domain.Registration, passHash, tokenHash string, ttlDays int) (int64, error) {
	var id int64
	err := db.Conn(ctx, r.db).QueryRowContext(ctx,
		`INSERT INTO users(name,login,email,password_hash,email_verified,token,expires_at)
		VALUES($1,$2,$3,$4,true,$5,now()+make_interval(days => $6::int)) RETURNING id`,
		reg.Name, reg.Login, reg.Email, passHash, tokenHash, ttlDays).Scan(&id)
	if err != nil {
		return 0, fmt.Errorf("insert user: %w", db.MapError(err))
	}
	return id, nil
}

func (r *Repo) LoginExists(ctx context.Context, login string) (bool, error) {
	var exists bool
	err := db.Conn(ctx, r.db).QueryRowContext(ctx,
		"SELECT EXISTS(SELECT 1 FROM users WHERE login=$1)", login).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("check login exists: %w", err)
	}
	return exists, nil
}

func (r *Repo) AuthUserByLogin(ctx context.Context, login string) (domain.AuthUser, error) {
	var u domain.AuthUser
	err := db.Conn(ctx, r.db).QueryRowContext(ctx,
		"SELECT id,name,login,email,password_hash,email_verified FROM users WHERE login=$1", login).
		Scan(&u.ID, &u.Name, &u.Login, &u.Email, &u.PassHash, &u.EmailVerified)
	if errors.Is(err, sql.ErrNoRows) {
		return u, domain.ErrNotFound
	}
	if err != nil {
		return u, fmt.Errorf("select auth user by login: %w", err)
	}
	return u, nil
}

func (r *Repo) VerifyAndRotateToken(ctx context.Context, id int64, tokenHash string, ttlDays int) error {
	res, err := db.Conn(ctx, r.db).ExecContext(ctx,
		"UPDATE users SET email_verified=true,token=$1,expires_at=now()+make_interval(days => $3::int),update_at=now() WHERE id=$2",
		tokenHash, id, ttlDays)
	if err != nil {
		return fmt.Errorf("verify and rotate token: %w", db.MapError(err))
	}
	n, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("verify and rotate token rows: %w", err)
	}
	if n == 0 {
		return domain.ErrNotFound
	}
	return nil
}

// PasswordByLogin возвращает id и хеш пароля пользователя.
func (r *Repo) PasswordByLogin(ctx context.Context, login string) (int64, string, error) {
	var (
		id   int64
		hash string
	)
	err := db.Conn(ctx, r.db).QueryRowContext(ctx,
		"SELECT id,password_hash FROM users WHERE login=$1", login).Scan(&id, &hash)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, "", domain.ErrNotFound
	}
	if err != nil {
		return 0, "", fmt.Errorf("select user by login: %w", err)
	}
	return id, hash, nil
}

// RotateToken заменяет сессию, только если хеш пароля не изменился. false — запись изменилась параллельно.
func (r *Repo) RotateToken(ctx context.Context, id int64, passHash, tokenHash string, ttlDays int) (bool, error) {
	res, err := db.Conn(ctx, r.db).ExecContext(ctx,
		"UPDATE users SET token=$1,expires_at=now()+make_interval(days => $4::int) WHERE id=$2 AND password_hash=$3",
		tokenHash, id, passHash, ttlDays)
	if err != nil {
		return false, fmt.Errorf("rotate token: %w", db.MapError(err))
	}
	n, err := res.RowsAffected()
	if err != nil {
		return false, fmt.Errorf("rotate token rows: %w", err)
	}
	return n > 0, nil
}

func (r *Repo) ClearToken(ctx context.Context, id int64, tokenHash string) error {
	_, err := db.Conn(ctx, r.db).ExecContext(ctx,
		"UPDATE users SET token=null,expires_at=null WHERE id=$1 AND token=$2", id, tokenHash)
	if err != nil {
		return fmt.Errorf("clear token: %w", err)
	}
	return nil
}

// LockCredentials блокирует строку пользователя (FOR UPDATE) и возвращает логин и хеш пароля.
func (r *Repo) LockCredentials(ctx context.Context, id int64) (string, string, error) {
	var login, hash string
	err := db.Conn(ctx, r.db).QueryRowContext(ctx,
		"SELECT login,password_hash FROM users WHERE id=$1 FOR UPDATE", id).Scan(&login, &hash)
	if errors.Is(err, sql.ErrNoRows) {
		return "", "", domain.ErrNotFound
	}
	if err != nil {
		return "", "", fmt.Errorf("lock user: %w", err)
	}
	return login, hash, nil
}

// Update сохраняет профиль. Пустой tokenHash оставляет текущий токен без изменений.
func (r *Repo) Update(ctx context.Context, id int64, a domain.Account, passHash, tokenHash string) error {
	_, err := db.Conn(ctx, r.db).ExecContext(ctx,
		`UPDATE users
		SET name=$1,login=$2,email=$3,telegram=$4,whatsapp=$5,notify_days=$6,
			email_on=$7,telegram_on=$8,whatsapp_on=$9,onboarded=$10,
			password_hash=$11,update_at=now(),token=coalesce(nullif($12,''),token)
		WHERE id=$13`,
		a.Name, a.Login, a.Email, a.Telegram, a.Whatsapp, a.NotifyDays, a.EmailOn, a.TelegramOn, a.WhatsappOn, a.Onboarded, passHash, tokenHash, id)
	if err != nil {
		return fmt.Errorf("update user: %w", db.MapError(err))
	}
	return nil
}
