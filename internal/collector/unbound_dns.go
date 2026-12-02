package collector

import (
	"log/slog"
	"slices"
	"strings"

	"github.com/AthennaMind/opnsense-exporter/opnsense"
	"github.com/prometheus/client_golang/prometheus"
)

// unboundMetric maps one unbound stat to one series.
type unboundMetric struct {
	key       string
	desc      *prometheus.Desc
	valueType prometheus.ValueType
	// labelValue is set when desc has one variable label.
	labelValue string
	// scale multiplies the raw value. Zero means 1.
	scale float64
}

// unboundMetricFamily maps every stat under prefix to one labeled series.
// The label value is the rest of the stat name after prefix.
type unboundMetricFamily struct {
	prefix    string
	desc      *prometheus.Desc
	valueType prometheus.ValueType
	exclude   []string
}

type unboundDNSCollector struct {
	log           *slog.Logger
	metrics       []unboundMetric
	families      []unboundMetricFamily
	recursionTime *prometheus.Desc

	subsystem string
	instance  string
}

func init() {
	collectorInstances = append(collectorInstances, &unboundDNSCollector{
		subsystem: UnboundDNSSubsystem,
	})
}

func (c *unboundDNSCollector) Name() string {
	return c.subsystem
}

func (c *unboundDNSCollector) Register(namespace, instanceLabel string, log *slog.Logger) {
	c.log = log
	c.instance = instanceLabel
	c.log.Debug("Registering collector", "collector", c.Name())

	counter := func(key, name, help string) unboundMetric {
		return unboundMetric{
			key:       key,
			desc:      buildPrometheusDesc(c.subsystem, name, help, nil),
			valueType: prometheus.CounterValue,
		}
	}
	gauge := func(key, name, help string) unboundMetric {
		return unboundMetric{
			key:       key,
			desc:      buildPrometheusDesc(c.subsystem, name, help, nil),
			valueType: prometheus.GaugeValue,
		}
	}
	labeled := func(desc *prometheus.Desc, valueType prometheus.ValueType, pairs ...string) []unboundMetric {
		out := make([]unboundMetric, 0, len(pairs)/2)
		for i := 0; i+1 < len(pairs); i += 2 {
			out = append(out, unboundMetric{
				key:        pairs[i],
				desc:       desc,
				valueType:  valueType,
				labelValue: pairs[i+1],
			})
		}
		return out
	}
	family := func(prefix, name, help, label string, valueType prometheus.ValueType, exclude ...string) unboundMetricFamily {
		return unboundMetricFamily{
			prefix:    prefix,
			desc:      buildPrometheusDesc(c.subsystem, name, help, []string{label}),
			valueType: valueType,
			exclude:   exclude,
		}
	}

	queueTimeMax := gauge("total.query.queue_time_us.max", "query_queue_time_max_seconds",
		"Maximum time a query waited in the socket buffer in seconds")
	queueTimeMax.scale = 1e-6

	c.metrics = []unboundMetric{
		gauge("time.up", "uptime_seconds",
			"Uptime of the unbound DNS service in seconds"),

		counter("total.num.queries", "queries_total",
			"Total number of queries received"),
		counter("total.num.cachehits", "cache_hits_total",
			"Total number of queries answered from cache"),
		counter("total.num.cachemiss", "cache_misses_total",
			"Total number of queries that needed recursive processing"),
		counter("total.num.prefetch", "prefetches_total",
			"Total number of cache prefetches performed"),
		counter("total.num.expired", "expired_replies_total",
			"Total number of replies that served an expired cache entry"),
		counter("total.num.recursivereplies", "recursive_replies_total",
			"Total number of replies sent to queries that needed recursive processing"),
		counter("total.num.queries_timed_out", "queries_timed_out_total",
			"Total number of queries dropped because they waited in the UDP socket buffer too long"),
		counter("total.num.queries_ip_ratelimited", "queries_ip_ratelimited_total",
			"Total number of queries rate limited by IP"),
		counter("total.num.queries_discard_timeout", "queries_discard_timeout_total",
			"Total number of queries removed due to discard-timeout"),
		counter("total.num.queries_wait_limit", "queries_wait_limit_total",
			"Total number of queries removed due to wait-limit"),
		counter("total.num.queries_replyaddr_limit", "queries_replyaddr_limit_total",
			"Total number of queries removed due to reply address limits"),
		counter("total.num.dns_error_reports", "dns_error_reports_total",
			"Total number of DNS Error Reports generated"),
		counter("total.requestlist.overwritten", "request_list_overwritten_total",
			"Total number of requests in the request list overwritten by newer entries"),
		counter("total.requestlist.exceeded", "request_list_exceeded_total",
			"Total number of queries dropped because the request list was full"),

		gauge("total.requestlist.avg", "request_list_avg",
			"Average number of requests in the request list on insert of a new recursive query"),
		gauge("total.requestlist.max", "request_list_max",
			"Maximum size attained by the request list"),
		gauge("total.requestlist.current.all", "request_list_current_all",
			"Current size of the request list including internally generated queries"),
		gauge("total.requestlist.current.user", "request_list_current_user",
			"Current size of the request list counting only client queries"),
		gauge("total.requestlist.current.replies", "request_list_current_replies",
			"Current number of reply entries waiting on request list entries"),
		gauge("total.recursion.time.avg", "recursion_time_avg_seconds",
			"Average time to answer queries that needed recursive processing in seconds"),
		gauge("total.recursion.time.median", "recursion_time_median_seconds",
			"Median time to answer queries that needed recursive processing in seconds"),
		gauge("total.tcpusage", "tcp_buffers_in_use",
			"Currently held TCP buffers for incoming connections"),
		queueTimeMax,

		counter("num.query.tcp", "queries_tcp_total",
			"Total number of queries received over TCP"),
		counter("num.query.tcpout", "queries_tcp_out_total",
			"Total number of outgoing queries sent over TCP to other servers"),
		counter("num.query.udpout", "queries_udp_out_total",
			"Total number of outgoing queries sent over UDP to other servers"),
		counter("num.query.tls", "queries_tls_total",
			"Total number of queries received over TLS"),
		counter("num.query.tls.resume", "queries_tls_resume_total",
			"Total number of TLS queries that used session resumption"),
		counter("num.query.https", "queries_https_total",
			"Total number of queries received over DNS over HTTPS"),
		counter("num.query.ipv6", "queries_ipv6_total",
			"Total number of queries received over IPv6"),
		counter("num.query.edns.present", "queries_edns_present_total",
			"Total number of queries with an EDNS OPT record"),
		counter("num.query.edns.DO", "queries_edns_do_total",
			"Total number of queries with the EDNS DO (DNSSEC OK) bit set"),
		counter("num.query.ratelimited", "queries_ratelimited_total",
			"Total number of queries turned away from upstream servers due to rate limiting"),

		counter("num.answer.rcode.nodata", "answers_nodata_total",
			"Total number of answers with the pseudo rcode nodata"),
		counter("num.answer.secure", "answer_secure_total",
			"Total number of responses that successfully passed DNSSEC validation"),
		counter("num.answer.bogus", "answer_bogus_total",
			"Total number of responses that failed DNSSEC validation"),
		counter("num.rrset.bogus", "rrset_bogus_total",
			"Total number of rrsets marked bogus by the validator"),
		counter("num.valops", "validation_operations_total",
			"Total number of validation operations performed by the validator"),

		counter("unwanted.queries", "unwanted_queries_total",
			"Total number of queries refused or dropped by access control"),
		counter("unwanted.replies", "unwanted_replies_total",
			"Total number of unwanted or unsolicited replies"),

		gauge("mem.streamwait", "memory_stream_wait_bytes",
			"Memory used by the TCP and TLS stream wait buffers in bytes"),
	}

	c.metrics = append(c.metrics, labeled(
		buildPrometheusDesc(c.subsystem, "queries_cookie_total",
			"Total number of queries by DNS Cookie status", []string{"status"}),
		prometheus.CounterValue,
		"total.num.queries_cookie_valid", "valid",
		"total.num.queries_cookie_client", "client",
		"total.num.queries_cookie_invalid", "invalid",
	)...)
	c.metrics = append(c.metrics, labeled(
		buildPrometheusDesc(c.subsystem, "queries_authzone_total",
			"Total number of queries answered from auth-zone data by direction", []string{"direction"}),
		prometheus.CounterValue,
		"num.query.authzone.up", "up",
		"num.query.authzone.down", "down",
	)...)
	c.metrics = append(c.metrics, labeled(
		buildPrometheusDesc(c.subsystem, "cache_entries",
			"Number of entries in the cache", []string{"cache"}),
		prometheus.GaugeValue,
		"msg.cache.count", "message",
		"rrset.cache.count", "rrset",
		"infra.cache.count", "infra",
		"key.cache.count", "key",
		"dnscrypt_shared_secret.cache.count", "dnscrypt_shared_secret",
		"dnscrypt_nonce.cache.count", "dnscrypt_nonce",
	)...)
	c.metrics = append(c.metrics, labeled(
		buildPrometheusDesc(c.subsystem, "cache_max_collisions",
			"Maximum number of hash table collisions in the cache", []string{"cache"}),
		prometheus.GaugeValue,
		"msg.cache.max_collisions", "message",
		"rrset.cache.max_collisions", "rrset",
	)...)

	c.families = []unboundMetricFamily{
		family("num.query.type.", "query_types_total",
			"Total number of queries by query type", "type", prometheus.CounterValue),
		family("num.query.class.", "query_classes_total",
			"Total number of queries by query class", "class", prometheus.CounterValue),
		family("num.query.opcode.", "query_opcodes_total",
			"Total number of queries by opcode", "opcode", prometheus.CounterValue),
		family("num.query.flags.", "query_flags_total",
			"Total number of queries by header flag set", "flag", prometheus.CounterValue),
		family("num.query.aggressive.", "query_aggressive_nsec_total",
			"Total number of queries answered from cached NSEC records by rcode", "rcode", prometheus.CounterValue),
		// nodata is a pseudo rcode. Its answers are also counted as NOERROR
		// so it gets its own metric to keep sum() by rcode correct.
		family("num.answer.rcode.", "answer_rcodes_total",
			"Total number of answers by rcode", "rcode", prometheus.CounterValue, "nodata"),
		family("mem.cache.", "memory_caches_bytes",
			"Memory used by caches in bytes", "cache", prometheus.GaugeValue),
		family("mem.mod.", "memory_modules_bytes",
			"Memory used by modules in bytes", "module", prometheus.GaugeValue),
		family("mem.http.", "memory_http_buffers_bytes",
			"Memory used by DNS over HTTPS buffers in bytes", "buffer", prometheus.GaugeValue),
	}

	c.recursionTime = buildPrometheusDesc(c.subsystem, "recursion_time_seconds",
		"Histogram of the time to answer queries that needed recursive processing in seconds",
		nil,
	)
}

