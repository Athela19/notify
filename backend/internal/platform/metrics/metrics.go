package metrics

import (
	"math"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
)

type kind int

const (
	counterKind kind = iota
	gaugeKind
	histogramKind
)

var defaultBuckets = []float64{50, 100, 250, 500, 1000, 2500, 5000, 10000, 30000}

type labelPair struct {
	key   string
	value string
}

type series struct {
	labels  []labelPair
	key     string
	value   atomic.Uint64
	count   atomic.Uint64
	sum     atomic.Uint64
	buckets []atomic.Uint64
}

type family struct {
	name    string
	help    string
	kind    kind
	buckets []float64
	series  sync.Map
}

type Registry struct {
	families sync.Map
}

func New() *Registry {
	return &Registry{}
}

var Default = New()

func init() {
	Default.Counter("notify_http_requests_total", "Total HTTP requests handled.")
	Default.Counter("notify_messages_enqueued_total", "Total outbound messages enqueued.")
	Default.Counter("notify_messages_sent_total", "Total outbound messages by final status.")
	Default.Counter("notify_jobs_failed_total", "Total failed jobs by reason.")
	Default.Gauge("notify_queue_depth", "Number of jobs by status.")
	Default.Gauge("notify_devices_by_status", "Number of devices by status.")
	Default.Counter("notify_webhook_deliveries_total", "Webhook delivery attempts by status.")
	Default.Counter("notify_send_paced_total", "Jobs delayed by per-device send pacing.")
	Default.Counter("notify_device_paused_total", "Devices paused by the circuit breaker.")
	Default.Counter("notify_circuit_breaker_total", "Circuit breaker activations by reason.")
	Default.Histogram("notify_delivery_latency_ms", "Delivery latency in milliseconds by event type.", defaultBuckets)
}

func (r *Registry) register(name, help string, k kind, buckets []float64) *family {
	if f, ok := r.families.Load(name); ok {
		return f.(*family)
	}
	f := &family{name: name, help: help, kind: k}
	if k == histogramKind {
		f.buckets = append([]float64(nil), buckets...)
		sort.Float64s(f.buckets)
	}
	actual, _ := r.families.LoadOrStore(name, f)
	return actual.(*family)
}

func (r *Registry) get(name string) *family {
	f, _ := r.families.Load(name)
	if f == nil {
		return nil
	}
	return f.(*family)
}

func (r *Registry) Counter(name, help string) {
	r.register(name, help, counterKind, nil)
}

func (r *Registry) Gauge(name, help string) {
	r.register(name, help, gaugeKind, nil)
}

func (r *Registry) Histogram(name, help string, buckets []float64) {
	if len(buckets) == 0 {
		buckets = defaultBuckets
	}
	r.register(name, help, histogramKind, buckets)
}

func (r *Registry) Inc(name string, labels map[string]string) {
	f := r.get(name)
	if f == nil {
		f = r.register(name, "", counterKind, nil)
	}
	if f.kind == counterKind {
		f.inc(labels)
	}
}

func (r *Registry) Set(name string, value float64, labels map[string]string) {
	f := r.get(name)
	if f == nil {
		f = r.register(name, "", gaugeKind, nil)
	}
	if f.kind == gaugeKind {
		f.set(value, labels)
	}
}

func (r *Registry) Observe(name string, value float64, labels map[string]string) {
	f := r.get(name)
	if f == nil {
		f = r.register(name, "", histogramKind, defaultBuckets)
	}
	if f.kind == histogramKind {
		f.observe(value, labels)
	}
}

func (r *Registry) Render() string {
	var families []*family
	r.families.Range(func(_, value any) bool {
		families = append(families, value.(*family))
		return true
	})
	sort.Slice(families, func(i, j int) bool { return families[i].name < families[j].name })

	var b strings.Builder
	for _, f := range families {
		f.render(&b)
	}
	return b.String()
}

func (f *family) seriesFor(labels map[string]string) *series {
	sorted := sortedLabels(labels)
	key := seriesKey(sorted)
	if existing, ok := f.series.Load(key); ok {
		return existing.(*series)
	}
	s := &series{labels: sorted, key: key}
	if f.kind == histogramKind {
		s.buckets = make([]atomic.Uint64, len(f.buckets))
	}
	actual, _ := f.series.LoadOrStore(key, s)
	return actual.(*series)
}

func (f *family) inc(labels map[string]string) {
	f.seriesFor(labels).value.Add(1)
}

func (f *family) set(value float64, labels map[string]string) {
	f.seriesFor(labels).value.Store(math.Float64bits(value))
}

func (f *family) observe(value float64, labels map[string]string) {
	s := f.seriesFor(labels)
	index := sort.SearchFloat64s(f.buckets, value)
	for i := index; i < len(s.buckets); i++ {
		s.buckets[i].Add(1)
	}
	s.count.Add(1)
	for {
		old := s.sum.Load()
		next := math.Float64bits(math.Float64frombits(old) + value)
		if s.sum.CompareAndSwap(old, next) {
			break
		}
	}
}

