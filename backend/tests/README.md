# Integration Tests

Folder ini berisi test HTTP/integration yang memakai beberapa package sekaligus.

- Unit test tetap berada di samping kode (`internal/<paket>/*_test.go`) karena banyak yang mengakses fungsi internal yang tidak diekspor.
- Test di folder ini hanya memakai API publik package (`auth`, `messaging`, `httpapi`, dst.).
- Setiap test membuat tenant dan datanya sendiri, lalu membersihkannya di akhir.
- Jangan arahkan `TEST_DATABASE_URL` ke database produksi.

Menjalankan:

Go **tidak** baca `.env` otomatis. Ekspor ke shell atau set inline:

```bash
cd backend
# Opsi 1: Ekspor dari .env (Linux/macOS)
export $(grep -v '^#' ../../.env | xargs) 2>/dev/null
go test ./tests/... -count=1 -v

# Opsi 2: Set inline
TEST_DATABASE_URL='postgres://user:pass@host:5432/db_test?sslmode=require' go test ./tests/... -count=1 -v
```

PowerShell:
```powershell
cd backend
# Opsi 1: Muat dari .env
Get-Content ..\..\.env | Where-Object { $_ -match '^[A-Za-z_][A-Za-z0-9_]*=' } | ForEach-Object { $n,$v = $_ -split '=',2; [Environment]::SetEnvironmentVariable($n,$v.Trim().Trim("'").Trim('"'),'Process') }
go test ./tests/... -count=1 -v

# Opsi 2: Set inline
$env:TEST_DATABASE_URL = 'postgres://user:pass@host:5432/db_test?sslmode=require'
go test ./tests/... -count=1 -v
```

Tanpa `TEST_DATABASE_URL`, semua test di folder ini di-skip.

Test yang tersedia:

- `TestAuthFlowIntegration` — register, verifikasi OTP, login, rotasi refresh token, ubah profil/email, reset password, dan logout.
- `TestDeviceHTTPIntegration` — CRUD perangkat, isolasi tenant, CSRF/origin, connect, soft delete, dan audit log.
- `TestDeviceWSIsolation` — penolakan origin asing dan akses WebSocket lintas-tenant.
- `TestMessagingMediaHTTPIntegration` — kirim media lewat `POST /api/v1/messages` (multipart); `media_path` relatif di `messages.content` dan absolut di payload job; akses media sendiri, isolasi tenant lain, path traversal, dan file hilang; filter riwayat, detail + status event; resend hanya untuk pesan `failed`, termasuk media; balasan percakapan dengan lampiran.
