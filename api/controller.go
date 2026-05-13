package api

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"math/rand"
	"os"
	"runtime"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	mqtt "github.com/eclipse/paho.mqtt.golang"
	"goMqtt/sparkplug"
)

func readFile(path string) (string, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("read %q: %w", path, err)
	}
	return string(b), nil
}

func jsonUnmarshal(data []byte, v any) error {
	return json.Unmarshal(data, v)
}

// Controller manages MQTT connectivity and test mode execution.
type Controller struct {
	mu  sync.Mutex
	hub *Hub

	client mqtt.Client
	node   *sparkplug.Node
	cfg    ConnectRequest

	simCancel     context.CancelFunc
	simRunning    atomic.Bool
	stressCancel  context.CancelFunc
	stressRunning atomic.Bool
	pubCancel     context.CancelFunc
	pubRunning    atomic.Bool

	// unsLastMs persists the monotonic timestamp guard across UNS publisher restarts
	// so a new simulator never re-uses timestamps already written to the TSDB.
	unsLastMs atomic.Uint64

	// loadedSignals holds the current signal list (UNS or solar mode).
	// Protected by mu; nil when no publisher has been started yet.
	loadedSignals []UNSSignal
	solarSim      *SolarSimulator
}

// NewController constructs a Controller backed by the given WebSocket hub.
func NewController(hub *Hub) *Controller {
	return &Controller{hub: hub}
}

func (c *Controller) log(level, msg string) {
	c.hub.Broadcast(WSEvent{
		Type: EventLog,
		Payload: LogEntry{
			Level:   level,
			Message: msg,
			Time:    time.Now().Format("15:04:05.000"),
		},
	})
}

// BroadcastStatus pushes the current status to all WebSocket clients.
func (c *Controller) BroadcastStatus() {
	c.hub.Broadcast(WSEvent{Type: EventStatus, Payload: c.Status()})
}

// Status returns a snapshot of the current connection and mode state.
func (c *Controller) Status() StatusResponse {
	c.mu.Lock()
	defer c.mu.Unlock()
	s := StatusResponse{
		SimRunning:    c.simRunning.Load(),
		StressRunning: c.stressRunning.Load(),
		PubRunning:    c.pubRunning.Load(),
	}
	if c.client != nil && c.client.IsConnected() {
		s.Connected = true
		s.Broker = c.cfg.Broker
		s.ClientID = c.cfg.ClientID
		s.Group = c.cfg.Group
		s.Node = c.cfg.Node
		if c.node != nil {
			s.BdSeq = c.node.Bdseq()
		}
	}
	return s
}

// Connect establishes an MQTT connection and publishes NBIRTH.
func (c *Controller) Connect(req ConnectRequest) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.client != nil && c.client.IsConnected() {
		return fmt.Errorf("already connected; call disconnect first")
	}

	signals := defaultSignalNames()
	node := sparkplug.NewNode(req.Group, req.Node)
	opts := node.NewClientOptions(req.Broker, req.ClientID, req.Username, req.Password)

	client := mqtt.NewClient(opts)
	if token := client.Connect(); token.Wait() && token.Error() != nil {
		return fmt.Errorf("connect: %w", token.Error())
	}

	node.SubscribeNCMD(client, func() {
		c.log("warn", "NCMD received — re-publishing NBIRTH")
		if err := node.PublishNBirth(client, valveInitMetrics(signals)); err != nil {
			c.log("error", fmt.Sprintf("re-publish NBIRTH: %v", err))
		}
		c.BroadcastStatus()
	})
	if err := node.PublishNBirth(client, valveInitMetrics(signals)); err != nil {
		c.log("error", fmt.Sprintf("publish NBIRTH: %v", err))
	}

	c.client = client
	c.node = node
	c.cfg = req
	return nil
}

// Disconnect publishes NDEATH and closes the MQTT connection.
func (c *Controller) Disconnect() error {
	c.StopSimulation()
	c.StopStress()
	c.StopPublisher()

	c.mu.Lock()
	defer c.mu.Unlock()

	if c.client == nil || !c.client.IsConnected() {
		return fmt.Errorf("not connected")
	}
	if err := c.node.PublishNDeath(c.client); err != nil {
		c.log("error", fmt.Sprintf("publish NDEATH: %v", err))
	}
	c.client.Disconnect(500)
	c.client = nil
	c.node = nil
	return nil
}

