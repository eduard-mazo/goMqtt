package api

import (
	"context"
	"fmt"
	"math"
	"math/rand"
	"runtime"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	mqtt "github.com/eclipse/paho.mqtt.golang"
	"goMqtt/sparkplug"
)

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

// StartPublisher starts continuous NDATA publishing at the given interval.
func (c *Controller) StartPublisher(interval time.Duration) error {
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
