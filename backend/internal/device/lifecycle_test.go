package device

import (
	"errors"
	"testing"
)

func TestNormalizeListFilter(t *testing.T) {
	t.Parallel()
	f := normalizeListFilter(ListFilter{Query: "  ab  ", Status: "CONNECTED", Page: 0, PerPage: 0})
	if f.Query != "ab" || f.Status != "connected" || f.Page != 1 || f.PerPage != 10 {
		t.Fatalf("unexpected filter %+v", f)
	}
	f = normalizeListFilter(ListFilter{Status: "nope", PerPage: 100})
	if f.Status != "" || f.PerPage != 50 {
		t.Fatalf("unexpected filter %+v", f)
	}
}

func TestConnectActionRejectsSuspended(t *testing.T) {
	t.Parallel()
	_, err := connectAction("suspended")
	if !errors.Is(err, ErrInvalidState) {
		t.Fatalf("err=%v", err)
	}
}

func TestConnectActionAllowsLoggedOut(t *testing.T) {
	t.Parallel()
	_, err := connectAction("logged_out")
	if err != nil {
		t.Fatalf("err=%v", err)
	}
}