// PublishSingle publishes one NBIRTH, NDATA, or NDEATH message.
func (c *Controller) PublishSingle(req SingleMessageRequest) error {
	c.mu.Lock()
	client := c.client
	node := c.node
	c.mu.Unlock()

	if client == nil || !client.IsConnected() {
		return fmt.Errorf("not connected")
	}
	signals := defaultSignalNames()
	var err error
	switch req.Type {
	case "NBIRTH":
		err = node.PublishNBirth(client, valveInitMetrics(signals))
	case "NDATA":
		err = node.PublishNData(client, valveDataMetrics(signals))
	case "NDEATH":
		err = node.PublishNDeath(client)
	default:
		return fmt.Errorf("unknown message type: %q", req.Type)
	}
	if err != nil {
		c.log("error", fmt.Sprintf("Publish %s: %v", req.Type, err))
		return err
	}
	c.log("info", fmt.Sprintf("Published %s", req.Type))
	return nil
}

// StartSimulation starts the valve simulation in a background goroutine.
func (c *Controller) StartSimulation(cfg SimulationConfig) error {
	if c.simRunning.Load() {
		return fmt.Errorf("simulation already running")
	}
	c.mu.Lock()
	client := c.client
	node := c.node
	c.mu.Unlock()

	if client == nil || !client.IsConnected() {
		return fmt.Errorf("not connected")
	}

	interval, err := time.ParseDuration(cfg.Interval)
	if err != nil {
		return fmt.Errorf("invalid interval: %w", err)
	}
	if cfg.Cycles <= 0 {
		cfg.Cycles = 3
	}
	if cfg.Steps <= 0 {
		cfg.Steps = 20
	}

	signals := defaultSignalNames()
	if cfg.Signals != "" {
		parts := strings.Split(cfg.Signals, ",")
		if len(parts) == 8 {
			for i, s := range parts {
				signals[i] = strings.TrimSpace(s)
			}
		}
	}

	ctx, cancel := context.WithCancel(context.Background())
	c.mu.Lock()
	c.simCancel = cancel
	c.mu.Unlock()
	c.simRunning.Store(true)
	c.BroadcastStatus()

	go func() {
		defer func() {
			c.simRunning.Store(false)
			c.BroadcastStatus()
		}()
		runValveSim(ctx, node, client, signals, cfg.Cycles, cfg.Steps, interval, cfg.Noise,
			func(snap MetricSnapshot) {
				c.hub.Broadcast(WSEvent{Type: EventMetricUpdate, Payload: snap})
			},
			func(msg string) { c.log("info", msg) },
		)
	}()
	return nil
}

// StopSimulation cancels a running simulation.
func (c *Controller) StopSimulation() {
	c.mu.Lock()
	cancel := c.simCancel
	c.mu.Unlock()
	if cancel != nil {
		cancel()
	}
}

// StartStress starts the stress test in a background goroutine.
func (c *Controller) StartStress(cfg StressConfig) error {
	if c.stressRunning.Load() {
		return fmt.Errorf("stress test already running")
	}
	c.mu.Lock()
	client := c.client
	node := c.node
	c.mu.Unlock()

	if client == nil || !client.IsConnected() {
		return fmt.Errorf("not connected")
	}

	dur, err := time.ParseDuration(cfg.Duration)
	if err != nil {
		return fmt.Errorf("invalid duration: %w", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), dur)
	c.mu.Lock()
	c.stressCancel = cancel
	c.mu.Unlock()
	c.stressRunning.Store(true)
	c.BroadcastStatus()

	go func() {
		defer func() {
			cancel()
			c.stressRunning.Store(false)
			c.BroadcastStatus()
		}()
		runStressTest(ctx, node, client, cfg.Rate, func(stats StressStats) {
			c.hub.Broadcast(WSEvent{Type: EventStressStats, Payload: stats})
		})
	}()
	return nil
}

