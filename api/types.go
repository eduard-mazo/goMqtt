package api

// ConnectRequest is the broker connection configuration.
type ConnectRequest struct {
	Broker   string `json:"broker"`
	ClientID string `json:"clientId"`
	Username string `json:"username,omitempty"`
	Password string `json:"password,omitempty"`
	Group    string `json:"group"`
	Node     string `json:"node"`
}

// SimulationConfig controls valve simulation parameters.
type SimulationConfig struct {
	Interval string  `json:"interval"` // e.g. "500ms"
	Cycles   int     `json:"cycles"`
	Steps    int     `json:"steps"`
	Noise    float64 `json:"noise"`
	Signals  string  `json:"signals"` // optional comma-separated override
}

// StressConfig controls the stress test mode.
type StressConfig struct {
	Rate     int    `json:"rate"`     // target msgs/sec (0 = unlimited)
	Duration string `json:"duration"` // e.g. "30s"
}

// BenchmarkConfig controls benchmark measurement.
type BenchmarkConfig struct {
	Count       int    `json:"count"`
	Interval    string `json:"interval"`    // e.g. "10ms"
	Concurrency int    `json:"concurrency"` // number of workers
}

// SingleMessageRequest publishes one NBIRTH, NDATA, or NDEATH.
type SingleMessageRequest struct {
	Type string `json:"type"` // "NBIRTH" | "NDATA" | "NDEATH"
}

// PublisherStartRequest configures the active publisher.
// Mode "valve" (default) uses the existing valve simulation.
// Mode "uns" loads UNS signals from UNSContent (browser upload) or UNSFile (server path).
// Mode "solar" loads a solar plant JSON (same content fields, detected automatically).
type PublisherStartRequest struct {
	Mode       string `json:"mode"`                 // "valve" | "uns" | "solar"
	Interval   string `json:"interval,omitempty"`   // valve mode: e.g. "500ms"
	IntervalMs int    `json:"intervalMs,omitempty"` // uns/solar mode: milliseconds (default 1000)
	UNSFile    string `json:"unsFile,omitempty"`    // server-side path fallback
	UNSContent string `json:"unsContent,omitempty"` // file content sent from browser
}

// PublishSignalRequest publishes a single named metric via NDATA.
type PublishSignalRequest struct {
	MetricName string  `json:"metric_name"` // full UNS path e.g. "EPM/SSFV/EPM/Sede30/INV_1/AP"
	Value      float64 `json:"value"`
}

// PublishSignalsRequest publishes a batch of metrics via a single NDATA.
type PublishSignalsRequest struct {
	Signals []PublishSignalRequest `json:"signals"`
}

// SignalListResponse is returned by GET /api/signals, listing loaded signals.
type SignalListResponse struct {
	Count   int         `json:"count"`
	Signals []UNSSignal `json:"signals"`
}

// StatusResponse is the connection and mode state snapshot.
type StatusResponse struct {
	Connected     bool   `json:"connected"`
	Broker        string `json:"broker,omitempty"`
	ClientID      string `json:"clientId,omitempty"`
	Group         string `json:"group,omitempty"`
	Node          string `json:"node,omitempty"`
	BdSeq         uint64 `json:"bdSeq"`
	SimRunning    bool   `json:"simRunning"`
	StressRunning bool   `json:"stressRunning"`
	PubRunning    bool   `json:"pubRunning"`
}

// APIResponse is the standard HTTP response envelope.
type APIResponse struct {
	Success bool        `json:"success"`
	Message string      `json:"message,omitempty"`
	Data    interface{} `json:"data,omitempty"`
}

// WSEvent is a WebSocket push event envelope.
type WSEvent struct {
	Type    string      `json:"type"`
	Payload interface{} `json:"payload"`
}

// WebSocket event type constants.
const (
	EventMetricUpdate  = "metric_update"
	EventLog           = "log"
	EventStressStats   = "stress_stats"
	EventBenchmarkDone = "benchmark_done"
	EventStatus        = "status"
)

// MetricSnapshot is a single NDATA publication snapshot streamed to the UI.
type MetricSnapshot struct {
	Timestamp int64              `json:"timestamp"`
	Metrics   map[string]float64 `json:"metrics"`
	Seq       int                `json:"seq"`
	Cycle     int                `json:"cycle,omitempty"`
	Step      int                `json:"step,omitempty"`
	// UNSPaths is populated only in UNS mode: maps MetricName → structural UNS path.
	UNSPaths map[string]string `json:"unsPaths,omitempty"`
}

// StressStats is a live stress test statistics update.
type StressStats struct {
	Published    int64   `json:"published"`
	FailureCount int64   `json:"failureCount"`
	Rate         float64 `json:"rate"` // msgs/sec over the last window
	Elapsed      float64 `json:"elapsedSec"`
	TotalBytes   int64   `json:"totalBytes"`
	Running      bool    `json:"running"`
}

// BenchmarkResult holds completed benchmark measurement results.
type BenchmarkResult struct {
	Count       int     `json:"count"`
	Concurrency int     `json:"concurrency"`
	TotalMs     float64 `json:"totalMs"`
	MinMs       float64 `json:"minMs"`
	MaxMs       float64 `json:"maxMs"`
	AvgMs       float64 `json:"avgMs"`
	P50Ms       float64 `json:"p50Ms"`
	P90Ms       float64 `json:"p90Ms"`
	P95Ms       float64 `json:"p95Ms"`
	P99Ms       float64 `json:"p99Ms"`
	MsgsPerSec  float64 `json:"msgsPerSec"`
}

// LogEntry is a structured log message for the UI console.
type LogEntry struct {
	Level   string `json:"level"` // "info" | "warn" | "error"
	Message string `json:"message"`
	Time    string `json:"time"`
}
