package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

type Device struct {
	ID       int    `json:"id"`
	Mac      string `json:"mac"`
	Firmware string `json:"firmware"`
}

type metrics struct {
	devices prometheus.Gauge
	info    *prometheus.GaugeVec
}

func NewMetrics(reg prometheus.Registerer) *metrics {
	m := &metrics{
		devices: prometheus.NewGauge(prometheus.GaugeOpts{
			Namespace: "MetricVoyager",
			Name:      "connected_devices",
			Help:      "Number of currently connected devices.",
		}),
		info: prometheus.NewGaugeVec(prometheus.GaugeOpts{
			Namespace: "MetricVoyager",
			Name:      "device_info",
			Help:      "information about the metricvoyager environment.",
		}, []string{"version"}),
	}
	reg.MustRegister(m.devices, m.info)
	return m
}

func (m *metrics) IncrementDevice() {
	m.devices.Inc()
}

var dvc []Device
var version string

func init() {
	version = "1.17.9"
	dvc = []Device{
		{ID: 1, Mac: "123456789012", Firmware: "1.0.0"},
		{ID: 2, Mac: "1234567890123", Firmware: "1.0.1"},
	}
}

func getDevices(w http.ResponseWriter, r *http.Request) {
	b, err := json.Marshal(dvc)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write(b)
}

func main() {
	reg := prometheus.NewRegistry()
	//reg.MustRegister(collectors.NewGoCollector())
	m := NewMetrics(reg)

	m.devices.Set(float64(len(dvc)))
	m.info.With(prometheus.Labels{"version": version}).Set(1)

	dMux := http.NewServeMux()
	dMux.HandleFunc("/devices", getDevices)

	pMux := http.NewServeMux()
	promHandler := promhttp.HandlerFor(reg, promhttp.HandlerOpts{})
	pMux.Handle("/metrics", promHandler)

	go func() {
		fmt.Println("Server started on port 8080")
		log.Fatal(http.ListenAndServe(":8080", dMux))
	}()

	go func() {
		fmt.Println("prometheus server started on port 8081")
		log.Fatal(http.ListenAndServe(":8081", pMux))
	}()

	select {}

}
