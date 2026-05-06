package main

import (
	"flag"
	"fmt"
	"log"
	"math"
	"math/rand"
	"net/http"
	"strings"
	"time"

	mqtt "github.com/eclipse/paho.mqtt.golang"
	"goMqtt/api"
	"goMqtt/sparkplug"
)

// Canonical signal order for the valve simulation.
var defaultSignals = []string{
	"cycle", "step", "position_pct", "pressure_in_bar", "pressure_out_bar", "flow_m3h",
	"valve_sp", "valve_dp",
}

// valveStatus derives digital status signals from valve position (%).
// SP (Single Point): 1=open, 0=closed/transitioning.
// DP (Double Point): 0=indeterminate(00), 1=open(01), 2=closed(10), 3=indeterminate(11).
// Limit-switch thresholds: ≥90% = open, ≤10% = closed, else mid-travel.
func valveStatus(posPct float64) (sp bool, dp uint32) {
	switch {
	case posPct >= 90.0:
		return true, 1   // 01 open
	case posPct <= 10.0:
		return false, 2  // 10 closed
	default:
		return false, 0  // 00 indeterminate (mid-travel)
	}
}

// --- stats ---

type simStats struct{ min, max, sum float64; n int }

func (s *simStats) record(v float64) {
	if s.n == 0 || v < s.min { s.min = v }
	if s.n == 0 || v > s.max { s.max = v }
	s.sum += v
	s.n++
}
func (s simStats) avg() float64 {
	if s.n == 0 { return 0 }
	return s.sum / float64(s.n)
}

// --- physics ---

func clamp(v, lo, hi float64) float64 { return math.Max(lo, math.Min(hi, v)) }

func jitter(v, pct float64) float64 { return v * (1 + (rand.Float64()*2-1)*pct) }

// Equal-percentage valve Cv ratio: Cv/Cv_max = R^(pos-1), R=50.
func cvRatio(posNorm float64) float64 {
	if posNorm <= 0 { return 0 }
	return math.Pow(50.0, posNorm-1)
}

// --- simulation ---

func runValveSim(node *sparkplug.Node, client mqtt.Client, signals []string, cycles, steps int, interval time.Duration, noise float64) {
	const (
		pInNominal = 6.0
		pDropMax   = 4.5
		flowMax    = 120.0
	)

	nSig := len(signals)
	stats := make([]*simStats, nSig)
	for i := range stats { stats[i] = &simStats{} }

	total := 0
	start := time.Now()
	r2 := func(v float64) float64 { return math.Round(v*100) / 100 }

	fmt.Printf("\n[SIM] valve  group=%s  node=%s  cycles=%d  steps=%d  interval=%v  noise=%.1f%%\n",
		node.GroupID, node.NodeID, cycles, steps, interval, noise*100)
	fmt.Printf("[SIM] topic=%s\n", sparkplug.NodeTopic(node.GroupID, sparkplug.NDATA, node.NodeID))
	fmt.Printf("[SIM] signals=[%s]\n\n", strings.Join(signals, ","))

	// Console header
	colW := 10
	line := dashes(colW*nSig + 3*(nSig-1))
	fmt.Println(line)
	for i, n := range signals {
		if i > 0 { fmt.Print(" | ") }
		fmt.Printf("%-*s", colW, n)
	}
	fmt.Println()
	fmt.Println(line)

	for c := 1; c <= cycles; c++ {
		for s := 0; s < steps; s++ {
			t := float64(s) / float64(steps-1)

			posNorm := 1 - math.Abs(2*t-1)
			posPct  := clamp(jitter(posNorm*100, noise*0.3), 0, 100)

			dp   := pDropMax * cvRatio(posNorm)
			pIn  := clamp(jitter(pInNominal, noise), 0, 20)
			pOut := clamp(jitter(pIn-dp, noise), 0, 20)
			flow := clamp(jitter(flowMax*cvRatio(posNorm)*math.Sqrt(math.Max(0, pIn-pOut)/pDropMax), noise*2), 0, 200)

			valveSP, valveDP := valveStatus(posPct)

			ts := sparkplug.NowMs()
			// Metric names come from signals[] so renaming a flag slot renames
			// the published metric name as well (console label == broker name).
			metrics := []*sparkplug.Metric{
				sparkplug.MetricUInt32(signals[0], ts, uint32(c)),
				sparkplug.MetricUInt32(signals[1], ts, uint32(s+1)),
				sparkplug.MetricDouble(signals[2], ts, r2(posPct)),
				sparkplug.MetricDouble(signals[3], ts, r2(pIn)),
				sparkplug.MetricDouble(signals[4], ts, r2(pOut)),
				sparkplug.MetricDouble(signals[5], ts, r2(flow)),
				sparkplug.MetricBool(signals[6],   ts, valveSP),
				sparkplug.MetricUInt32(signals[7], ts, valveDP),
			}

			node.PublishNData(client, metrics)
			total++

			// Stats (float signals only, skip cycle/step at idx 0,1)
			floatVals := []float64{posPct, pIn, pOut, flow}
			for i, v := range floatVals {
				stats[i+2].record(v)
			}

			// Console row (positional: c, s, posPct, pIn, pOut, flow, sp, dp)
			canonical := []any{c, s + 1, r2(posPct), r2(pIn), r2(pOut), r2(flow), valveSP, valveDP}
			for i := range signals {
				if i > 0 { fmt.Print(" | ") }
				switch x := canonical[i].(type) {
				case int:
					fmt.Printf("%-*d", colW, x)
				case uint32:
					fmt.Printf("%-*d", colW, x)
				case float64:
					fmt.Printf("%-*.2f", colW, x)
				case bool:
					if x {
						fmt.Printf("%-*s", colW, "1")
					} else {
						fmt.Printf("%-*s", colW, "0")
					}
				}
			}
			fmt.Println()

			time.Sleep(interval)
		}
		fmt.Printf("--- cycle %d done ---\n", c)
	}

	elapsed := time.Since(start)
	fmt.Printf("\n[SIM] %d msgs  %v  %.1f msg/s\n\n", total, elapsed.Round(time.Millisecond), float64(total)/elapsed.Seconds())

	fmt.Printf("%-22s  %8s  %8s  %8s\n", "signal", "min", "avg", "max")
	fmt.Println(dashes(52))
	for i, name := range signals {
		if stats[i].n == 0 { continue }
		fmt.Printf("%-22s  %8.2f  %8.2f  %8.2f\n", name, stats[i].min, stats[i].avg(), stats[i].max)
	}
}

