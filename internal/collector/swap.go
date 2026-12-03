package collector

import (
	"log/slog"

	"github.com/AthennaMind/opnsense-exporter/opnsense"
	"github.com/prometheus/client_golang/prometheus"
)

type swapCollector struct {
	total    *prometheus.Desc
	used     *prometheus.Desc
	instance string
}

func init() {
	collectorInstances = append(collectorInstances, &swapCollector{})
}

func (c *swapCollector) Name() string {
	return SwapSubsystem
}

func (c *swapCollector) Register(namespace, instanceLabel string, log *slog.Logger) {
	c.instance = instanceLabel
	log.Debug("Registering collector", "collector", c.Name())
	c.total = buildPrometheusDesc(c.Name(), "total_bytes", "Swap space in bytes by device", []string{"device"})
	c.used = buildPrometheusDesc(c.Name(), "used_bytes", "Used swap space in bytes by device", []string{"device"})
}

func (c *swapCollector) Describe(ch chan<- *prometheus.Desc) {
	ch <- c.total
	ch <- c.used
}

func (c *swapCollector) Update(client *opnsense.Client, ch chan<- prometheus.Metric) *opnsense.APICallError {
	devices, err := client.FetchSwap()
	if err != nil {
		return err
	}
	for _, d := range devices {
		ch <- prometheus.MustNewConstMetric(c.total, prometheus.GaugeValue, d.TotalBytes, d.Device, c.instance)
		ch <- prometheus.MustNewConstMetric(c.used, prometheus.GaugeValue, d.UsedBytes, d.Device, c.instance)
	}
	return nil
}
