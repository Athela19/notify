package tests

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"notifwa/internal/auth"
	"notifwa/internal/auth/mailer"
	"notifwa/internal/platform/httpapi"
)

// TestAuthHTTPIntegration menguji lapisan HTTP auth secara end-to-end:
// registrasi/OTP/login/refresh/sesi/profil/lupa-reset melalui handler
// httpapi dengan cookie sungguhan dari Set-Cookie — bukan pemanggilan
// service langsung seperti TestAuthFlowIntegration.
func TestAuthHTTPIntegration(t *testing.T) {
	dsn := testDSN(t)

	ctx, cancel := context.WithTimeout(context.Background(), 600*time.Second)
	defer cancel()

	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	if err := pool.Ping(ctx); err != nil {
		t.Fatal(err)
	}

	log := discardLogger()
	mail := newCaptureMailer()
	origins := []string{"http://localhost:5173"}
	authSvc, err := auth.New(pool, mail, auth.Options{
		Pepper:         "test-pepper",
		OTPTTL:         10 * time.Minute,
		OTPMaxAttempts: 5,
		AccessTTL:      15 * time.Minute,
		RefreshTTL:     time.Hour,
	}, log)
	if err != nil {
		t.Fatal(err)
	}
	cfg := auth.HTTPConfig{
		Origins:    origins,
		AccessTTL:  15 * time.Minute,
		RefreshTTL: time.Hour,
		AppBaseURL: "http://localhost:5173",
	}
	handler := httpapi.New(httpapi.Deps{
		Log:     log,
		DB:      pool,
		Origins: origins,
		Auth:    auth.NewHandler(authSvc, cfg, log),
	})

	var ipCounter atomic.Int32
	nextIP := func() string {
		return fmt.Sprintf("198.51.100.%d", 100+ipCounter.Add(1))
	}

	// doAuth adalah rekan doJSON yang mengendalikan RemoteAddr per
	// request: bucket rate-limit auth (register/login/OTP) dikunci per
	// IP sehingga reuse satu IP default httptest akan mengotori
	// subtest satu sama lain.
	doAuth := func(method, path, body, cookie, csrf, origin, ip string) *httptest.ResponseRecorder {
		var reader io.Reader
		contentType := ""
		if body != "" {
			reader = strings.NewReader(body)
			contentType = "application/json"
		}
		req := httptest.NewRequest(method, path, reader)
		req.RemoteAddr = ip + ":1234"
		req.Header.Set("User-Agent", "auth-http-integration")
		if contentType != "" {
			req.Header.Set("Content-Type", contentType)
		}
		if cookie != "" {
			req.Header.Set("Cookie", cookie)
		}
		if csrf != "" {
			req.Header.Set("X-CSRF-Token", csrf)
		}
		if origin != "" {
			req.Header.Set("Origin", origin)
		}
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		return rec
	}

	cookieHeader := func(rec *httptest.ResponseRecorder) string {
		var parts []string
		for _, c := range rec.Result().Cookies() {
			parts = append(parts, c.Name+"="+c.Value)
		}
		return strings.Join(parts, "; ")
	}
	findCookie := func(rec *httptest.ResponseRecorder, name string) *http.Cookie {
		for _, c := range rec.Result().Cookies() {
			if c.Name == name {
				return c
			}
		}
		return nil
	}
	type sessionData struct {
		User struct {
			ID       string `json:"id"`
			TenantID string `json:"tenant_id"`
			Email    string `json:"email"`
			Name     string `json:"name"`
			Status   string `json:"status"`
		} `json:"user"`
		Tenant struct {
			ID string `json:"id"`
		} `json:"tenant"`
		CSRFToken string `json:"csrf_token"`
	}
	decodeSession := func(rec *httptest.ResponseRecorder) sessionData {
		var env struct {
			Data sessionData `json:"data"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &env); err != nil {
			t.Fatalf("decode session: %v body=%s", err, rec.Body.String())
		}
		return env.Data
	}
	mustStatus := func(rec *httptest.ResponseRecorder, want int, what string) {
		if rec.Code != want {
			t.Fatalf("%s: status=%d body=%s, want %d", what, rec.Code, rec.Body.String(), want)
		}
	}

	email := fmt.Sprintf("auth.http.%d@example.com", time.Now().UnixNano())
	password := "Sinyal2026ku"

	// --- Origin & validasi pada endpoint publik ---
	if rec := doAuth(http.MethodPost, "/api/v1/auth/register",
		fmt.Sprintf(`{"name":"Http Uji","email":%q,"password":%q}`, email, password),
		"", "", "", nextIP()); rec.Code != http.StatusForbidden {
		t.Fatalf("register tanpa origin status=%d body=%s, want 403", rec.Code, rec.Body.String())
	}
	if rec := doAuth(http.MethodPost, "/api/v1/auth/register",
		fmt.Sprintf(`{"name":"Http Uji","email":%q,"password":%q}`, email, password),
		"", "", "http://evil.example", nextIP()); rec.Code != http.StatusForbidden {
		t.Fatalf("register origin asing status=%d body=%s, want 403", rec.Code, rec.Body.String())
	}
	if rec := doAuth(http.MethodPost, "/api/v1/auth/register",
		`{"name":"X","email":"x@example.com","password":"Sinyal2026ku","extra":1}`,
		"", "", origins[0], nextIP()); rec.Code != http.StatusBadRequest {
		t.Fatalf("register field asing status=%d body=%s, want 400", rec.Code, rec.Body.String())
	}
	if rec := doAuth(http.MethodPost, "/api/v1/auth/register",
		`{"name":"X","email":"x@example.com","password":"abc"}`,
		"", "", origins[0], nextIP()); rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("register password lemah status=%d body=%s, want 422", rec.Code, rec.Body.String())
	}

	// --- Registrasi + login sebelum verifikasi ---
	regRec := doAuth(http.MethodPost, "/api/v1/auth/register",
		fmt.Sprintf(`{"name":"Http Uji","email":%q,"password":%q}`, email, password),
		"", "", origins[0], nextIP())
	mustStatus(regRec, http.StatusCreated, "register")
	var regEnv struct {
		Data struct {
			User auth.User `json:"user"`
		} `json:"data"`
	}
	if err := json.Unmarshal(regRec.Body.Bytes(), &regEnv); err != nil {
		t.Fatal(err)
	}
	tenantID := regEnv.Data.User.TenantID
	defer cleanupTenant(pool, tenantID)

	if rec := doAuth(http.MethodPost, "/api/v1/auth/login",
		fmt.Sprintf(`{"email":%q,"password":%q}`, email, password),
		"", "", origins[0], nextIP()); rec.Code != http.StatusForbidden || !strings.Contains(rec.Body.String(), "EMAIL_NOT_VERIFIED") {
		t.Fatalf("login sebelum verifikasi status=%d body=%s, want 403 EMAIL_NOT_VERIFIED", rec.Code, rec.Body.String())
	}

	// Registrasi ulang akun unverified yang sama mengissue OTP baru (201).
	recode := mail.code(email)
	regAgain := doAuth(http.MethodPost, "/api/v1/auth/register",
		fmt.Sprintf(`{"name":"Http Uji","email":%q,"password":%q}`, email, password),
		"", "", origins[0], nextIP())
	mustStatus(regAgain, http.StatusCreated, "re-register unverified")
	if newCode := mail.code(email); newCode != "" {
		recode = newCode
	}

	// OTP salah ditolak; yang benar menerbitkan cookie sesi.
	if rec := doAuth(http.MethodPost, "/api/v1/auth/verify-email",
		fmt.Sprintf(`{"email":%q,"code":"000000"}`, email),
		"", "", origins[0], nextIP()); rec.Code != http.StatusUnprocessableEntity || !strings.Contains(rec.Body.String(), "INVALID_OTP") {
		t.Fatalf("verify OTP salah status=%d body=%s, want 422 INVALID_OTP", rec.Code, rec.Body.String())
	}
	verifyRec := doAuth(http.MethodPost, "/api/v1/auth/verify-email",
		fmt.Sprintf(`{"email":%q,"code":%q}`, email, recode),
		"", "", origins[0], nextIP())
	mustStatus(verifyRec, http.StatusOK, "verify-email")
	sess1 := decodeSession(verifyRec)
	cookie1 := cookieHeader(verifyRec)
	csrf1 := sess1.CSRFToken
	if at := findCookie(verifyRec, auth.AccessCookie); at == nil || !at.HttpOnly || at.SameSite != http.SameSiteLaxMode || at.Path != "/" {
		t.Fatalf("cookie access=%+v", at)
	}
	if rt := findCookie(verifyRec, auth.RefreshCookie); rt == nil || !rt.HttpOnly || rt.Path != "/api/v1/auth" {
		t.Fatalf("cookie refresh=%+v", rt)
	}
	if csrfCookie := findCookie(verifyRec, auth.CSRFCookie); csrfCookie == nil || csrfCookie.HttpOnly || csrfCookie.Value != csrf1 {
		t.Fatalf("cookie csrf=%+v csrf_token=%q", csrfCookie, csrf1)
	}
	if got := verifyRec.Header().Get("Cache-Control"); !strings.Contains(got, "no-store") {
		t.Fatalf("cache-control=%q, want no-store dari guard.Wrap", got)
	}

	// Email yang sudah terverifikasi tidak bisa diregistrasi ulang.
	if rec := doAuth(http.MethodPost, "/api/v1/auth/register",
		fmt.Sprintf(`{"name":"Http Uji","email":%q,"password":%q}`, email, password),
		"", "", origins[0], nextIP()); rec.Code != http.StatusUnprocessableEntity || !strings.Contains(rec.Body.String(), "EMAIL_ALREADY_USED") {
		t.Fatalf("register email terverifikasi status=%d body=%s, want 422 EMAIL_ALREADY_USED", rec.Code, rec.Body.String())
	}

	// --- /me + sesi: dua login = dua sesi ---
	if rec := doAuth(http.MethodGet, "/api/v1/auth/me", "", "", "", "", nextIP()); rec.Code != http.StatusUnauthorized {
		t.Fatalf("me tanpa sesi status=%d, want 401", rec.Code)
	}
	meRec := doAuth(http.MethodGet, "/api/v1/auth/me", "", cookie1, "", "", nextIP())
	mustStatus(meRec, http.StatusOK, "me")
	if !strings.Contains(meRec.Body.String(), email) {
		t.Fatalf("me body=%s", meRec.Body.String())
	}

	login2Rec := doAuth(http.MethodPost, "/api/v1/auth/login",
		fmt.Sprintf(`{"email":%q,"password":%q}`, email, password),
		"", "", origins[0], nextIP())
	mustStatus(login2Rec, http.StatusOK, "login kedua")
	sess2 := decodeSession(login2Rec)
	cookie2 := cookieHeader(login2Rec)

	sessionsRec := doAuth(http.MethodGet, "/api/v1/auth/sessions", "", cookie2, "", "", nextIP())
	mustStatus(sessionsRec, http.StatusOK, "sessions")
	var sessionsEnv struct {
		Data []auth.SessionInfo `json:"data"`
	}
	if err := json.Unmarshal(sessionsRec.Body.Bytes(), &sessionsEnv); err != nil {
		t.Fatal(err)
	}
	if len(sessionsEnv.Data) != 2 {
		t.Fatalf("sessions=%+v, want 2", sessionsEnv.Data)
	}
	var otherSessionID string
	currentCount := 0
	for _, s := range sessionsEnv.Data {
		if s.Current {
			currentCount++
		} else {
			otherSessionID = s.ID
		}
	}
	if currentCount != 1 || otherSessionID == "" {
		t.Fatalf("sessions=%+v currentCount=%d", sessionsEnv.Data, currentCount)
	}
	// Cabut sesi lain (milik verify) lewat HTTP: sesi itu langsung mati.
	revokeRec := doAuth(http.MethodDelete, "/api/v1/auth/sessions/"+otherSessionID, "", cookie2, sess2.CSRFToken, origins[0], nextIP())
	mustStatus(revokeRec, http.StatusNoContent, "revoke sesi lain")
	if rec := doAuth(http.MethodGet, "/api/v1/auth/me", "", cookie1, "", "", nextIP()); rec.Code != http.StatusUnauthorized {
		t.Fatalf("me dengan sesi yang dicabut status=%d, want 401", rec.Code)
	}

	// --- Refresh berlaku rotasi; reuse refresh lama membunuh keluarga ---
	rtCookie := ""
	for _, c := range login2Rec.Result().Cookies() {
		if c.Name == auth.RefreshCookie {
			rtCookie = c.Name + "=" + c.Value
		}
	}
	refreshRec := doAuth(http.MethodPost, "/api/v1/auth/refresh", "", rtCookie, "", origins[0], nextIP())
	mustStatus(refreshRec, http.StatusOK, "refresh")
	sess3 := decodeSession(refreshRec)
	cookie3 := cookieHeader(refreshRec)
	if sess3.CSRFToken == sess2.CSRFToken {
		t.Fatal("csrf token tidak berotasi setelah refresh")
	}
	reuseRec := doAuth(http.MethodPost, "/api/v1/auth/refresh", "", rtCookie, "", origins[0], nextIP())
	if reuseRec.Code != http.StatusUnauthorized {
		t.Fatalf("reuse refresh lama status=%d body=%s, want 401", reuseRec.Code, reuseRec.Body.String())
	}
	if cleared := findCookie(reuseRec, auth.RefreshCookie); cleared == nil || cleared.Value != "" {
		t.Fatalf("cookie refresh setelah reuse harus dikosongkan: %+v", cleared)
	}
	if rec := doAuth(http.MethodGet, "/api/v1/auth/me", "", cookie3, "", "", nextIP()); rec.Code != http.StatusUnauthorized {
		t.Fatalf("sesi hasil refresh harus mati setelah reuse terdeteksi, status=%d", rec.Code)
	}

	// --- Profil: PATCH nama, password change membunuh sesi lain ---
	login4Rec := doAuth(http.MethodPost, "/api/v1/auth/login",
		fmt.Sprintf(`{"email":%q,"password":%q}`, email, password),
		"", "", origins[0], nextIP())
	mustStatus(login4Rec, http.StatusOK, "login pasca-refresh-reuse")
	sess4 := decodeSession(login4Rec)
	cookie4 := cookieHeader(login4Rec)
	csrf4 := sess4.CSRFToken

	if rec := doAuth(http.MethodPatch, "/api/v1/auth/me", `{"name":"Nama Baru"}`,
		cookie4, "", origins[0], nextIP()); rec.Code != http.StatusForbidden {
		t.Fatalf("patch profil tanpa csrf status=%d, want 403", rec.Code)
	}
	patchRec := doAuth(http.MethodPatch, "/api/v1/auth/me", `{"name":"Nama Baru"}`,
		cookie4, csrf4, origins[0], nextIP())
	mustStatus(patchRec, http.StatusOK, "patch nama")
	if !strings.Contains(patchRec.Body.String(), "Nama Baru") {
		t.Fatalf("patch nama body=%s", patchRec.Body.String())
	}
	if rec := doAuth(http.MethodPatch, "/api/v1/auth/me",
		`{"current_password":"salah","new_password":"PasswordBaru2026"}`,
		cookie4, csrf4, origins[0], nextIP()); rec.Code != http.StatusUnprocessableEntity || !strings.Contains(rec.Body.String(), "current_password") {
		t.Fatalf("patch password salah-current status=%d body=%s, want 422 current_password", rec.Code, rec.Body.String())
	}

	// Sesi kedua untuk dibunuh oleh password change.
	login5Rec := doAuth(http.MethodPost, "/api/v1/auth/login",
		fmt.Sprintf(`{"email":%q,"password":%q}`, email, password),
		"", "", origins[0], nextIP())
	mustStatus(login5Rec, http.StatusOK, "login sesi kelima")
	cookie5 := cookieHeader(login5Rec)

	newPassword := "PasswordBaru2026"
	pwRec := doAuth(http.MethodPatch, "/api/v1/auth/me",
		fmt.Sprintf(`{"current_password":%q,"new_password":%q}`, password, newPassword),
		cookie4, csrf4, origins[0], nextIP())
	mustStatus(pwRec, http.StatusOK, "patch password")
	if rec := doAuth(http.MethodGet, "/api/v1/auth/me", "", cookie5, "", "", nextIP()); rec.Code != http.StatusUnauthorized {
		t.Fatalf("sesi lain harus dicabut password-change, status=%d", rec.Code)
	}
	if rec := doAuth(http.MethodPost, "/api/v1/auth/login",
		fmt.Sprintf(`{"email":%q,"password":%q}`, email, password),
		"", "", origins[0], nextIP()); rec.Code != http.StatusUnauthorized {
		t.Fatalf("login password lama status=%d, want 401", rec.Code)
	}
	login6Rec := doAuth(http.MethodPost, "/api/v1/auth/login",
		fmt.Sprintf(`{"email":%q,"password":%q}`, email, newPassword),
		"", "", origins[0], nextIP())
	mustStatus(login6Rec, http.StatusOK, "login password baru")
	sess6 := decodeSession(login6Rec)
	cookie6 := cookieHeader(login6Rec)

	// --- Logout-all mempertahankan sesi pemohon, membunuh yang lain ---
	login7Rec := doAuth(http.MethodPost, "/api/v1/auth/login",
		fmt.Sprintf(`{"email":%q,"password":%q}`, email, newPassword),
		"", "", origins[0], nextIP())
	mustStatus(login7Rec, http.StatusOK, "login ketujuh")
	cookie7 := cookieHeader(login7Rec)

	logoutAllRec := doAuth(http.MethodPost, "/api/v1/auth/logout-all", "", cookie6, sess6.CSRFToken, origins[0], nextIP())
	mustStatus(logoutAllRec, http.StatusNoContent, "logout-all")
	if rec := doAuth(http.MethodGet, "/api/v1/auth/me", "", cookie7, "", "", nextIP()); rec.Code != http.StatusUnauthorized {
		t.Fatalf("sesi lain harus mati setelah logout-all, status=%d", rec.Code)
	}
	if rec := doAuth(http.MethodGet, "/api/v1/auth/me", "", cookie6, "", "", nextIP()); rec.Code != http.StatusOK {
		t.Fatalf("sesi pemohon logout-all harus tetap hidup, status=%d", rec.Code)
	}

	// --- Lupa/reset password: unknown email tidak membocorkan apa pun ---
	forgotUnknown := doAuth(http.MethodPost, "/api/v1/auth/forgot-password",
		`{"email":"tidak-terdaftar@example.com"}`, "", "", origins[0], nextIP())
	mustStatus(forgotUnknown, http.StatusAccepted, "forgot unknown")
	forgotKnown := doAuth(http.MethodPost, "/api/v1/auth/forgot-password",
		fmt.Sprintf(`{"email":%q}`, email), "", "", origins[0], nextIP())
	mustStatus(forgotKnown, http.StatusAccepted, "forgot known")
	if forgotUnknown.Body.String() != forgotKnown.Body.String() {
		t.Fatalf("respons forgot membocorkan keberadaan email: unknown=%s known=%s", forgotUnknown.Body.String(), forgotKnown.Body.String())
	}
	resetCode, resetKind := mail.code(email), mail.kind(email)
	if resetKind != mailer.KindResetPassword || len(resetCode) != 6 {
		t.Fatalf("reset code=%q kind=%s", resetCode, resetKind)
	}
	if rec := doAuth(http.MethodPost, "/api/v1/auth/reset-password",
		fmt.Sprintf(`{"email":%q,"code":"000000","new_password":"PasswordReset2026"}`, email),
		"", "", origins[0], nextIP()); rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("reset OTP salah status=%d body=%s, want 422", rec.Code, rec.Body.String())
	}
	resetRec := doAuth(http.MethodPost, "/api/v1/auth/reset-password",
		fmt.Sprintf(`{"email":%q,"code":%q,"new_password":"PasswordReset2026"}`, email, resetCode),
		"", "", origins[0], nextIP())
	mustStatus(resetRec, http.StatusOK, "reset password")
	login8Rec := doAuth(http.MethodPost, "/api/v1/auth/login",
		`{"email":"` + email + `","password":"PasswordReset2026"}`,
		"", "", origins[0], nextIP())
	mustStatus(login8Rec, http.StatusOK, "login setelah reset")
	sess8 := decodeSession(login8Rec)
	cookie8 := cookieHeader(login8Rec)

	// Logout membersihkan cookie dan mematikan sesi.
	logoutRec := doAuth(http.MethodPost, "/api/v1/auth/logout", "", cookie8, sess8.CSRFToken, origins[0], nextIP())
	mustStatus(logoutRec, http.StatusNoContent, "logout")
	if cleared := findCookie(logoutRec, auth.AccessCookie); cleared == nil || cleared.Value != "" {
		t.Fatalf("cookie access setelah logout=%+v, want terhapus", cleared)
	}
	if rec := doAuth(http.MethodGet, "/api/v1/auth/me", "", cookie8, "", "", nextIP()); rec.Code != http.StatusUnauthorized {
		t.Fatalf("me setelah logout status=%d, want 401", rec.Code)
	}

	// --- Google tidak terkonfigurasi: redirect aman, state mismatch ditolak ---
	googleRec := doAuth(http.MethodGet, "/api/v1/auth/google", "", "", "", "", nextIP())
	if googleRec.Code != http.StatusFound || !strings.HasSuffix(googleRec.Header().Get("Location"), "/login?error=sso_not_configured") {
		t.Fatalf("google start status=%d loc=%q", googleRec.Code, googleRec.Header().Get("Location"))
	}
	callbackRec := doAuth(http.MethodGet, "/api/v1/auth/google/callback?state=jahat&code=apapun", "", "", "", "", nextIP())
	if callbackRec.Code != http.StatusFound || !strings.HasSuffix(callbackRec.Header().Get("Location"), "/login?error=sso_failed") {
		t.Fatalf("google callback state mismatch status=%d loc=%q", callbackRec.Code, callbackRec.Header().Get("Location"))
	}

	// --- Lockout login: 5x gagal dari satu IP, percobaan ke-6 ditolak ---
	t.Run("lockout", func(t *testing.T) {
		lockEmail := fmt.Sprintf("auth.lock.%d@example.com", time.Now().UnixNano())
		lockIP := nextIP()
		reg := doAuth(http.MethodPost, "/api/v1/auth/register",
			fmt.Sprintf(`{"name":"Kunci Uji","email":%q,"password":%q}`, lockEmail, password),
			"", "", origins[0], lockIP)
		mustStatus(reg, http.StatusCreated, "register lockout")
		var lockEnv struct {
			Data struct {
				User auth.User `json:"user"`
			} `json:"data"`
		}
		if err := json.Unmarshal(reg.Body.Bytes(), &lockEnv); err != nil {
			t.Fatal(err)
		}
		defer cleanupTenant(pool, lockEnv.Data.User.TenantID)
		verify := doAuth(http.MethodPost, "/api/v1/auth/verify-email",
			fmt.Sprintf(`{"email":%q,"code":%q}`, lockEmail, mail.code(lockEmail)),
			"", "", origins[0], lockIP)
		mustStatus(verify, http.StatusOK, "verify lockout")

		for i := 0; i < 5; i++ {
			rec := doAuth(http.MethodPost, "/api/v1/auth/login",
				fmt.Sprintf(`{"email":%q,"password":"salah-password"}`, lockEmail),
				"", "", origins[0], lockIP)
			if rec.Code != http.StatusUnauthorized {
				t.Fatalf("login gagal %d status=%d body=%s, want 401", i+1, rec.Code, rec.Body.String())
			}
		}
		over := doAuth(http.MethodPost, "/api/v1/auth/login",
			fmt.Sprintf(`{"email":%q,"password":%q}`, lockEmail, password),
			"", "", origins[0], lockIP)
		if over.Code != http.StatusTooManyRequests || !strings.Contains(over.Body.String(), "RATE_LIMITED") {
			t.Fatalf("login ke-6 (password benar) status=%d body=%s, want 429 RATE_LIMITED", over.Code, over.Body.String())
		}
		if over.Header().Get("X-RateLimit-Limit") != "5" || over.Header().Get("X-RateLimit-Remaining") != "0" || over.Header().Get("Retry-After") == "" {
			t.Fatalf("header rate-limit lockout=%v", over.Header())
		}
	})

	// --- OTP attempts habis: kode benar pun ditolak, resend memulihkan ---
	t.Run("otp_attempts", func(t *testing.T) {
		otpEmail := fmt.Sprintf("auth.otp.%d@example.com", time.Now().UnixNano())
		reg := doAuth(http.MethodPost, "/api/v1/auth/register",
			fmt.Sprintf(`{"name":"Otp Uji","email":%q,"password":%q}`, otpEmail, password),
			"", "", origins[0], nextIP())
		mustStatus(reg, http.StatusCreated, "register otp")
		var otpEnv struct {
			Data struct {
				User auth.User `json:"user"`
			} `json:"data"`
		}
		if err := json.Unmarshal(reg.Body.Bytes(), &otpEnv); err != nil {
			t.Fatal(err)
		}
		defer cleanupTenant(pool, otpEnv.Data.User.TenantID)
		correctCode := mail.code(otpEmail)

		for i := 0; i < 4; i++ {
			rec := doAuth(http.MethodPost, "/api/v1/auth/verify-email",
				fmt.Sprintf(`{"email":%q,"code":"000000"}`, otpEmail),
				"", "", origins[0], nextIP())
			if rec.Code != http.StatusUnprocessableEntity {
				t.Fatalf("verify salah %d status=%d body=%s, want 422", i+1, rec.Code, rec.Body.String())
			}
		}
		fifth := doAuth(http.MethodPost, "/api/v1/auth/verify-email",
			fmt.Sprintf(`{"email":%q,"code":"000000"}`, otpEmail),
			"", "", origins[0], nextIP())
		if fifth.Code != http.StatusTooManyRequests || !strings.Contains(fifth.Body.String(), "OTP_TOO_MANY_ATTEMPTS") {
			t.Fatalf("verify salah ke-5 status=%d body=%s, want 429 OTP_TOO_MANY_ATTEMPTS", fifth.Code, fifth.Body.String())
		}
		if rec := doAuth(http.MethodPost, "/api/v1/auth/verify-email",
			fmt.Sprintf(`{"email":%q,"code":%q}`, otpEmail, correctCode),
			"", "", origins[0], nextIP()); rec.Code != http.StatusTooManyRequests {
			t.Fatalf("verify kode benar setelah attempts habis status=%d body=%s, want 429", rec.Code, rec.Body.String())
		}

		// Resend normalnya tertahan 1 menit sejak token terakhir; majukan
		// created_at token agar jalur resend teruji tanpa menunggu.
		if _, err := pool.Exec(ctx, `UPDATE auth_tokens SET created_at = now() - interval '2 minutes' WHERE user_id = $1::uuid`, otpEnv.Data.User.ID); err != nil {
			t.Fatal(err)
		}
		resend := doAuth(http.MethodPost, "/api/v1/auth/resend-verification",
			fmt.Sprintf(`{"email":%q}`, otpEmail), "", "", origins[0], nextIP())
		mustStatus(resend, http.StatusAccepted, "resend setelah attempts habis")
		newCode := mail.code(otpEmail)
		if newCode == "" || newCode == correctCode {
			t.Fatalf("resend code=%q", newCode)
		}
		verify := doAuth(http.MethodPost, "/api/v1/auth/verify-email",
			fmt.Sprintf(`{"email":%q,"code":%q}`, otpEmail, newCode),
			"", "", origins[0], nextIP())
		mustStatus(verify, http.StatusOK, "verify setelah resend")
	})

	// --- OTP kedaluwarsa (TTL sangat pendek pada instance kedua) ---
	t.Run("otp_expiry", func(t *testing.T) {
		shortSvc, err := auth.New(pool, mail, auth.Options{
			Pepper:         "test-pepper",
			OTPTTL:         120 * time.Millisecond,
			OTPMaxAttempts: 5,
			AccessTTL:      15 * time.Minute,
			RefreshTTL:     time.Hour,
		}, log)
		if err != nil {
			t.Fatal(err)
		}
		shortHandler := httpapi.New(httpapi.Deps{
			Log:     log,
			DB:      pool,
			Origins: origins,
			Auth:    auth.NewHandler(shortSvc, cfg, log),
		})
		expEmail := fmt.Sprintf("auth.exp.%d@example.com", time.Now().UnixNano())
		u, err := shortSvc.Register(ctx, auth.RegisterInput{Name: "Kedaluarsa Uji", Email: expEmail, Password: password},
			auth.Meta{IP: nextIP(), UserAgent: "auth-http-integration"})
		if err != nil {
			t.Fatal(err)
		}
		defer cleanupTenant(pool, u.TenantID)
		code := mail.code(expEmail)
		time.Sleep(350 * time.Millisecond)

		req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/verify-email",
			strings.NewReader(fmt.Sprintf(`{"email":%q,"code":%q}`, expEmail, code)))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Origin", origins[0])
		req.RemoteAddr = nextIP() + ":1234"
		rec := httptest.NewRecorder()
		shortHandler.ServeHTTP(rec, req)
		if rec.Code != http.StatusUnprocessableEntity || !strings.Contains(rec.Body.String(), "INVALID_OTP") {
			t.Fatalf("verify OTP kedaluwarsa status=%d body=%s, want 422 INVALID_OTP", rec.Code, rec.Body.String())
		}
	})
}