// StopStress cancels a running stress test.
func (c *Controller) StopStress() {
	c.mu.Lock()
	cancel := c.stressCancel
	c.mu.Unlock()
	if cancel != nil {
		cancel()
	}
}

// StartPublisher starts continuous NDATA publishing.
// req.Mode == "uns" loads UNS signals; anything else uses the valve model.
func (c *Controller) StartPublisher(req PublisherStartRequest) error {
	if c.pubRunning.Load() {
		return fmt.Errorf("publisher already running")
	}
	c.mu.Lock()
	client := c.client
	node := c.node
	c.mu.Unlock()

	if client == nil || !client.IsConnected() {
		return fmt.Errorf("not connected")
	}

	ctx, cancel := context.WithCancel(context.Background())
	c.mu.Lock()
	c.pubCancel = cancel
	c.mu.Unlock()
	c.pubRunning.Store(true)
	c.BroadcastStatus()

	if req.Mode == "uns" || req.Mode == "solar" {
		go func() {
			defer func() {
				c.pubRunning.Store(false)
				c.BroadcastStatus()
			}()
			lastMs := c.runUNSPublisher(ctx, req, node, client)
			c.unsLastMs.Store(lastMs)
		}()
		return nil
	}

	// Valve mode (unchanged behaviour).
	interval := 500 * time.Millisecond
	if req.Interval != "" {
		if d, err := time.ParseDuration(req.Interval); err == nil {
			interval = d
		}
	}
	signals := defaultSignalNames()
	go func() {
		defer func() {
			c.pubRunning.Store(false)
			c.BroadcastStatus()
		}()
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		var seq int
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				if err := node.PublishNData(client, valveDataMetrics(signals)); err != nil {
					c.log("error", fmt.Sprintf("publisher publish: %v", err))
				}
				seq++
				ts := sparkplug.NowMs()
				snap := MetricSnapshot{
					Timestamp: int64(ts),
					Seq:       seq,
					Metrics:   randomMetrics(signals),
				}
				c.hub.Broadcast(WSEvent{Type: EventMetricUpdate, Payload: snap})
			}
		}
	}()
	return nil
}

// Signals returns the currently loaded signal list (nil if no publisher active).
func (c *Controller) Signals() []UNSSignal {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.loadedSignals
}

// PublishSignal publishes a single metric value via NDATA.
// If the node has no active BIRTH it returns an error.
func (c *Controller) PublishSignal(req PublishSignalRequest) error {
	c.mu.Lock()
	client := c.client
	node := c.node
	sim := c.solarSim
	sigs := c.loadedSignals
	c.mu.Unlock()

	if client == nil || !client.IsConnected() {
		return fmt.Errorf("not connected")
	}
	if node == nil {
		return fmt.Errorf("no active node — connect and start publisher first")
	}

	// Find matching signal definition.
	var sig *UNSSignal
	for i := range sigs {
		if sigs[i].MetricName == req.MetricName {
			sig = &sigs[i]
			break
		}
	}
	if sig == nil {
		return fmt.Errorf("signal %q not in loaded catalog", req.MetricName)
	}

	if sim != nil {
		sim.SetValue(req.MetricName, req.Value)
	}

	ts := sparkplug.NowMs()
	m := buildUNSMetric(SimValue{Signal: *sig, Value: req.Value, Timestamp: ts}, false)
	return node.PublishNDataSelected(client, []*sparkplug.Metric{m})
}

// PublishSignals publishes a batch of metrics via a single NDATA.
func (c *Controller) PublishSignals(req PublishSignalsRequest) error {
	c.mu.Lock()
	client := c.client
	node := c.node
	sim := c.solarSim
	sigs := c.loadedSignals
	c.mu.Unlock()

	if client == nil || !client.IsConnected() {
		return fmt.Errorf("not connected")
	}
	if node == nil {
		return fmt.Errorf("no active node — connect and start publisher first")
	}

	// Index loaded signals by name for fast lookup.
	sigIdx := make(map[string]*UNSSignal, len(sigs))
	for i := range sigs {
		sigIdx[sigs[i].MetricName] = &sigs[i]
	}

	ts := sparkplug.NowMs()
	var metrics []*sparkplug.Metric
	for _, item := range req.Signals {
		sig, ok := sigIdx[item.MetricName]
		if !ok {
			c.log("warn", fmt.Sprintf("publish signals: %q not in catalog, skipped", item.MetricName))
			continue
		}
		if sim != nil {
			sim.SetValue(item.MetricName, item.Value)
		}
		metrics = append(metrics, buildUNSMetric(SimValue{Signal: *sig, Value: item.Value, Timestamp: ts}, false))
	}
	if len(metrics) == 0 {
		return fmt.Errorf("no matching signals to publish")
	}
	return node.PublishNDataSelected(client, metrics)
}