// --- helpers ---

func dashes(n int) string {
	b := make([]byte, n)
	for i := range b { b[i] = '-' }
	return string(b)
}

// --- main ---

func main() {
	broker   := flag.String("broker",   "tcp://localhost:1883", "Broker URI")
	clientID := flag.String("client",   "go-mqtt-pub",          "MQTT client ID")
	username := flag.String("user",     "",                      "MQTT username (optional)")
	password := flag.String("pass",     "",                      "MQTT password (optional)")

	// Sparkplug B namespace
	group  := flag.String("group",  "plant-floor", "Sparkplug B group ID")
	nodeID := flag.String("node",   "valve-eon",   "Sparkplug B EoN node ID")

	// Simulation
	sim      := flag.String("sim",      "",                                     "Simulation: valve")
	signalsF := flag.String("signals",  strings.Join(defaultSignals, ","),      "Signal names (comma-separated, positional)")
	interval := flag.Duration("interval", 500*time.Millisecond,                 "Publish interval")
	cycles   := flag.Int("cycles",      3,                                      "Simulation cycles")
	steps    := flag.Int("steps",       20,                                     "Steps per cycle")
	noise    := flag.Float64("noise",   0.02,                                   "Noise 0.0–1.0")

	// Web UI mode
	webMode := flag.Bool("web", false, "Start the web UI HTTP server")
	port    := flag.Int("port", 8080,  "Web UI server port (requires -web)")

	flag.Parse()

	if *webMode {
		runWebServer(*port)
		return
	}

	// Parse signals once here so both NBIRTH and NDATA use the same names.
	signals := strings.Split(*signalsF, ",")
	for i, s := range signals { signals[i] = strings.TrimSpace(s) }
	if len(signals) < 8 {
		log.Fatalf("-signals must have 8 positional entries (got %d): cycle,step,position_pct,pressure_in_bar,pressure_out_bar,flow_m3h,valve_sp,valve_dp\n", len(signals))
	}

	node := sparkplug.NewNode(*group, *nodeID)
	opts := node.NewClientOptions(*broker, *clientID, *username, *password)

	client := mqtt.NewClient(opts)
	if token := client.Connect(); token.Wait() && token.Error() != nil {
		log.Fatalf("connect %s: %v\n", *broker, token.Error())
	}
	defer func() {
		node.PublishNDeath(client)
		client.Disconnect(250)
	}()
	fmt.Printf("Connected to %s  [group=%s  node=%s]\n", *broker, *group, *nodeID)

	// Subscribe to NCMD; on Rebirth re-publish NBIRTH with same signal names.
	rebirthFn := func() {
		log.Println("[NCMD] Rebirth requested — re-publishing NBIRTH")
		node.PublishNBirth(client, valveInitMetrics(signals))
	}
	node.SubscribeNCMD(client, rebirthFn)

	// Publish NBIRTH with initial metric definitions.
	node.PublishNBirth(client, valveInitMetrics(signals))

	switch *sim {
	case "valve":
		runValveSim(node, client, signals, *cycles, *steps, *interval, *noise)

	case "":
		fmt.Println("No -sim specified. NBIRTH published; exiting.")
		time.Sleep(200 * time.Millisecond)

	default:
		log.Fatalf("unknown sim %q — available: valve\n", *sim)
	}
}

// runWebServer starts the HTTP API server with optional embedded frontend.
func runWebServer(port int) {
	hub := api.NewHub()
	ctrl := api.NewController(hub)
	srv := api.NewServer(ctrl, webFS())

	addr := fmt.Sprintf(":%d", port)
	log.Printf("MQTT Forge web UI → http://localhost%s", addr)
	log.Printf("API endpoints at http://localhost%s/api/", addr)
	if err := http.ListenAndServe(addr, srv); err != nil {
		log.Fatalf("web server: %v", err)
	}
}

// valveInitMetrics returns metric definitions for NBIRTH using the caller-supplied
// signal names, so the broker sees the same names as the console labels.
// Initial state: valve closed (position=0, SP=false, DP=2).
func valveInitMetrics(signals []string) []*sparkplug.Metric {
	ts := sparkplug.NowMs()
	return []*sparkplug.Metric{
		sparkplug.MetricUInt32(signals[0], ts, 0),
		sparkplug.MetricUInt32(signals[1], ts, 0),
		sparkplug.MetricDouble(signals[2], ts, 0),
		sparkplug.MetricDouble(signals[3], ts, 0),
		sparkplug.MetricDouble(signals[4], ts, 0),
		sparkplug.MetricDouble(signals[5], ts, 0),
		sparkplug.MetricBool(signals[6],   ts, false), // SP: initial = closed
		sparkplug.MetricUInt32(signals[7], ts, 2),     // DP: initial = closed (10)
	}
}
