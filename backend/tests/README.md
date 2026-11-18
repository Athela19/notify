# Integration Tests

Folder ini berisi test HTTP/integration yang memakai beberapa package sekaligus.

- Unit test tetap berada di samping kode (`internal/<paket>/*_test.go`) karena banyak yang mengakses fungsi internal yang tidak diekspor.
- Test di folder ini hanya memakai API publik package (`auth`, `messaging`, `httpapi`, dst.).
- Setiap test membuat tenant dan datanya sendiri, lalu membersihkannya di akhir.
- DSN diambil dari `TEST_DATABASE_URL`, lalu `DATABASE_URL`. Jika keduanya kosong, helper membaca `.env` di root repo otomatis. Jadi integration test memakai database yang sama dengan aplikasi di `.env`.

Menjalankan:

Go tidak membaca `.env` otomatis, tetapi helper test di folder ini sudah membacanya. Cukup jalankan dari folder `backend`:

```bash
cd backend
go test ./tests/... -count=1 -v
```

Untuk memakai database lain secara eksplisit:

```bash
TEST_DATABASE_URL='postgres://user:pass@host:5432/db_test?sslmode=require' go test ./tests/... -count=1 -v
```

PowerShell:

```powershell
cd backend
$env:TEST_DATABASE_URL = 'postgres://user:pass@host:5432/db_test?sslmode=require'
go test ./tests/... -count=1 -v
```

Tanpa `TEST_DATABASE_URL`/`DATABASE_URL` dan tanpa `.env`, semua test di folder ini di-skip.

Test yang tersedia:

- `TestAuthFlowIntegration` — register, verifikasi OTP, login, rotasi refresh token, ubah profil/email, reset password, dan logout.
- `TestDeviceHTTPIntegration` — CRUD perangkat, isolasi tenant, CSRF/origin, connect, soft delete, dan audit log.
- `TestDeviceWSIsolation` — penolakan origin asing dan akses WebSocket lintas-tenant.
- `TestMessagingMediaHTTPIntegration` — kirim media lewat `POST /api/v1/messages` (multipart); `media_path` relatif di `messages.content` dan absolut di payload job; akses media sendiri, isolasi tenant lain, path traversal, dan file hilang; filter riwayat, detail + status event; resend hanya untuk pesan `failed`, termasuk media; balasan percakapan dengan lampiran.