// runUNSPublisher implements the UNS/solar publisher loop. Returns the last
// emitted ms timestamp so the caller can seed the next simulator instance.
func (c *Controller) runUNSPublisher(
	ctx context.Context,
	req PublisherStartRequest,
	node *sparkplug.Node,
	client mqtt.Client,
) uint64 {
	intervalMs := req.IntervalMs
	if intervalMs <= 0 {
		intervalMs = 1000
	}

	// Load signals — auto-detect solar JSON vs. UNS text format.
	var signals []UNSSignal
	var err error
	content := req.UNSContent
	if content == "" {
		unsFile := req.UNSFile
		if unsFile == "" {
			unsFile = "./uns_signals.json"
		}
		data, readErr := readFileContent(unsFile)
		if readErr != nil {
			c.log("error", fmt.Sprintf("load signals: %v", readErr))
			return 0
		}
		content = data
	}

	if IsSolarJSON(content) {
		signals, err = ParseSolarContent(content)
		c.log("info", "detected solar plant JSON format")
	} else {
		signals, err = ParseUNSContent(content)
	}
	if err != nil {
		c.log("error", fmt.Sprintf("signal loader: %v", err))
		return 0
	}
	c.log("info", fmt.Sprintf("loaded %d signals", len(signals)))

	// Choose simulator.
	var genericSim *UNSSimulator
	var solarSim *SolarSimulator
	if isSolarSignals(signals) {
		solarSim = NewSolarSimulator(signals, c.unsLastMs.Load())
	} else {
		genericSim = NewUNSSimulator(signals, c.unsLastMs.Load())
	}

	// Store for PublishSignal / PublishSignals access.
	c.mu.Lock()
	c.loadedSignals = signals
	c.solarSim = solarSim
	c.mu.Unlock()

	// NBIRTH — Name + Properties.
	ts := sparkplug.NowMs()
	birthMetrics := make([]*sparkplug.Metric, len(signals))
	for i, sig := range signals {
		birthMetrics[i] = buildUNSMetric(SimValue{Signal: sig, Value: 0, Timestamp: ts}, true)
	}
	if err := node.PublishNBirth(client, birthMetrics); err != nil {
		c.log("error", fmt.Sprintf("NBIRTH: %v", err))
		return lastMs(genericSim, solarSim)
	}
	group, edge := groupEdge(signals)
	c.log("info", fmt.Sprintf("NBIRTH published — %d signals on %s/%s", len(signals), group, edge))

	ticker := time.NewTicker(time.Duration(intervalMs) * time.Millisecond)
	defer ticker.Stop()

	var seq int
	for {
		select {
		case <-ctx.Done():
			c.mu.Lock()
			c.loadedSignals = nil
			c.solarSim = nil
			c.mu.Unlock()
			c.log("info", "publisher stopped")
			return lastMs(genericSim, solarSim)
		case <-ticker.C:
			var samples []SimValue
			if solarSim != nil {
				samples = solarSim.Next()
			} else {
				samples = genericSim.Next()
			}

			dataMetrics := make([]*sparkplug.Metric, len(samples))
			for i, sv := range samples {
				dataMetrics[i] = buildUNSMetric(sv, false)
			}
			if err := node.PublishNData(client, dataMetrics); err != nil {
				c.log("error", fmt.Sprintf("NDATA: %v", err))
			}
			seq++

			metrics := make(map[string]float64, len(samples))
			unsPaths := make(map[string]string, len(samples))
			for _, sv := range samples {
				metrics[sv.Signal.MetricName] = sv.Value
				unsPaths[sv.Signal.MetricName] = sv.Signal.UNSPath
			}
			c.hub.Broadcast(WSEvent{Type: EventMetricUpdate, Payload: MetricSnapshot{
				Timestamp: int64(sparkplug.NowMs()),
				Seq:       seq,
				Metrics:   metrics,
				UNSPaths:  unsPaths,
			}})
		}
	}
}