func (c *unboundDNSCollector) Describe(ch chan<- *prometheus.Desc) {
	seen := make(map[*prometheus.Desc]bool)
	for _, m := range c.metrics {
		if !seen[m.desc] {
			seen[m.desc] = true
			ch <- m.desc
		}
	}
	for _, f := range c.families {
		ch <- f.desc
	}
	ch <- c.recursionTime
}

func (c *unboundDNSCollector) Update(client *opnsense.Client, ch chan<- prometheus.Metric) *opnsense.APICallError {
	stats, err := client.FetchUnboundStats()
	if err != nil {
		return err
	}

	// Label values come from the API. The Must* constructors would panic
	// on a bad one, and a panic here kills the exporter since Update runs
	// in its own goroutine. So bad series are logged and skipped.
	send := func(metric prometheus.Metric, err error) {
		if err != nil {
			c.log.Warn("skipping invalid unbound metric", "collector", c.Name(), "err", err.Error())
			return
		}
		ch <- metric
	}

	for _, m := range c.metrics {
		value, ok := stats.Values[m.key]
		if !ok {
			continue
		}
		if m.scale != 0 {
			value *= m.scale
		}
		labels := []string{c.instance}
		if m.labelValue != "" {
			labels = []string{m.labelValue, c.instance}
		}
		send(prometheus.NewConstMetric(m.desc, m.valueType, value, labels...))
	}

	for key, value := range stats.Values {
		for _, f := range c.families {
			label, ok := strings.CutPrefix(key, f.prefix)
			if !ok || label == "" || slices.Contains(f.exclude, label) {
				continue
			}
			send(prometheus.NewConstMetric(f.desc, f.valueType, value, label, c.instance))
		}
	}

	// Unbound has no histogram sum. The average covers the same recursive
	// replies the histogram counts, so avg * count gives it. Without the
	// average the sum is unknown and a zero would fake a 0s latency, so the
	// histogram is skipped.
	avg, hasAvg := stats.Values["total.recursion.time.avg"]
	if len(stats.Histogram) > 0 && hasAvg {
		var count uint64
		buckets := make(map[float64]uint64, len(stats.Histogram))
		for _, b := range stats.Histogram {
			count += b.Count
			buckets[b.UpperBound] = count
		}
		send(prometheus.NewConstHistogram(c.recursionTime, count, avg*float64(count), buckets, c.instance))
	}

	return nil
}
