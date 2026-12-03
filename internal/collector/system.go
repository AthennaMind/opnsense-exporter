package collector

import (
	"log/slog"

	"github.com/AthennaMind/opnsense-exporter/opnsense"
	"github.com/prometheus/client_golang/prometheus"
)

type systemCollector struct {
	uptime   *prometheus.Desc
	load1    *prometheus.Desc
	load5    *prometheus.Desc
	load15   *prometheus.Desc
	instance string
}

func init() {
	collectorInstances = append(collectorInstances, &systemCollector{})
}

func (c *systemCollector) Name() string {
	return SystemSubsystem
}

func (c *systemCollector) Register(namespace, instanceLabel string, log *slog.Logger) {
	c.instance = instanceLabel
	log.Debug("Registering collector", "collector", c.Name())
	c.uptime = buildPrometheusDesc(c.Name(), "uptime_seconds", "Time since the system booted in seconds", nil)
	c.load1 = buildPrometheusDesc(c.Name(), "load1", "1 minute load average", nil)
	c.load5 = buildPrometheusDesc(c.Name(), "load5", "5 minute load average", nil)
	c.load15 = buildPrometheusDesc(c.Name(), "load15", "15 minute load average", nil)
}

func (c *systemCollector) Describe(ch chan<- *prometheus.Desc) {
	ch <- c.uptime
	ch <- c.load1
	ch <- c.load5
	ch <- c.load15
}

func (c *systemCollector) Update(client *opnsense.Client, ch chan<- prometheus.Metric) *opnsense.APICallError {
	data, err := client.FetchSystemTime()
	if err != nil {
		return err
	}
	ch <- prometheus.MustNewConstMetric(c.uptime, prometheus.GaugeValue, data.UptimeSeconds, c.instance)
	ch <- prometheus.MustNewConstMetric(c.load1, prometheus.GaugeValue, data.Load1, c.instance)
	ch <- prometheus.MustNewConstMetric(c.load5, prometheus.GaugeValue, data.Load5, c.instance)
	ch <- prometheus.MustNewConstMetric(c.load15, prometheus.GaugeValue, data.Load15, c.instance)
	return nil
}