func lastMs(g *UNSSimulator, s *SolarSimulator) uint64 {
	if s != nil {
		return s.LastMs()
	}
	if g != nil {
		return g.LastMs()
	}
	return 0
}

func groupEdge(signals []UNSSignal) (string, string) {
	if len(signals) == 0 {
		return "", ""
	}
	return signals[0].GroupID, signals[0].EdgeNodeID
}

// isSolarSignals reports whether signals were loaded from a solar plant JSON
// (they will have non-empty DeviceID and Properties).
func isSolarSignals(signals []UNSSignal) bool {
	return len(signals) > 0 && signals[0].DeviceID != ""
}

func readFileContent(path string) (string, error) {
	// Try as UNS JSON config first (broker_base + signals_file pointer).
	type unsJSON struct {
		SignalsFile string `json:"signals_file"`
		GroupID     string `json:"group_id"`
		// Solar plant fields — if present, this IS the plant file.
		Devices []struct{} `json:"devices"`
	}
	data, err := readFile(path)
	if err != nil {
		return "", err
	}
	var probe unsJSON
	if jsonErr := jsonUnmarshal([]byte(data), &probe); jsonErr == nil {
		if probe.SignalsFile != "" && len(probe.Devices) == 0 {
			// Legacy: redirect to the signals_file path.
			return readFile(probe.SignalsFile)
		}
	}
	return data, nil
}


// buildUNSMetric constructs a Sparkplug B Metric from a UNS SimValue.
//
// includeNameAndProps = true  → NBIRTH: Name + Properties set (alias assigned by PublishNBirth).
// includeNameAndProps = false → NDATA:  Name set for registry lookup; Properties omitted.
//                               PublishNData will replace Name with Alias on the wire.
func buildUNSMetric(sv SimValue, includeNameAndProps bool) *sparkplug.Metric {
	m := &sparkplug.Metric{
		Name:      sv.Signal.MetricName,
		Timestamp: sv.Timestamp,
		DataType:  sv.Signal.DataType,
	}

	switch sv.Signal.DataType {
	case sparkplug.DataTypeDouble:
		v := sv.Value
		m.DoubleValue = &v
	case sparkplug.DataTypeBoolean:
		b := sv.Value != 0
		m.BoolValue = &b
	case sparkplug.DataTypeUInt32:
		u := uint32(sv.Value)
		m.IntValue = &u
	}

	if !includeNameAndProps {
		return m
	}

	// NBIRTH: build properties from signal metadata.
	// Solar signals carry a full Properties map; UNS-text signals have minimal metadata.
	props := &sparkplug.PropertySet{}

	addProp := func(key, val string) {
		if val == "" {
			return
		}
		v := val
		props.Keys = append(props.Keys, key)
		props.Values = append(props.Values, &sparkplug.PropertyValue{
			Type:        sparkplug.DataTypeString,
			StringValue: &v,
		})
	}

	if len(sv.Signal.Properties) > 0 {
		// Solar mode: use the pre-built properties map (signal_path, device, unit, ioa, …).
		for _, key := range []string{
			"signal_path", "element", "device", "device_type",
			"iec104_type", "unit", "tipo_variable", "tipo_valor",
			"qualifier", "quality", "ioa", "source",
		} {
			addProp(key, sv.Signal.Properties[key])
		}
	} else {
		// UNS-text mode: minimal properties.
		addProp("signal_path", sv.Signal.UNSPath)
		addProp("iec104_type", sv.Signal.IEC104Type)
		addProp("unit", sv.Signal.Unit)
		addProp("source", "SPARKPLUG_B")
	}

	if len(props.Keys) > 0 {
		m.Properties = props
	}
	return m
}

