package collector

import (
	"github.com/AthennaMind/opnsense-exporter/opnsense"
	"github.com/prometheus/client_golang/prometheus"
)

func buildPrometheusDesc(subsystem, name, help string, labels []string) *prometheus.Desc {
	if labels != nil {
		labels = append(labels, instanceLabelName)
	} else {
		labels = []string{instanceLabelName}
	}

	return prometheus.NewDesc(
		prometheus.BuildFQName(namespace, subsystem, name),
		help,
		labels,
		nil,
	)
}

// parseStringToBool parses a string value to a bool value.
// The value is considered true if it is not "0".
func parseStringToBool(value string) bool {
	return value != "0"
}

// sendCounter sends a metric for a value the client read as a Counter. A
// value the client could not use is left out for this scrape. The client
// already logged why.
func sendCounter(ch chan<- prometheus.Metric, desc *prometheus.Desc, valueType prometheus.ValueType, counter opnsense.Counter, labelValues ...string) {
	if !counter.OK {
		return
	}
	ch <- prometheus.MustNewConstMetric(desc, valueType, float64(counter.Value), labelValues...)
}
