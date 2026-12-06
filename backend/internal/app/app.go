package app

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"subtrack/internal/api/http/httpx"
	"subtrack/internal/cache"
	"subtrack/internal/client"
	"subtrack/internal/config"
	"subtrack/internal/db"
	"subtrack/internal/domain"
	"sync"
	"time"

	httptransport "subtrack/internal/api/http"

	httpv1 "subtrack/internal/api/http/v1"
	v1handlers "subtrack/internal/api/http/v1/handlers"

	catalogrepo "subtrack/internal/repo/catalog"
	chargerepo "subtrack/internal/repo/charge"
	reminderrepo "subtrack/internal/repo/reminder"
	subscriptionrepo "subtrack/internal/repo/subscription"
	userrepo "subtrack/internal/repo/user"

	accountsvc "subtrack/internal/services/account"
	authsvc "subtrack/internal/services/auth"
	catalogsvc "subtrack/internal/services/catalog"
	chargesvc "subtrack/internal/services/charge"
	remindersvc "subtrack/internal/services/reminder"
	subscriptionsvc "subtrack/internal/services/subscription"
	telegramlinksvc "subtrack/internal/services/telegramlink"
)

const (
	readHeaderTimeout = 5 * time.Second
	readTimeout       = 20 * time.Second
	writeTimeout      = 30 * time.Second
	idleTimeout       = 60 * time.Second
)

type App struct {
	conf      *config.Config
	db        *db.Client
	cache     *cache.Redis
	srv       *http.Server
	reminders *remindersvc.Service
	telegram  *telegramlinksvc.Service
}

func New(ctx context.Context, conf *config.Config) (*App, error) {
	dbClient, err := db.NewClient(ctx, conf.DB)
	if err != nil {
		return nil, fmt.Errorf("init db client: %w", err)
	}
	redisClient := cache.NewRedis(conf.Redis)

	sqlDB := dbClient.SQL()
	txManager := db.NewTxManager(sqlDB)
	notifiers := client.NewNotifiers(conf.Notify)

	userRepo := userrepo.NewRepo(sqlDB)

	authSvc, err := authsvc.NewService(userRepo, redisClient, redisClient, notifiers.Email, conf.Session.TTLDays)
	if err != nil {
		_ = dbClient.Close()
		_ = redisClient.Close()
		return nil, fmt.Errorf("init auth service: %w", err)
	}
	accountSvc := accountsvc.NewService(userRepo, txManager, redisClient, redisClient, notifiers.Email)
	telegramSvc := telegramlinksvc.NewService(userRepo, redisClient, redisClient, notifiers.Telegram)
	subscriptionSvc := subscriptionsvc.NewService(subscriptionrepo.NewRepo(sqlDB))
	catalogSvc := catalogsvc.NewService(catalogrepo.NewRepo(sqlDB), redisClient)
	chargeSvc := chargesvc.NewService(chargerepo.NewRepo(sqlDB), txManager)
	reminderSvc := remindersvc.NewService(reminderrepo.NewRepo(sqlDB), []remindersvc.Channel{
		{Name: domain.ChannelEmail, Sender: notifiers.Email},
		{Name: domain.ChannelTelegram, Sender: notifiers.Telegram},
		{Name: domain.ChannelWhatsApp, Sender: notifiers.WhatsApp},
	})

	cookie := httpx.Cookie{Secure: conf.Session.CookieSecure, MaxAge: conf.Session.CookieMaxAge()}

	router, err := httptransport.NewRouter(httptransport.Deps{
		Health:         httptransport.NewHealthHandler(sqlDB, redisClient),
		SwaggerEnabled: conf.App.SwaggerEnabled,
		TrustedProxies: conf.App.TrustedProxies,
		V1: httpv1.Deps{
			Health:        v1handlers.NewHealthHandler(notifiers),
			Auth:          v1handlers.NewAuthHandler(authSvc, accountSvc, cookie),
			Account:       v1handlers.NewAccountHandler(accountSvc, cookie),
			Telegram:      v1handlers.NewTelegramHandler(telegramSvc),
			Catalog:       v1handlers.NewCatalogHandler(catalogSvc),
			Subscriptions: v1handlers.NewSubscriptionHandler(subscriptionSvc),
			Charges:       v1handlers.NewChargeHandler(chargeSvc),
			Authenticator: authSvc,
		},
	})
	if err != nil {
		_ = dbClient.Close()
		_ = redisClient.Close()
		return nil, fmt.Errorf("init router: %w", err)
	}

	return &App{
		conf:      conf,
		db:        dbClient,
		cache:     redisClient,
		reminders: reminderSvc,
		telegram:  telegramSvc,
		srv: &http.Server{
			Addr:              conf.App.HTTPAddr,
			Handler:           router,
			ReadHeaderTimeout: readHeaderTimeout,
			ReadTimeout:       readTimeout,
			WriteTimeout:      writeTimeout,
			IdleTimeout:       idleTimeout,
		},
	}, nil
}

func (a *App) Run(ctx context.Context) error {
	workerCtx, stopWorker := context.WithCancel(ctx)
	defer stopWorker()

	var wg sync.WaitGroup
	for _, run := range []func(context.Context){a.reminders.Run, a.telegram.Run} {
		wg.Add(1)
		go func() {
			defer wg.Done()
			run(workerCtx)
		}()
	}
	defer wg.Wait()

	errCh := make(chan error, 1)
	go func() {
		if err := a.srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
		close(errCh)
	}()

	select {
	case err := <-errCh:
		return err
	case <-ctx.Done():
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(),
		time.Duration(a.conf.App.ShutdownTimeoutSec)*time.Second)
	defer cancel()

	if err := a.srv.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("shutdown http server: %w", err)
	}
	return nil
}

func (a *App) Close() {
	_ = a.cache.Close()
	_ = a.db.Close()
}