// StopPublisher cancels the active publisher.
func (c *Controller) StopPublisher() {
	c.mu.Lock()
	cancel := c.pubCancel
	c.mu.Unlock()
	if cancel != nil {
		cancel()
	}
}

// RunBenchmark publishes N messages and measures publish timing.
// Runs synchronously; call in a goroutine to avoid blocking the HTTP handler.
func (c *Controller) RunBenchmark(cfg BenchmarkConfig) {
	c.mu.Lock()
	client := c.client
	node := c.node
	c.mu.Unlock()

	if client == nil || !client.IsConnected() {
		c.log("error", "Benchmark: not connected")
		return
	}

	if cfg.Count <= 0 {
		cfg.Count = 100
	}
	if cfg.Concurrency <= 0 {
		cfg.Concurrency = 1
	}

	delay := 10 * time.Millisecond
	if cfg.Interval != "" {
		if d, err := time.ParseDuration(cfg.Interval); err == nil {
			delay = d
		}
	}

	signals := defaultSignalNames()
	durations := make([]float64, 0, cfg.Count)
	var durMu sync.Mutex

	c.log("info", fmt.Sprintf("Benchmark started: %d messages, %d workers, %v interval", cfg.Count, cfg.Concurrency, delay))

	var wg sync.WaitGroup
	msgsPerWorker := cfg.Count / cfg.Concurrency
	extra := cfg.Count % cfg.Concurrency

	startTotal := time.Now()
	for w := 0; w < cfg.Concurrency; w++ {
		wg.Add(1)
		count := msgsPerWorker
		if w == 0 {
			count += extra
		}
		go func(n int) {
			defer wg.Done()
			for i := 0; i < n; i++ {
				start := time.Now()
				if err := node.PublishNData(client, valveDataMetrics(signals)); err != nil {
					c.log("error", fmt.Sprintf("Benchmark publish error: %v", err))
				}
				ms := float64(time.Since(start).Microseconds()) / 1000.0
				durMu.Lock()
				durations = append(durations, ms)
				durMu.Unlock()
				if i < n-1 && delay > 0 {
					time.Sleep(delay)
				}
			}
		}(count)
	}
	wg.Wait()
	totalWall := time.Since(startTotal).Milliseconds()

	if len(durations) == 0 {
		c.log("error", "Benchmark: no results")
		return
	}

	var totalMs, mn, mx float64
	mn = durations[0]
	mx = durations[0]
	for _, d := range durations {
		totalMs += d
		if d < mn {
			mn = d
		}
		if d > mx {
			mx = d
		}
	}
	avg := totalMs / float64(len(durations))

	sorted := make([]float64, len(durations))
	copy(sorted, durations)
	sort.Float64s(sorted)

	getPercentile := func(p float64) float64 {
		idx := int(float64(len(sorted)) * p)
		if idx >= len(sorted) {
			idx = len(sorted) - 1
		}
		return sorted[idx]
	}

	result := BenchmarkResult{
		Count:       len(durations),
		Concurrency: cfg.Concurrency,
		TotalMs:     float64(totalWall),
		MinMs:       mn,
		MaxMs:       mx,
		AvgMs:       avg,
		P50Ms:       getPercentile(0.50),
		P90Ms:       getPercentile(0.90),
		P95Ms:       getPercentile(0.95),
		P99Ms:       getPercentile(0.99),
		MsgsPerSec:  float64(len(durations)) / (float64(totalWall) / 1000.0),
	}
	c.hub.Broadcast(WSEvent{Type: EventBenchmarkDone, Payload: result})
	c.log("info", fmt.Sprintf("Benchmark done — %d msgs, avg %.2fms, p95 %.2fms, p99 %.2fms, %.1f msg/s",
		result.Count, result.AvgMs, result.P95Ms, result.P99Ms, result.MsgsPerSec))
}

// --- valve physics ---

var canonicalSignals = []string{
	"cycle", "step", "position_pct", "pressure_in_bar", "pressure_out_bar",
	"flow_m3h", "valve_sp", "valve_dp",
}

