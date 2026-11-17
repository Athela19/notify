package metrics

import (
	"strings"
	"testing"
)

func TestRenderCounterGaugeAndHistogram(t *testing.T) {
	t.Parallel()
	reg := New()
	reg.Counter("requests_total", "Request count.")
	reg.Gauge("queue_depth", "Queue depth.")
	reg.Histogram("latency_ms", "Latency.", []float64{10, 100})
	reg.Inc("requests_total", map[string]string{"route": "/api", "status": "200"})
	reg.Inc("requests_total", map[string]string{"route": "/api", "status": "200"})
	reg.Set("queue_depth", 12, map[string]string{"status": "queued"})
	reg.Observe("latency_ms", 25, map[string]string{"event": "message.sent"})

	text := reg.Render()
	for _, want := range []string{
		"# TYPE requests_total counter",
		`requests_total{route="/api",status="200"} 2`,
		`queue_depth{status="queued"} 12`,
		`latency_ms_bucket{event="message.sent",le="10"} 0`,
		`latency_ms_bucket{event="message.sent",le="100"} 1`,
		`latency_ms_bucket{event="message.sent",le="+Inf"} 1`,
		`latency_ms_sum{event="message.sent"} 25`,
		`latency_ms_count{event="message.sent"} 1`,
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("render missing %q:\n%s", want, text)
		}
	}
}

func TestRenderEscapesLabels(t *testing.T) {
	t.Parallel()
	reg := New()
	reg.Counter("escaped_total", "Help with \\ and\nnewline.")
	reg.Inc("escaped_total", map[string]string{"value": `a"b\c` + "\n"})
	text := reg.Render()
	if !strings.Contains(text, `escaped_total{value="a\"b\\c\n"} 1`) {
		t.Fatalf("unexpected render:\n%s", text)
	}
	if !strings.Contains(text, `# HELP escaped_total Help with \\ and\nnewline.`) {
		t.Fatalf("help not escaped:\n%s", text)
	}
}

func TestRenderIsDeterministic(t *testing.T) {
	t.Parallel()
	reg := New()
	reg.Counter("z_total", "")
	reg.Counter("a_total", "")
	reg.Inc("z_total", map[string]string{"b": "2", "a": "1"})
	reg.Inc("a_total", nil)
	first := reg.Render()
	for i := 0; i < 10; i++ {
		if got := reg.Render(); got != first {
			t.Fatalf("render is not deterministic:\nfirst:\n%s\nnext:\n%s", first, got)
		}
	}
	if strings.Index(first, "a_total") > strings.Index(first, "z_total") {
		t.Fatalf("families not sorted:\n%s", first)
	}
}
