package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"net/url"
	"time"

	"notifwa/internal/auth"
	"notifwa/internal/auth/mailer"
	"notifwa/internal/broadcast"
	"notifwa/internal/device"
	"notifwa/internal/messaging"
	"notifwa/internal/platform/app"
	"notifwa/internal/platform/config"
	"notifwa/internal/platform/db"
	"notifwa/internal/platform/httpapi"
	"notifwa/internal/platform/realtime"
)

func main() {
	app.Main("api", run)
}

func run(ctx context.Context, log *slog.Logger, cfg config.Config) error {
	pool, err := db.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()

	mail := mailer.New(mailer.Options{
		Host:       cfg.SMTP.Host,
		Port:       cfg.SMTP.Port,
		TLS:        cfg.SMTP.TLS,
		Username:   cfg.SMTP.Username,
		Password:   cfg.SMTP.Password,
		From:       cfg.SMTP.From,
		AppName:    cfg.AppName,
		AppBaseURL: cfg.AppBaseURL,
	})
	if !cfg.SMTP.Configured() {
		log.Warn("SMTP belum dikonfigurasi; pengiriman OTP akan gagal")
	}

	svc, err := auth.New(pool, mail, auth.Options{
		Pepper:         cfg.OTPPepper,
		OTPTTL:         cfg.OTPTTL,
		OTPMaxAttempts: cfg.OTPMaxAttempts,
		AccessTTL:      cfg.AccessTTL,
		RefreshTTL:     cfg.RefreshTTL,
		Google: auth.GoogleConfig{
			ClientID:     cfg.Google.ClientID,
			ClientSecret: cfg.Google.ClientSecret,
			RedirectURL:  cfg.Google.RedirectURL,
		},
	}, log)
	if err != nil {
		return err
	}
	if !cfg.Google.Configured() {
		log.Warn("Google SSO belum dikonfigurasi; tombol login Google akan gagal sampai Client ID/Secret diisi")
	}

	if err := httpapi.SetTrustedProxies(cfg.TrustedProxies); err != nil {
		return err
	}

	origins := append([]string{}, cfg.CORSOrigins...)
	if u, err := url.Parse(cfg.AppBaseURL); err == nil && u.Scheme != "" && u.Host != "" {
		origins = append(origins, u.Scheme+"://"+u.Host)
	}

	authCfg := auth.HTTPConfig{
		CookieSecure: cfg.CookieSecure,
		CookieDomain: cfg.CookieDomain,
		AccessTTL:    cfg.AccessTTL,
		RefreshTTL:   cfg.RefreshTTL,
		Origins:      origins,
		AppBaseURL:   cfg.AppBaseURL,
	}
	authHandler := auth.NewHandler(svc, authCfg, log)
	guard := auth.NewGuard(svc, log, origins)
	if err := realtime.Ensure(ctx, pool); err != nil {
		return err
	}
	hub := realtime.NewHub(pool, log)
	go func() {
		if err := hub.Run(ctx); err != nil {
			log.Error("realtime hub stopped", "error", err)
		}
	}()
	deviceHandler := device.NewHTTP(device.New(pool, log), guard, hub, origins, log)
	msgSvc := messaging.New(pool, log)
	msgHTTP := messaging.NewHTTP(msgSvc, guard, log)
	broadcastHTTP := broadcast.NewHTTP(broadcast.New(pool, msgSvc), guard, log)

	srv := &http.Server{
		Addr:    cfg.HTTPAddr,
		Handler: httpapi.New(httpapi.Deps{
			Log: log, DB: pool, Origins: origins, Auth: authHandler, Devices: deviceHandler,
			Messages: msgHTTP, Conversations: msgHTTP, Broadcasts: broadcastHTTP,
		}),
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       0,
		WriteTimeout:      0,
		IdleTimeout:  60 * time.Second,
	}

	errCh := make(chan error, 1)
	go func() {
		log.Info("api listening", "addr", cfg.HTTPAddr)
		errCh <- srv.ListenAndServe()
	}()

	select {
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), cfg.ShutdownTimeout)
		defer cancel()
		return srv.Shutdown(shutdownCtx)
	case err := <-errCh:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	}
}