func defaultSignalNames() []string {
	cp := make([]string, len(canonicalSignals))
	copy(cp, canonicalSignals)
	return cp
}

func valveInitMetrics(signals []string) []*sparkplug.Metric {
	ts := sparkplug.NowMs()
	return []*sparkplug.Metric{
		sparkplug.MetricUInt32(signals[0], ts, 0),
		sparkplug.MetricUInt32(signals[1], ts, 0),
		sparkplug.MetricDouble(signals[2], ts, 0),
		sparkplug.MetricDouble(signals[3], ts, 0),
		sparkplug.MetricDouble(signals[4], ts, 0),
		sparkplug.MetricDouble(signals[5], ts, 0),
		sparkplug.MetricBool(signals[6], ts, false),
		sparkplug.MetricUInt32(signals[7], ts, 2),
	}
}

func valveDataMetrics(signals []string) []*sparkplug.Metric {
	ts := sparkplug.NowMs()
	pos := rand.Float64() * 100 //nolint:gosec
	sp, dp := valveStatusBits(pos)
	return []*sparkplug.Metric{
		sparkplug.MetricUInt32(signals[0], ts, 1),
		sparkplug.MetricUInt32(signals[1], ts, 1),
		sparkplug.MetricDouble(signals[2], ts, R2(pos)),
		sparkplug.MetricDouble(signals[3], ts, R2(5.5+rand.Float64()*1.5)), //nolint:gosec
		sparkplug.MetricDouble(signals[4], ts, R2(3.0+rand.Float64()*2.0)), //nolint:gosec
		sparkplug.MetricDouble(signals[5], ts, R2(rand.Float64()*120)),      //nolint:gosec
		sparkplug.MetricBool(signals[6], ts, sp),
		sparkplug.MetricUInt32(signals[7], ts, dp),
	}
}

func randomMetrics(signals []string) map[string]float64 {
	pos := rand.Float64() * 100 //nolint:gosec
	return map[string]float64{
		signals[2]: R2(pos),
		signals[3]: R2(5.5 + rand.Float64()*1.5), //nolint:gosec
		signals[4]: R2(3.0 + rand.Float64()*2.0), //nolint:gosec
		signals[5]: R2(rand.Float64() * 120),      //nolint:gosec
	}
}

func valveStatusBits(posPct float64) (sp bool, dp uint32) {
	switch {
	case posPct >= 90.0:
		return true, 1
	case posPct <= 10.0:
		return false, 2
	default:
		return false, 0
	}
}

func runValveSim(
	ctx context.Context,
	node *sparkplug.Node,
	client mqtt.Client,
	signals []string,
	cycles, steps int,
	interval time.Duration,
	noise float64,
	onMetrics func(MetricSnapshot),
	onLog func(string),
) {
	const (
		pInNominal = 6.0
		pDropMax   = 4.5
		flowMax    = 120.0
	)

	onLog(fmt.Sprintf("Simulation started — %d cycles × %d steps @ %v noise=%.1f%%", cycles, steps, interval, noise*100))
	total := 0
	start := time.Now()

	for c := 1; c <= cycles; c++ {
		for s := 0; s < steps; s++ {
			select {
			case <-ctx.Done():
				onLog(fmt.Sprintf("Simulation cancelled — %d msgs in %v", total, time.Since(start).Round(time.Millisecond)))
				return
			default:
			}

			t := float64(s) / float64(steps-1)
			posNorm := 1 - math.Abs(2*t-1)
			posPct := Clamp(Jitter(posNorm*100, noise*0.3), 0, 100)
			dp := pDropMax * CvRatio(posNorm)
			pIn := Clamp(Jitter(pInNominal, noise), 0, 20)
			pOut := Clamp(Jitter(pIn-dp, noise), 0, 20)
			flow := Clamp(Jitter(flowMax*CvRatio(posNorm)*math.Sqrt(math.Max(0, pIn-pOut)/pDropMax), noise*2), 0, 200)

			sp, dpBits := valveStatusBits(posPct)
			ts := sparkplug.NowMs()

			metrics := []*sparkplug.Metric{
				sparkplug.MetricUInt32(signals[0], ts, uint32(c)),
				sparkplug.MetricUInt32(signals[1], ts, uint32(s+1)),
				sparkplug.MetricDouble(signals[2], ts, R2(posPct)),
				sparkplug.MetricDouble(signals[3], ts, R2(pIn)),
				sparkplug.MetricDouble(signals[4], ts, R2(pOut)),
				sparkplug.MetricDouble(signals[5], ts, R2(flow)),
				sparkplug.MetricBool(signals[6], ts, sp),
				sparkplug.MetricUInt32(signals[7], ts, dpBits),
			}
			if err := node.PublishNData(client, metrics); err != nil {
				onLog(fmt.Sprintf("simulation publish error: %v", err))
			}
			total++

			onMetrics(MetricSnapshot{
				Timestamp: int64(ts),
				Cycle:     c,
				Step:      s + 1,
				Seq:       total,
				Metrics: map[string]float64{
					signals[2]: R2(posPct),
					signals[3]: R2(pIn),
					signals[4]: R2(pOut),
					signals[5]: R2(flow),
				},
			})

			if interval > 0 {
				select {
				case <-ctx.Done():
					return
				case <-time.After(interval):
				}
			}
		}
		onLog(fmt.Sprintf("Cycle %d/%d complete", c, cycles))
	}

	elapsed := time.Since(start)
	onLog(fmt.Sprintf("Simulation complete — %d msgs in %v (%.1f msg/s)", total, elapsed.Round(time.Millisecond), float64(total)/elapsed.Seconds()))
}

