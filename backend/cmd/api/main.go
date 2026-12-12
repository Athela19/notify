package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"time"

	"notifwa/internal/admin"
	"notifwa/internal/apikey"
	"notifwa/internal/audit"
	"notifwa/internal/auditapi"
	"notifwa/internal/auth"
	"notifwa/internal/auth/mailer"
	"notifwa/internal/broadcast"
	"notifwa/internal/dashboard"
	"notifwa/internal/device"
	"notifwa/internal/limits"
	"notifwa/internal/messaging"
	metapkg "notifwa/internal/meta"
	"notifwa/internal/platform/app"
	"notifwa/internal/platform/config"
	"notifwa/internal/platform/db"
	"notifwa/internal/platform/httpapi"
	"notifwa/internal/platform/httpdocs"
	"notifwa/internal/platform/metrics"
	"notifwa/internal/platform/realtime"
	"notifwa/internal/tenant"
	"notifwa/internal/webhook"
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
		Pepper:           cfg.OTPPepper,
		OTPTTL:           cfg.OTPTTL,
		OTPMaxAttempts:   cfg.OTPMaxAttempts,
		AccessTTL:        cfg.AccessTTL,
		RefreshTTL:       cfg.RefreshTTL,
		SuperAdminEmails: cfg.SuperAdminEmails,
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
	if cfg.Env == "production" && cfg.MetricsToken == "" {
		log.Warn("METRICS_TOKEN kosong; /internal/metrics hanya menerima akses loopback")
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
	limitsSvc := limits.New(pool, log)
	rateLimiter := limits.NewRateLimiter(pool, log)
	keySvc := apikey.New(pool, log)
	keySvc.SetLimits(limitsSvc, rateLimiter)
	guard.SetAPIKeyAuthenticator(keySvc)
	publicMW := limits.NewMiddleware(limitsSvc, rateLimiter, log)
	publicMW.IPFunc = httpapi.ClientIP
	authHandler = publicMW.PublicIP(authHandler)
	limitsAdminHandler := limits.NewHTTP(limitsSvc, pool, log, func(r *http.Request) (string, string, string, bool) {
		user, okUser := auth.UserFrom(r.Context())
		tenant, okTenant := auth.TenantFrom(r.Context())
		if !okUser || !okTenant {
			return "", "", "", false
		}
		return tenant.ID, user.ID, user.Role, true
	}, guard.Session, guard.CSRF)
	adminSvc := admin.New(pool, log)
	adminSvc.SetLimits(limitsSvc)
	adminModHandler := admin.NewHTTP(adminSvc, guard, log)
	adminHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/v1/admin/settings" || (strings.HasPrefix(r.URL.Path, "/api/v1/admin/tenants/") && strings.HasSuffix(r.URL.Path, "/settings")) {
			limitsAdminHandler.ServeHTTP(w, r)
			return
		}
		adminModHandler.ServeHTTP(w, r)
	})
	webhookSvc, err := webhook.New(pool, log, webhook.Options{
		SecretKey: cfg.WebhookSecretKey,
		AllowHTTP: cfg.Env != "production",
		Limits:    limitsSvc,
	})
	if err != nil {
		return err
	}
	if err := realtime.Ensure(ctx, pool); err != nil {
		return err
	}
	hub := realtime.NewHub(pool, log)
	go func() {
		if err := hub.Run(ctx); err != nil {
			log.Error("realtime hub stopped", "error", err)
		}
	}()
	deviceSvc := device.New(pool, log)
	deviceSvc.SetLimits(limitsSvc)
	deviceHandler := device.NewHTTP(deviceSvc, guard, hub, origins, log)
	tenantHandler := tenant.NewHTTP(tenant.New(pool, log), guard, log)
	apiKeyHandler := apikey.NewHTTP(keySvc, guard, log)
	webhookHandler := webhook.NewHTTP(webhookSvc, guard, log)
	auditHandler := auditapi.NewHTTP(audit.New(pool, log), guard, log)
	metaHandler := metapkg.NewHTTP(guard, log)
	msgSvc := messaging.New(pool, log)
	msgSvc.SetQueueLimit(cfg.QueueLimit)
	msgSvc.SetSendPace(cfg.SendPaceMin(), cfg.SendPaceJitter())
	msgSvc.Store().SetEventSink(webhookSvc)
	msgHTTP := messaging.NewHTTP(msgSvc, guard, log)
	broadcastSvc := broadcast.New(pool, msgSvc)
	broadcastSvc.SetMaxRecipients(cfg.BroadcastMaxRecipients)
	broadcastHTTP := broadcast.NewHTTP(broadcastSvc, guard, log)
	dashboardSvc := dashboard.New(pool)
	dashboardSvc.SetLimits(limitsSvc)
	dashboardHTTP := dashboard.NewHTTP(dashboardSvc, guard, log)
	realtimeWS := &realtime.WSHandler{
		Hub:         hub,
		OriginHosts: realtime.OriginHosts(origins),
		RequireUser: func(w http.ResponseWriter, r *http.Request) (string, bool) {
			user, ok := auth.UserFrom(r.Context())
			if !ok {
				httpapi.WriteError(w, r, http.StatusUnauthorized, "UNAUTHORIZED", "Sesi Anda sudah berakhir. Silakan masuk lagi.")
				return "", false
			}
			if user.EmailVerifiedAt == nil {
				httpapi.WriteError(w, r, http.StatusForbidden, "EMAIL_NOT_VERIFIED", "Email Anda belum diverifikasi. Verifikasi dulu ya.")
				return "", false
			}
			tenant, ok := auth.TenantFrom(r.Context())
			if !ok {
				httpapi.WriteError(w, r, http.StatusUnauthorized, "UNAUTHORIZED", "Sesi Anda sudah berakhir. Silakan masuk lagi.")
				return "", false
			}
			return tenant.ID, true
		},
		OnAcceptFail: func(r *http.Request, err error) {
			log.Warn("tenant websocket accept failed",
				"request_id", httpapi.RequestIDFrom(r.Context()),
				"error", err,
			)
		},
	}

	var docs http.Handler
	if cfg.SwaggerEnabled {
		docs = httpdocs.New()
	}

	srv := &http.Server{
		Addr: cfg.HTTPAddr,
		Handler: httpapi.New(httpapi.Deps{
			Log: log, DB: pool, Origins: origins, Auth: authHandler, Tenant: tenantHandler, Devices: deviceHandler,
			Messages: msgHTTP, Conversations: msgHTTP, Broadcasts: broadcastHTTP,
			Dashboard: dashboardHTTP, APIKeys: apiKeyHandler, Webhooks: webhookHandler, AuditLogs: auditHandler,
			Realtime: http.HandlerFunc(guard.Session(realtimeWS.ServeHTTP)),
			Metrics:  metrics.Default, MetricsToken: cfg.MetricsToken, Env: cfg.Env,
			Docs: docs, Admin: adminHandler, Meta: metaHandler,
		}),
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       0,
		WriteTimeout:      0,
		IdleTimeout:       60 * time.Second,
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
