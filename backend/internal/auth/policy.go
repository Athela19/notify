package auth

import (
	"strings"
	"unicode"
)

var commonPasswords = map[string]struct{}{
	"1234567890": {}, "password": {}, "password1": {}, "password123": {}, "qwerty123": {},
	"123456789": {}, "12345678": {}, "11111111": {}, "abcd1234": {}, "iloveyou": {},
	"admin1234": {}, "letmein123": {}, "welcome123": {}, "monkey123": {}, "dragon123": {},
	"sunshine1": {}, "princess1": {}, "football1": {}, "baseball1": {}, "superman1": {},
	"qwertyuiop": {}, "1q2w3e4r5t": {}, "zaq12wsx": {}, "asdfghjkl": {}, "passw0rd": {},
	"p@ssw0rd": {}, "qwerty1234": {}, "admin12345": {}, "changeme": {}, "secret123": {},
}

func validatePassword(password, email, name string) error {
	if len(password) < 10 {
		return invalid("password", "Password minimal 10 karakter.")
	}
	if len(password) > 128 {
		return invalid("password", "Password maksimal 128 karakter.")
	}
	if _, ok := commonPasswords[strings.ToLower(password)]; ok {
		return invalid("password", "Password terlalu umum.")
	}

	var hasLetter, hasDigit bool
	for _, r := range password {
		switch {
		case unicode.IsLetter(r):
			hasLetter = true
		case unicode.IsDigit(r):
			hasDigit = true
		}
	}
	if !hasLetter || !hasDigit {
		return invalid("password", "Password harus memuat huruf dan angka.")
	}

	lower := strings.ToLower(password)
	if email != "" {
		local := strings.SplitN(strings.ToLower(email), "@", 2)[0]
		if len(local) >= 4 && strings.Contains(lower, local) {
			return invalid("password", "Password tidak boleh memuat email.")
		}
	}
	if name != "" && len(name) >= 4 && strings.Contains(lower, strings.ToLower(name)) {
		return invalid("password", "Password tidak boleh memuat nama.")
	}
	return nil
}
