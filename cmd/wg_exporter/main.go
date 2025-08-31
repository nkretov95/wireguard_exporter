// WireGuard Exporter main entrypoint
// Главная точка входа WireGuard Exporter

package main

import (
	"flag"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"

	"wg_exporter/collector"
)

var (
	listenAddress = flag.String("web.listen-address", ":9586",
		"Address to listen on for web interface and telemetry. / Адрес для HTTP сервера и телеметрии.")
	metricsPath = flag.String("web.telemetry-path", "/metrics",
		"Path under which to expose metrics. / Путь, по которому отдавать метрики.")
	interval = flag.Duration("interval", 10*time.Second,
		"Collection interval for rate metrics. / Интервал сбора метрик (для расчета rate).")
	showHelp = flag.Bool("help", false,
		"Show help message. / Показать справку.")
)

func main() {
	flag.Parse()

	if *showHelp {
		flag.Usage()
		os.Exit(0)
	}

	log.Printf("Starting WireGuard Exporter on %s", *listenAddress)

	// Register WireGuard collector
	coll := collector.NewWireGuardCollector(*interval)
	prometheus.MustRegister(coll)

	// HTTP handler for metrics
	http.Handle(*metricsPath, promhttp.Handler())

	// Healthcheck endpoint
	http.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})

	log.Fatal(http.ListenAndServe(*listenAddress, nil))
}
