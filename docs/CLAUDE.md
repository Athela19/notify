# CLAUDE.md — Aturan Coding

Wajib dibaca sebelum menulis atau mengubah kode.

## Dokumen Acuan

| Dokumen | Isi |
|---|---|
| [PRD](./PRD.md) | Tujuan produk, target user, daftar fitur, flow |
| [TRD](./TRD.md) | Arsitektur, kontrak API, logic teknis, NFR, testing |
| [ERD](./ERD.md) | Tabel, kolom, relasi, indeks |
| [AGENT](./AGENT.md) | Perintah build/test dan alur kerja agent |
| [feat](./feat/) | Catatan implementasi per fitur |

## Aturan

1. **Optimalkan kodenya.** Tulis kode yang efisien, tanpa duplikasi, tanpa abstraksi yang belum dibutuhkan. Ukur sebelum menebak performa.
2. **Penamaan singkat namun jelas.** Berlaku untuk file, function, variable, tipe, dan endpoint. Hindari singkatan yang tidak dipahami umum dan hindari nama panjang yang bertele-tele.
3. **Jangan menambahkan komentar di kode.** Kode harus menjelaskan dirinya sendiri lewat penamaan dan struktur. Satu-satunya pengecualian adalah direktif yang dibaca tooling (mis. `//go:embed`, `/// <reference`, shebang).
4. **Jangan mengubah database tanpa izin.** Perubahan skema, tabel, kolom, indeks, atau migrasi wajib dikonfirmasi lebih dulu. Ikuti [ERD](./ERD.md).
5. **Setiap selesai coding, catat ke `/feat`.** Tulis perubahan, keputusan, endpoint, dan cara verifikasi pada file fitur terkait di `docs/feat/`.
6. **Perhatikan keamanan dan kecepatan.** Validasi input, parameterized query, otorisasi tenant di setiap query, tidak ada secret di log/kode, dan hindari query N+1 di jalur panas.
7. **Jangan berasumsi.** Jika requirement, kontrak API, atau skema ambigu, tanyakan dulu sebelum implementasi.
8. **Semua respons untuk pengguna berbahasa Indonesia, ramah, dan aman.** Pesan sukses maupun gagal yang ditampilkan ke pengguna wajib memakai Bahasa Indonesia yang singkat, jelas, dan actionable. Jangan bocorkan error internal, stack trace, hostname, kredensial, atau detail SMTP/DB ke client. Kegagalan server/operasional dibalas dengan pesan generik seperti `Ada gangguan server, silakan hubungi admin.`; penyebab lengkapnya wajib dicatat di log terstruktur (request ID, path, operasi, error). Error 4xx tetap spesifik dan actionable. Log tidak boleh memuat password, token, OTP, secret, atau isi pesan.
9. **Gunakan komponen shared `frontend/src/components/ui`.** Jangan membuat button, input, select, textarea, search, filter, title, menu, dialog, empty state, data list, table, atau pagination manual di page/komponen fitur. Search/filter halaman diletakkan di `PageHeader` atau `ListToolbar variant="header"` di atas data list, bukan di dalam card/body data list. Detail ada di [DESIGN §6.0](./DESIGN.md).
10. **Logika selalu di backend; frontend hanya tampilan.** Semua logika bisnis wajib tinggal di backend: validasi final, otorisasi, aturan state machine, aksi yang boleh dilakukan (`allowed_actions`), perhitungan (harga/biaya/usage), normalisasi nomor, dan daftar enum (status, event) yang menjadi sumber kebenaran — backend yang menyediakan lewat API respons dan `GET /api/v1/meta`. Frontend hanya boleh berisi presentasi: render data, label/tone Bahasa Indonesia, format tanggal/angka/waktu relatif, input form, dan state tampilan (modal, wizard, pagination). Frontend dilarang menebak aksi dari `status`, menghitung biaya, menormalisasi nomor dengan asumsi sendiri (mis. hardcode kode negara), atau menduplikasi aturan bisnis sebagai satu-satunya penegakan. Validasi di FE hanya boleh sebagai hint UX dan harus selalu ditegakkan ulang backend. Bila kebutuhan tampilan membutuhkan keputusan baru, tambahkan field/endpoint di backend, bukan logika baru di FE.

## Batasan Teknis

- Backend: Go 1.26, modular monolith, PostgreSQL. Hanya modul `whatsapp` yang boleh mengimpor `whatsmeow`. Modul yang sudah ada di `backend/internal/`: `admin`, `apikey`, `audit`, `auditapi`, `auth`, `broadcast`, `dashboard`, `device`, `limits`, `media`, `messaging`, `queue`, `retention`, `tenant`, `webhook`, `whatsapp`, dan `platform/{app,auditmeta,config,db,httpapi,httpdocs,logger,metrics,realtime}`. Binary di `backend/cmd/` juga nyata semua: `api`, `worker` (queue + retention), `engine` (WhatsApp), `dispatcher` (webhook delivery), `migrate`.
- Dependensi Go di-vendor: `backend/vendor/` ter-commit; `backend/Dockerfile` memakai `COPY vendor` + `go build -mod=vendor`. Setiap perubahan `backend/go.mod` wajib diikuti menjalankan `scripts/vendor-go.sh`.
- Frontend: React + Vite + TypeScript, TanStack Query, Tailwind. Tidak mengakses database atau Engine secara langsung.
- Antrean: PostgreSQL (`jobs`), tanpa Redis di MVP.
- Semua timestamp UTC (`timestamptz`); ID publik UUID.
- Tabel bisnis utama memiliki `tenant_id`; tabel turunan autentikasi (`auth_sessions`, `auth_tokens`) memakai `user_id`. `tenant_id` diambil dari konteks autentikasi, bukan dari input klien.
- Response API mengikuti format di [TRD §2](./TRD.md); error memakai kode yang terdaftar, bukan pesan bebas.
- Perintah build, migrasi, dan environment aktual ada di [AGENT](./AGENT.md) dan [README](../README.md).

## Definisi Selesai

Fitur dianggap selesai bila requirement terpenuhi, ada validasi input, otorisasi teruji (termasuk lintas-tenant), error code terdokumentasi, semua pesan respons berbahasa Indonesia dan tidak membocorkan detail internal, log aman, test tersedia, dokumentasi API diperbarui bila berubah, dan catatan ditulis di `docs/feat/`.
