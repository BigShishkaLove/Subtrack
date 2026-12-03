package main

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"net/mail"
	"net/url"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgconn"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/redis/go-redis/v9"
	"golang.org/x/crypto/bcrypt"
)

var db *sql.DB
var cache *redis.Client
var loginRE = regexp.MustCompile(`^[\pL\pN_.@-]{3,80}$`)
var tgRE = regexp.MustCompile(`^-?[0-9]{1,20}$`)
var waRE = regexp.MustCompile(`^\+?[0-9]{7,15}$`)
var fakeHash, _ = bcrypt.GenerateFromPassword([]byte("unavailable-account"), bcrypt.DefaultCost)

type Account struct {
	Name       string `json:"name"`
	Login      string `json:"login"`
	Email      string `json:"email"`
	Telegram   string `json:"telegram"`
	Whatsapp   string `json:"whatsapp"`
	Days       int    `json:"days"`
	EmailOn    bool   `json:"emailOn"`
	TelegramOn bool   `json:"telegramOn"`
	WhatsappOn bool   `json:"whatsappOn"`
	Onboarded  bool   `json:"onboarded"`
}
type Subscription struct {
	ID       int64   `json:"id"`
	Service  string  `json:"service"`
	Name     string  `json:"name"`
	Category string  `json:"category"`
	Amount   float64 `json:"amount"`
	Months   int     `json:"months"`
	FirstDue string  `json:"firstDue"`
	Started  string  `json:"started"`
}

