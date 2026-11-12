package broadcast

import "testing"

func TestParseRecipientLines(t *testing.T) {
	got := parseRecipientLines("0812 3456\n+62813-1111;62814")
	if len(got) != 3 {
		t.Fatalf("want 3 got %d %#v", len(got), got)
	}
}

func TestParseCSV(t *testing.T) {
	got := parseCSV("phone,name\n081234567890,Alice\n081298765432,Bob\n")
	if len(got) != 2 {
		t.Fatalf("want 2 got %d %#v", len(got), got)
	}
	if got[0] != "081234567890" {
		t.Fatalf("got %q", got[0])
	}
}

func TestDedupePreserve(t *testing.T) {
	got := dedupePreserve([]string{"a", " b ", "a", "", "c"})
	if len(got) != 3 || got[0] != "a" || got[1] != "b" || got[2] != "c" {
		t.Fatalf("%#v", got)
	}
}
