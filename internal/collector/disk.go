package collector

import (
	"log/slog"

	"github.com/AthennaMind/opnsense-exporter/opnsense"
	"github.com/prometheus/client_golang/prometheus"
)

type diskCollector struct {
	total     *prometheus.Desc
	used      *prometheus.Desc
	available *prometheus.Desc
	instance  string
}

func init() {
	collectorInstances = append(collectorInstances, &diskCollector{})
}

func (c *diskCollector) Name() string {
	return DiskSubsystem
}

func (c *diskCollector) Register(namespace, instanceLabel string, log *slog.Logger) {
	c.instance = instanceLabel
	log.Debug("Registering collector", "collector", c.Name())
	labels := []string{"device", "type", "mountpoint"}
	c.total = buildPrometheusDesc(c.Name(), "total_bytes", "Filesystem size in bytes", labels)
	c.used = buildPrometheusDesc(c.Name(), "used_bytes", "Used filesystem space in bytes", labels)
	c.available = buildPrometheusDesc(c.Name(), "available_bytes",
		"Filesystem space available to unprivileged users in bytes. Negative on UFS when the reserved space is in use", labels)
}

func (c *diskCollector) Describe(ch chan<- *prometheus.Desc) {
	ch <- c.total
	ch <- c.used
	ch <- c.available
}

func (c *diskCollector) Update(client *opnsense.Client, ch chan<- prometheus.Metric) *opnsense.APICallError {
	disks, err := client.FetchDisks()
	if err != nil {
		return err
	}
	for _, d := range disks {
		ch <- prometheus.MustNewConstMetric(c.total, prometheus.GaugeValue, d.TotalBytes, d.Device, d.Type, d.Mountpoint, c.instance)
		ch <- prometheus.MustNewConstMetric(c.used, prometheus.GaugeValue, d.UsedBytes, d.Device, d.Type, d.Mountpoint, c.instance)
		ch <- prometheus.MustNewConstMetric(c.available, prometheus.GaugeValue, d.AvailableBytes, d.Device, d.Type, d.Mountpoint, c.instance)
	}
	return nil
}
