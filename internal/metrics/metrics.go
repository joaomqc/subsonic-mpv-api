package metrics

import (
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/collectors"
)

type Metrics struct {
	requests prometheus.Counter
	errors   prometheus.Counter
}

func New(reg prometheus.Registerer) *Metrics {
	m := &Metrics{
		requests: prometheus.NewCounter(prometheus.CounterOpts{
			Name: "subsonic_mpv_api_requests_total",
			Help: "Total number of HTTP requests handled by the API.",
		}),
		errors: prometheus.NewCounter(prometheus.CounterOpts{
			Name: "subsonic_mpv_api_errors_total",
			Help: "Total number of API errors encountered.",
		}),
	}

	reg.MustRegister(
		collectors.NewGoCollector(),
		collectors.NewProcessCollector(collectors.ProcessCollectorOpts{}),
		m.requests,
		m.errors,
	)
	return m
}

func (m *Metrics) RecordRequest() { m.requests.Inc() }
func (m *Metrics) RecordError()   { m.errors.Inc() }
