// WireGuard metrics collector
// Коллектор метрик WireGuard

package collector

import (
	"log"
	"strings"
	"time"

	"github.com/prometheus/client_golang/prometheus"

	"wg_exporter/internal"
)

type WireGuardCollector struct {
	interval time.Duration

	receiveBytesDesc   *prometheus.Desc
	transmitBytesDesc  *prometheus.Desc
	latestHandshakeSec *prometheus.Desc
}

func NewWireGuardCollector(interval time.Duration) *WireGuardCollector {
	return &WireGuardCollector{
		interval: interval,
		receiveBytesDesc: prometheus.NewDesc(
			"wireguard_peer_receive_bytes_total",
			"Total received bytes per peer / Всего получено байт по пир-у",
			[]string{"iface", "peer"},
			nil,
		),
		transmitBytesDesc: prometheus.NewDesc(
			"wireguard_peer_transmit_bytes_total",
			"Total transmitted bytes per peer / Всего отправлено байт по пир-у",
			[]string{"iface", "peer"},
			nil,
		),
		latestHandshakeSec: prometheus.NewDesc(
			"wireguard_peer_last_handshake_seconds",
			"Seconds since last handshake / Секунды с момента последнего рукопожатия",
			[]string{"iface", "peer"},
			nil,
		),
	}
}

func (c *WireGuardCollector) Describe(ch chan<- *prometheus.Desc) {
	ch <- c.receiveBytesDesc
	ch <- c.transmitBytesDesc
	ch <- c.latestHandshakeSec
}

func (c *WireGuardCollector) Collect(ch chan<- prometheus.Metric) {
	output, err := internal.RunCommand("wg", "show", "all", "dump")
	if err != nil {
		log.Printf("Error executing wg show: %v", err)
		return
	}

	lines := strings.Split(strings.TrimSpace(output), "\n")
	for _, line := range lines {
		fields := strings.Split(line, "\t")
		if len(fields) < 9 {
			continue
		}

		iface := fields[0]
		peer := fields[1]
		// Skip endpoint at [3]
		latestHandshake := internal.ParseInt64(fields[4])
		receiveBytes := internal.ParseInt64(fields[5])
		transmitBytes := internal.ParseInt64(fields[6])

		ch <- prometheus.MustNewConstMetric(
			c.receiveBytesDesc,
			prometheus.CounterValue,
			float64(receiveBytes),
			iface, peer,
		)

		ch <- prometheus.MustNewConstMetric(
			c.transmitBytesDesc,
			prometheus.CounterValue,
			float64(transmitBytes),
			iface, peer,
		)

		ch <- prometheus.MustNewConstMetric(
			c.latestHandshakeSec,
			prometheus.GaugeValue,
			float64(latestHandshake),
			iface, peer,
		)
	}
}
