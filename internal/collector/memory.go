package collector

import (
	"log/slog"

	"github.com/AthennaMind/opnsense-exporter/opnsense"
	"github.com/prometheus/client_golang/prometheus"
)

type memoryCollector struct {
	total    *prometheus.Desc
	used     *prometheus.Desc
	arc      *prometheus.Desc
	instance string
}

func init() {
	collectorInstances = append(collectorInstances, &memoryCollector{})
}

func (c *memoryCollector) Name() string {
	return MemorySubsystem
}

func (c *memoryCollector) Register(namespace, instanceLabel string, log *slog.Logger) {
	c.instance = instanceLabel
	log.Debug("Registering collector", "collector", c.Name())
	c.total = buildPrometheusDesc(c.Name(), "total_bytes", "Physical memory in bytes", nil)
	c.used = buildPrometheusDesc(c.Name(), "used_bytes",
		"Memory in use in bytes as shown by the dashboard memory widget. Wired memory, including the ZFS ARC, counts as used", nil)
	c.arc = buildPrometheusDesc(c.Name(), "arc_bytes", "ZFS ARC size in bytes. Absent on systems without ZFS", nil)
}

func (c *memoryCollector) Describe(ch chan<- *prometheus.Desc) {
	ch <- c.total
	ch <- c.used
	ch <- c.arc
}

func (c *memoryCollector) Update(client *opnsense.Client, ch chan<- prometheus.Metric) *opnsense.APICallError {
	data, err := client.FetchMemory()
	if err != nil {
		return err
	}
	ch <- prometheus.MustNewConstMetric(c.total, prometheus.GaugeValue, data.TotalBytes, c.instance)
	ch <- prometheus.MustNewConstMetric(c.used, prometheus.GaugeValue, data.UsedBytes, c.instance)
	if data.HasARC {
		ch <- prometheus.MustNewConstMetric(c.arc, prometheus.GaugeValue, data.ARCBytes, c.instance)
	}
	return nil
}