func runStressTest(ctx context.Context, node *sparkplug.Node, client mqtt.Client, rate int, onStats func(StressStats)) {
	signals := defaultSignalNames()

	var published int64
	var failureCount int64
	var totalBytes int64
	var windowCount int64

	start := time.Now()
	windowStart := start

	var minDelay time.Duration
	if rate > 0 {
		minDelay = time.Second / time.Duration(rate)
	}

	// Separate goroutine for high-frequency publishing.
	go func() {
		for {
			select {
			case <-ctx.Done():
				return
			default:
				metrics := valveDataMetrics(signals)
				if err := node.PublishNData(client, metrics); err != nil {
					atomic.AddInt64(&failureCount, 1)
				} else {
					atomic.AddInt64(&published, 1)
					atomic.AddInt64(&windowCount, 1)
					atomic.AddInt64(&totalBytes, 100+int64(len(metrics))*30)
				}
				if minDelay > 0 {
					select {
					case <-ctx.Done():
						return
					case <-time.After(minDelay):
					}
				} else {
					runtime.Gosched()
				}
			}
		}
	}()

	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			elapsed := time.Since(start).Seconds()
			pub := atomic.LoadInt64(&published)
			onStats(StressStats{
				Published:    pub,
				FailureCount: atomic.LoadInt64(&failureCount),
				Rate:         float64(pub) / elapsed,
				Elapsed:      elapsed,
				TotalBytes:   atomic.LoadInt64(&totalBytes),
				Running:      false,
			})
			return
		case <-ticker.C:
			winElapsed := time.Since(windowStart).Seconds()
			cnt := atomic.SwapInt64(&windowCount, 0)
			windowStart = time.Now()
			var currentRate float64
			if winElapsed > 0 {
				currentRate = float64(cnt) / winElapsed
			}
			onStats(StressStats{
				Published:    atomic.LoadInt64(&published),
				FailureCount: atomic.LoadInt64(&failureCount),
				Rate:         currentRate,
				Elapsed:      time.Since(start).Seconds(),
				TotalBytes:   atomic.LoadInt64(&totalBytes),
				Running:      true,
			})
		}
	}
}

func R2(v float64) float64       { return math.Round(v*100) / 100 }
func Clamp(v, lo, hi float64) float64 { return math.Max(lo, math.Min(hi, v)) }
func Jitter(v, pct float64) float64   { return v * (1 + (rand.Float64()*2-1)*pct) } //nolint:gosec
func CvRatio(posNorm float64) float64 {
	if posNorm <= 0 {
		return 0
	}
	return math.Pow(50.0, posNorm-1)
}