func fail(c *gin.Context, code int, message string) {
	c.AbortWithStatusJSON(code, gin.H{"error": message})
}
func internal(c *gin.Context, err error) {
	log.Printf("database operation: %v", err)
	fail(c, 500, "Не удалось выполнить операцию")
}
func validEmail(s string) bool {
	a, e := mail.ParseAddress(s)
	return e == nil && a.Address == s && len(s) <= 254
}
func passwordOK(s string) bool { return len([]rune(s)) >= 8 && len([]byte(s)) <= 72 }
func cookie(c *gin.Context, token string, age int) {
	c.SetSameSite(http.SameSiteStrictMode)
	c.SetCookie("subtrack_session", token, age, "/", "", os.Getenv("COOKIE_SECURE") == "true", true)
}
func identifier(token string) string {
	s := sha256.Sum256([]byte(token))
	return hex.EncodeToString(s[:])
}
func newToken() (string, string) {
	b := make([]byte, 32)
	_, err := rand.Read(b)
	if err != nil {
		panic(err)
	}
	s := hex.EncodeToString(b)
	return s, identifier(s)
}
func uid(c *gin.Context) int64 { return c.MustGet("uid").(int64) }
func requireAccount(c *gin.Context) {
	s, e := c.Cookie("subtrack_session")
	if e != nil || len(s) != 64 {
		fail(c, 401, "Войдите в аккаунт")
		return
	}
	var id int64
	e = db.QueryRowContext(c, "SELECT id FROM users WHERE token=$1 AND expires_at>now()", identifier(s)).Scan(&id)
	if errors.Is(e, sql.ErrNoRows) {
		fail(c, 401, "Сессия истекла")
		return
	}
	if e != nil {
		internal(c, e)
		return
	}
	c.Set("uid", id)
	c.Next()
}
func getAccount(c *gin.Context) {
	var a Account
	e := db.QueryRowContext(c, "SELECT name,login,email,telegram,whatsapp,notify_days,email_on,telegram_on,whatsapp_on,onboarded FROM users WHERE id=$1", uid(c)).Scan(&a.Name, &a.Login, &a.Email, &a.Telegram, &a.Whatsapp, &a.Days, &a.EmailOn, &a.TelegramOn, &a.WhatsappOn, &a.Onboarded)
	if e != nil {
		internal(c, e)
		return
	}
	c.JSON(200, a)
}
func auth(c *gin.Context) {
	var v struct{ Name, Login, Password, Email string }
	if c.ShouldBindJSON(&v) != nil {
		fail(c, 400, "Проверьте данные")
		return
	}
	v.Login = strings.ToLower(strings.TrimSpace(v.Login))
	v.Name = strings.TrimSpace(v.Name)
	v.Email = strings.TrimSpace(v.Email)
	if !loginRE.MatchString(v.Login) || len(v.Password) > 72 {
		fail(c, 400, "Проверьте логин и пароль")
		return
	}
	key := "auth:" + identifier(v.Login) + ":" + c.ClientIP()
	n, e := cache.Eval(c, "local n=redis.call('INCR',KEYS[1]); if n==1 then redis.call('EXPIRE',KEYS[1],300) end; return n", []string{key}).Int()
	if e != nil {
		fail(c, 503, "Сервис входа временно недоступен")
		return
	}
	if n > 15 {
		fail(c, 429, "Слишком много попыток. Попробуйте через 5 минут")
		return
	}
	raw, token := newToken()
	var id int64
	if c.FullPath() == "/api/register" {
		if !passwordOK(v.Password) || v.Name == "" || len([]rune(v.Name)) > 80 || !validEmail(v.Email) {
			fail(c, 400, "Укажите имя, почту и пароль от 8 символов (до 72 байт)")
			return
		}
		h, err := bcrypt.GenerateFromPassword([]byte(v.Password), bcrypt.DefaultCost)
		if err != nil {
			internal(c, err)
			return
		}
		e = db.QueryRowContext(c, "INSERT INTO users(name,login,email,password_hash,token,expires_at) VALUES($1,$2,$3,$4,$5,now()+interval '30 days') RETURNING id", v.Name, v.Login, v.Email, string(h), token).Scan(&id)
	} else {
		var h string
		e = db.QueryRowContext(c, "SELECT id,password_hash FROM users WHERE login=$1", v.Login).Scan(&id, &h)
		if errors.Is(e, sql.ErrNoRows) {
			bcrypt.CompareHashAndPassword(fakeHash, []byte(v.Password))
			fail(c, 401, "Неверный логин или пароль")
			return
		}
		if e == nil && bcrypt.CompareHashAndPassword([]byte(h), []byte(v.Password)) != nil {
			fail(c, 401, "Неверный логин или пароль")
			return
		}
		if e == nil {
			var res sql.Result
			res, e = db.ExecContext(c, "UPDATE users SET token=$1,expires_at=now()+interval '30 days' WHERE id=$2 AND password_hash=$3", token, id, h)
			if e == nil {
				count, _ := res.RowsAffected()
				if count == 0 {
					fail(c, 409, "Повторите вход")
					return
				}
			}
		}
	}
	if e != nil {
		writeError(c, e)
		return
	}
	cache.Del(c, key)
	cookie(c, raw, 30*86400)
	c.Set("uid", id)
	getAccount(c)
}
func writeError(c *gin.Context, e error) {
	var p *pgconn.PgError
	if errors.As(e, &p) {
		if p.Code == "23505" {
			fail(c, 409, "Этот логин уже занят")
			return
		}
		if p.Code == "23503" {
			fail(c, 400, "Сервис не найден")
			return
		}
	}
	internal(c, e)
}
func saveAccount(c *gin.Context) {
	var v struct {
		Account
		CurrentPassword, NewPassword string
	}
	if c.ShouldBindJSON(&v) != nil {
		fail(c, 400, "Проверьте данные")
		return
	}
	v.Login = strings.ToLower(strings.TrimSpace(v.Login))
	v.Name = strings.TrimSpace(v.Name)
	if !loginRE.MatchString(v.Login) || v.Name == "" || len([]rune(v.Name)) > 80 || v.Days < 0 || v.Days > 30 || ((v.EmailOn || v.Email != "") && !validEmail(v.Email)) || ((v.TelegramOn || v.Telegram != "") && !tgRE.MatchString(v.Telegram)) || ((v.WhatsappOn || v.Whatsapp != "") && !waRE.MatchString(v.Whatsapp)) {
		fail(c, 400, "Проверьте контактные данные и срок уведомления")
		return
	}
	tx, e := db.BeginTx(c, nil)
	if e != nil {
		internal(c, e)
		return
	}
	defer tx.Rollback()
	var old, h string
	if e = tx.QueryRowContext(c, "SELECT login,password_hash FROM users WHERE id=$1 FOR UPDATE", uid(c)).Scan(&old, &h); e != nil {
		internal(c, e)
		return
	}
	change := old != v.Login || v.NewPassword != ""
	var raw, token string
	if change {
		if bcrypt.CompareHashAndPassword([]byte(h), []byte(v.CurrentPassword)) != nil {
			fail(c, 403, "Проверьте текущий пароль")
			return
		}
		if v.NewPassword != "" {
			if !passwordOK(v.NewPassword) {
				fail(c, 400, "Пароль должен содержать от 8 символов и до 72 байт")
				return
			}
			hash, err := bcrypt.GenerateFromPassword([]byte(v.NewPassword), bcrypt.DefaultCost)
			if err != nil {
				internal(c, err)
				return
			}
			h = string(hash)
		}
		raw, token = newToken()
	}
	_, e = tx.ExecContext(c, `UPDATE users SET name=$1,login=$2,email=$3,telegram=$4,whatsapp=$5,notify_days=$6,email_on=$7,telegram_on=$8,whatsapp_on=$9,onboarded=$10,password_hash=$11,update_at=now(),token=coalesce(nullif($12,''),token) WHERE id=$13`, v.Name, v.Login, v.Email, v.Telegram, v.Whatsapp, v.Days, v.EmailOn, v.TelegramOn, v.WhatsappOn, v.Onboarded, h, token, uid(c))
	if e != nil {
		writeError(c, e)
		return
	}
	if e = tx.Commit(); e != nil {
		internal(c, e)
		return
	}
	if change {
		cookie(c, raw, 30*86400)
	}
	getAccount(c)
}
func catalog(c *gin.Context) {
	q := strings.ToLower(strings.TrimSpace(c.Query("q")))
	if len(q) > 240 {
		fail(c, 400, "Слишком длинный запрос")
		return
	}
	key := "catalog:v1:" + q
	if b, e := cache.Get(c, key).Bytes(); e == nil {
		c.Data(200, "application/json", b)
		return
	}
	rows, e := db.QueryContext(c, "SELECT payload FROM catalog WHERE strpos(lower(name),$1)>0 ORDER BY CASE id WHEN 'spotify' THEN 0 WHEN 'netflix' THEN 1 WHEN 'youtube' THEN 2 ELSE 3 END,name", q)
	if e != nil {
		internal(c, e)
		return
	}
	defer rows.Close()
	items := []json.RawMessage{}
	for rows.Next() {
		var b []byte
		if e = rows.Scan(&b); e != nil {
			internal(c, e)
			return
		}
		items = append(items, b)
	}
	if e = rows.Err(); e != nil {
		internal(c, e)
		return
	}
	b, _ := json.Marshal(items)
	cache.Set(c, key, b, 15*time.Minute)
	c.Data(200, "application/json", b)
}
func listSubs(c *gin.Context) {
	r, e := db.QueryContext(c, "SELECT id,coalesce(service,''),name,category,amount,months,first_due::text,started::text FROM subscriptions WHERE user_id=$1 ORDER BY id", uid(c))
	if e != nil {
		internal(c, e)
		return
	}
	defer r.Close()
	ss := []Subscription{}
	for r.Next() {
		var s Subscription
		if e = r.Scan(&s.ID, &s.Service, &s.Name, &s.Category, &s.Amount, &s.Months, &s.FirstDue, &s.Started); e != nil {
			internal(c, e)
			return
		}
		ss = append(ss, s)
	}
	if e = r.Err(); e != nil {
		internal(c, e)
		return
	}
	c.JSON(200, ss)
}
func saveSub(c *gin.Context) {
	var s Subscription
	if c.ShouldBindJSON(&s) != nil {
		fail(c, 400, "Проверьте параметры подписки")
		return
	}
	s.Name = strings.TrimSpace(s.Name)
	_, e := time.Parse(time.DateOnly, s.FirstDue)
	_, e2 := time.Parse(time.DateOnly, s.Started)
	if s.Name == "" || len([]rune(s.Name)) > 100 || s.Amount < 0.01 || s.Amount > 1e9 || s.Months < 1 || s.Months > 120 || s.Category == "" || len([]rune(s.Category)) > 60 || e != nil || e2 != nil || s.Started > s.FirstDue {
		fail(c, 400, "Проверьте стоимость, период и даты подписки")
		return
	}
	if c.Request.Method == "POST" {
		e = db.QueryRowContext(c, "INSERT INTO subscriptions(user_id,service,name,category,amount,months,first_due,started) VALUES($1,nullif($2,''),$3,$4,$5,$6,$7,$8) RETURNING id", uid(c), s.Service, s.Name, s.Category, s.Amount, s.Months, s.FirstDue, s.Started).Scan(&s.ID)
	} else {
		id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
		e = db.QueryRowContext(c, "UPDATE subscriptions SET service=nullif($2,''),name=$3,category=$4,amount=$5,months=$6,first_due=$7,started=$8 WHERE user_id=$1 AND id=$9 RETURNING id", uid(c), s.Service, s.Name, s.Category, s.Amount, s.Months, s.FirstDue, s.Started, id).Scan(&s.ID)
	}
	if errors.Is(e, sql.ErrNoRows) {
		fail(c, 404, "Подписка не найдена")
		return
	}
	if e != nil {
		writeError(c, e)
		return
	}
	c.JSON(200, s)
}
func main() {
	var err error
	db, err = sql.Open("pgx", "")
	if err != nil {
		log.Fatal(err)
	}
	db.SetMaxOpenConns(20)
	if err = db.Ping(); err != nil {
		log.Fatal(err)
	}
	cache = redis.NewClient(&redis.Options{Addr: os.Getenv("REDIS_ADDR")})
	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	r.Use(gin.Recovery())
	r.SetTrustedProxies(nil)
	r.Use(func(c *gin.Context) {
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 16000)
		if !strings.Contains(" GET HEAD OPTIONS ", " "+c.Request.Method+" ") {
			if o := c.GetHeader("Origin"); o != "" {
				u, e := url.Parse(o)
				if e != nil || u.Host != c.Request.Host {
					fail(c, 403, "Недопустимый источник")
					return
				}
			}
		}
		c.Header("Cache-Control", "no-store")
		c.Next()
	})
	r.GET("/api/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"ok": true, "email": configured("email"), "telegram": configured("telegram"), "whatsapp": configured("whatsapp")})
	})
	r.StaticFile("/api/openapi.yaml", "/app/api/openapi.yaml")
	r.POST("/api/register", auth)
	r.POST("/api/login", auth)
	r.GET("/api/catalog", catalog)
	a := r.Group("/api", requireAccount)
	a.GET("/me", getAccount)
	a.PUT("/me", saveAccount)
	a.POST("/logout", func(c *gin.Context) {
		s, _ := c.Cookie("subtrack_session")
		_, e := db.ExecContext(c, "UPDATE users SET token=null,expires_at=null WHERE id=$1 AND token=$2", uid(c), identifier(s))
		if e != nil {
			internal(c, e)
			return
		}
		cookie(c, "", -1)
		c.Status(204)
	})
	a.GET("/charges", charges)
	a.GET("/subscriptions", listSubs)
	a.POST("/subscriptions", saveSub)
	a.PUT("/subscriptions/:id", saveSub)
	a.DELETE("/subscriptions/:id", func(c *gin.Context) {
		id, _ := strconv.ParseInt(c.Param("id"), 10, 64)
		res, e := db.ExecContext(c, "DELETE FROM subscriptions WHERE id=$1 AND user_id=$2", id, uid(c))
		if e != nil {
			internal(c, e)
			return
		}
		n, _ := res.RowsAffected()
		if n == 0 {
			fail(c, 404, "Подписка не найдена")
			return
		}
		c.Status(204)
	})
	go reminders(context.Background())
	s := http.Server{Addr: ":8080", Handler: r, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 20 * time.Second, WriteTimeout: 30 * time.Second, IdleTimeout: 60 * time.Second}
	log.Fatal(s.ListenAndServe())
}
