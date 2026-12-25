package main

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/prometheus/client_golang/prometheus/testutil"
	"github.com/prometheus/common/expfmt"
	"github.com/prometheus/common/model"
)

type collector struct{ d *prometheus.Desc }

func (c collector) Describe(ch chan<- *prometheus.Desc) { ch <- c.d }
func (c collector) Collect(ch chan<- prometheus.Metric) {
	ch <- prometheus.MustNewConstMetric(c.d, prometheus.GaugeValue, 4.5, "x\"y\n")
	ch <- prometheus.NewMetricWithTimestamp(time.Unix(1, 0), prometheus.MustNewConstMetric(c.d, prometheus.GaugeValue, 1, "z"))
}

func main() {
	reg := prometheus.NewRegistry()
	f := promauto.With(reg)
	ops := f.NewCounter(prometheus.CounterOpts{Name: "myapp_processed_ops_total", Help: "The total number of processed events"})
	ops.Inc()
	ops.Add(2.5)
	temp := f.NewGaugeVec(prometheus.GaugeOpts{Namespace: "ns", Subsystem: "sub", Name: "temp", Help: "T \\ é", ConstLabels: prometheus.Labels{"c": "1"}}, []string{"room", "floor"})
	temp.WithLabelValues("kitchen", "1").Set(21.5)
	temp.With(prometheus.Labels{"floor": "2", "room": "bath"}).Sub(3)
	h := f.NewHistogram(prometheus.HistogramOpts{Name: "h_seconds", Help: "h", Buckets: prometheus.ExponentialBuckets(0.1, 2, 4)})
	s := f.NewSummary(prometheus.SummaryOpts{Name: "s", Help: "s", Objectives: map[float64]float64{0.5: 0.05, 0.9: 0.01}})
	for i := range 100 {
		h.Observe(float64(i) / 50)
		s.Observe(float64(i))
	}
	h.(prometheus.ExemplarObserver).ObserveWithExemplar(0.15, prometheus.Labels{"trace": "abc"})
	reg.MustRegister(collector{prometheus.NewDesc("own", "own help", []string{"l"}, nil)})
	reg.MustRegister(prometheus.NewGaugeFunc(prometheus.GaugeOpts{Name: "fn", Help: "f"}, func() float64 { return 7 }))
	req := f.NewCounterVec(prometheus.CounterOpts{Name: "http_total", Help: "r"}, []string{"code", "method"})
	mux := http.NewServeMux()
	mux.Handle("/metrics", promhttp.HandlerFor(reg, promhttp.HandlerOpts{EnableOpenMetrics: true}))
	mux.Handle("/x", promhttp.InstrumentHandlerCounter(req, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(418) })))
	srv := httptest.NewServer(mux)
	defer srv.Close()
	http.Get(srv.URL + "/x")
	http.Post(srv.URL+"/x", "", nil)
	for _, accept := range []string{"text/plain", "application/openmetrics-text; version=1.0.0"} {
		r, _ := http.NewRequest("GET", srv.URL+"/metrics", nil)
		r.Header.Set("Accept", accept)
		resp, err := http.DefaultClient.Do(r)
		b, _ := io.ReadAll(resp.Body)
		lines := []string{}
		for _, l := range strings.Split(string(b), "\n") {
			if !strings.Contains(l, "_created") {
				if i := strings.Index(l, `trace="abc"} 0.15 `); i > 0 {
					l = l[:i+18]
				}
				lines = append(lines, l)
			}
		}
		fmt.Println(err, resp.Header.Get("Content-Type"))
		fmt.Println(strings.Join(lines, "\n"))
	}
	err := reg.Register(prometheus.NewCounter(prometheus.CounterOpts{Name: "myapp_processed_ops_total", Help: "The total number of processed events"}))
	var are prometheus.AlreadyRegisteredError
	fmt.Println(err, errors.As(err, &are), are.ExistingCollector == ops)
	fmt.Println(reg.Register(prometheus.NewCounter(prometheus.CounterOpts{Name: "bad name", Help: ""})), reg.Register(prometheus.NewCounter(prometheus.CounterOpts{Name: "fn", Help: "other"})))
	func() { defer func() { fmt.Println("recovered:", recover()) }(); ops.Add(-1) }()
	func() { defer func() { fmt.Println("recovered:", recover()) }(); temp.WithLabelValues("one") }()
	_, err = temp.GetMetricWith(prometheus.Labels{"a": "b"})
	fmt.Println(err, temp.DeleteLabelValues("bath", "2"), temp.DeletePartialMatch(prometheus.Labels{"c": "9"}))
	fmt.Println(testutil.ToFloat64(ops), testutil.CollectAndCount(temp), testutil.CollectAndCompare(ops, strings.NewReader("# HELP myapp_processed_ops_total The total number of processed events\n# TYPE myapp_processed_ops_total counter\nmyapp_processed_ops_total 4\n")))
	p := expfmt.NewTextParser(model.UTF8Validation)
	mf, err := p.TextToMetricFamilies(strings.NewReader("# TYPE a histogram\na_bucket{le=\"1\"} 2\na_bucket{le=\"+Inf\"} 3\na_sum 4\na_count 3\nb{x=\"\\\"q\"} NaN 5\n"))
	fmt.Println(len(mf), err, mf["a"].Metric[0].Histogram.GetSampleCount(), mf["b"].Metric[0].Label[0].GetValue())
	_, err = p.TextToMetricFamilies(strings.NewReader("a{x=1} 2\n"))
	fmt.Println(err)
	d, err := model.ParseDuration("1d2h30m")
	fmt.Println(d, err, time.Duration(d), model.LabelSet{"b": "2", "a": "1"}, model.LabelSet{"a": "1"}.Fingerprint())
}