func (f *family) render(b *strings.Builder) {
	var entries []*series
	f.series.Range(func(_, value any) bool {
		entries = append(entries, value.(*series))
		return true
	})
	if len(entries) == 0 {
		return
	}
	sort.Slice(entries, func(i, j int) bool { return entries[i].key < entries[j].key })
	b.WriteString("# HELP ")
	b.WriteString(f.name)
	b.WriteByte(' ')
	b.WriteString(escapeHelp(f.help))
	b.WriteByte('\n')
	b.WriteString("# TYPE ")
	b.WriteString(f.name)
	b.WriteByte(' ')
	switch f.kind {
	case counterKind:
		b.WriteString("counter")
	case gaugeKind:
		b.WriteString("gauge")
	default:
		b.WriteString("histogram")
	}
	b.WriteByte('\n')

	for _, s := range entries {
		switch f.kind {
		case counterKind:
			b.WriteString(f.name)
			b.WriteString(formatLabels(s.labels, "", ""))
			b.WriteByte(' ')
			b.WriteString(strconv.FormatUint(s.value.Load(), 10))
			b.WriteByte('\n')
		case gaugeKind:
			b.WriteString(f.name)
			b.WriteString(formatLabels(s.labels, "", ""))
			b.WriteByte(' ')
			b.WriteString(formatFloat(math.Float64frombits(s.value.Load())))
			b.WriteByte('\n')
		case histogramKind:
			for i, le := range f.buckets {
				b.WriteString(f.name)
				b.WriteString("_bucket")
				b.WriteString(formatLabels(s.labels, "le", formatFloat(le)))
				b.WriteByte(' ')
				b.WriteString(strconv.FormatUint(s.buckets[i].Load(), 10))
				b.WriteByte('\n')
			}
			b.WriteString(f.name)
			b.WriteString("_bucket")
			b.WriteString(formatLabels(s.labels, "le", "+Inf"))
			b.WriteByte(' ')
			b.WriteString(strconv.FormatUint(s.count.Load(), 10))
			b.WriteByte('\n')
			b.WriteString(f.name)
			b.WriteString("_sum")
			b.WriteString(formatLabels(s.labels, "", ""))
			b.WriteByte(' ')
			b.WriteString(formatFloat(math.Float64frombits(s.sum.Load())))
			b.WriteByte('\n')
			b.WriteString(f.name)
			b.WriteString("_count")
			b.WriteString(formatLabels(s.labels, "", ""))
			b.WriteByte(' ')
			b.WriteString(strconv.FormatUint(s.count.Load(), 10))
			b.WriteByte('\n')
		}
	}
}

func sortedLabels(labels map[string]string) []labelPair {
	out := make([]labelPair, 0, len(labels))
	for key, value := range labels {
		out = append(out, labelPair{key: key, value: value})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].key < out[j].key })
	return out
}

func seriesKey(labels []labelPair) string {
	var b strings.Builder
	for _, label := range labels {
		b.WriteString(label.key)
		b.WriteByte(0)
		b.WriteString(label.value)
		b.WriteByte(1)
	}
	return b.String()
}

func formatLabels(labels []labelPair, extraKey, extraValue string) string {
	all := append([]labelPair(nil), labels...)
	if extraKey != "" {
		all = append(all, labelPair{key: extraKey, value: extraValue})
		sort.Slice(all, func(i, j int) bool { return all[i].key < all[j].key })
	}
	if len(all) == 0 {
		return ""
	}
	var b strings.Builder
	b.WriteByte('{')
	for i, label := range all {
		if i > 0 {
			b.WriteByte(',')
		}
		b.WriteString(label.key)
		b.WriteString("=\"")
		b.WriteString(escapeLabel(label.value))
		b.WriteByte('"')
	}
	b.WriteByte('}')
	return b.String()
}

func escapeLabel(value string) string {
	replacer := strings.NewReplacer(
		"\\", "\\\\",
		"\n", "\\n",
		"\"", "\\\"",
	)
	return replacer.Replace(value)
}

func escapeHelp(value string) string {
	replacer := strings.NewReplacer(
		"\\", "\\\\",
		"\n", "\\n",
	)
	return replacer.Replace(value)
}

func formatFloat(value float64) string {
	return strconv.FormatFloat(value, 'g', -1, 64)
}

func Inc(name string, labels map[string]string) {
	Default.Inc(name, labels)
}

func Set(name string, value float64, labels map[string]string) {
	Default.Set(name, value, labels)
}

func Observe(name string, value float64, labels map[string]string) {
	Default.Observe(name, value, labels)
}

func Render() string {
	return Default.Render()
}
