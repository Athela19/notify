package auth

import "testing"

func TestHashPassword(t *testing.T) {
	hash, err := HashPassword("rahasia12345")
	if err != nil {
		t.Fatal(err)
	}
	if !VerifyPassword(hash, "rahasia12345") {
		t.Fatal("password valid ditolak")
	}
	if VerifyPassword(hash, "rahasia12346") {
		t.Fatal("password salah diterima")
	}
	if VerifyPassword("bukan-hash", "rahasia12345") {
		t.Fatal("hash rusak diterima")
	}
}

func TestValidatePassword(t *testing.T) {
	cases := []struct {
		name     string
		password string
		email    string
		user     string
		wantErr  bool
	}{
		{"valid", "Sinyal2026ku", "budi@example.com", "Budi", false},
		{"terlalu pendek", "a1b2c3", "", "", true},
		{"tanpa angka", "hanyahurufsaja", "", "", true},
		{"tanpa huruf", "1234567890", "", "", true},
		{"umum", "password123", "", "", true},
		{"memuat email", "budi12345678", "budi@example.com", "Budi", true},
		{"memuat nama", "budibudi12345", "", "Budi", true},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			err := validatePassword(c.password, c.email, c.user)
			if (err != nil) != c.wantErr {
				t.Fatalf("err=%v wantErr=%v", err, c.wantErr)
			}
		})
	}
}

func TestOTPHash(t *testing.T) {
	hash := hashOTP("pepper", "123456")
	if hash == "123456" {
		t.Fatal("otp tidak boleh disimpan plaintext")
	}
	if !matchOTP("pepper", "123456", hash) {
		t.Fatal("otp valid ditolak")
	}
	if matchOTP("pepper", "654321", hash) {
		t.Fatal("otp salah diterima")
	}
	if matchOTP("lain", "123456", hash) {
		t.Fatal("pepper salah diterima")
	}
}
