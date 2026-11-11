package device

import "testing"

func TestOriginHosts(t *testing.T) {
	t.Parallel()
	got := originHosts([]string{
		"http://localhost:5173",
		"http://localhost:5173",
		"https://app.example.com",
		"not-a-url",
	})
	if len(got) != 2 || got[0] != "localhost:5173" || got[1] != "app.example.com" {
		t.Fatalf("got=%v", got)
	}
}
