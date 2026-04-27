package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"math"
	"math/rand"
	"strings"
	"time"

	mqtt "github.com/eclipse/paho.mqtt.golang"
)

// Canonical signal order for the valve simulation.
// -signals maps user-supplied names onto these positions.
//
//	[0]=cycle [1]=step [2]=position_pct [3]=pressure_in_bar [4]=pressure_out_bar [5]=flow_m3h
var defaultSignals = []string{
	"cycle", "step", "position_pct", "pressure_in_bar", "pressure_out_bar", "flow_m3h",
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

// Equal-percentage valve Cv ratio: Cv/Cv_max = R^(pos-1), R=50
func cvRatio(posNorm float64) float64 {
	if posNorm <= 0 { return 0 }
	return math.Pow(50.0, posNorm-1)
}

// --- ordered JSON builder ---
// Preserves insertion order: ts first, then signals in slice order.
func buildPayload(ts string, names []string, vals []any) string {
	var b strings.Builder
	b.WriteString(`{"ts":`)
	tsJSON, _ := json.Marshal(ts)
	b.Write(tsJSON)
	for i, name := range names {
		if i >= len(vals) { break }
		b.WriteString(`,"`)
		b.WriteString(name)
		b.WriteString(`":`)
		v, _ := json.Marshal(vals[i])
		b.Write(v)
	}
	b.WriteString(`}`)
	return b.String()
}

// --- simulation ---

func runValveSim(client mqtt.Client, topic string, qos byte, signals []string, cycles, steps int, interval time.Duration, noise float64) {
	const (
		pInNominal = 6.0   // bar
		pDropMax   = 4.5   // bar at full open
		flowMax    = 120.0 // m3/h
	)

	nSig := len(signals)
	stats := make([]*simStats, nSig)
	for i := range stats { stats[i] = &simStats{} }

	total := 0
	start := time.Now()
	r2 := func(v float64) float64 { return math.Round(v*100) / 100 }

	fmt.Printf("\n[SIM] valve  topic=%s  cycles=%d  steps=%d  interval=%v  noise=%.1f%%\n",
		topic, cycles, steps, interval, noise*100)
	fmt.Printf("[SIM] signals=[%s]\n\n", strings.Join(signals, ","))

	// Console header from signal names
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

			// Triangle wave 0→100→0
			posNorm := 1 - math.Abs(2*t-1)
			posPct  := clamp(jitter(posNorm*100, noise*0.3), 0, 100)

			dp   := pDropMax * cvRatio(posNorm)
			pIn  := clamp(jitter(pInNominal, noise), 0, 20)
			pOut := clamp(jitter(pIn-dp, noise), 0, 20)
			flow := clamp(jitter(flowMax*cvRatio(posNorm)*math.Sqrt(math.Max(0, pIn-pOut)/pDropMax), noise*2), 0, 200)

			// Canonical values in signal order
			canonical := []any{c, s + 1, r2(posPct), r2(pIn), r2(pOut), r2(flow)}

			// Build vals slice aligned to user signal names (positional mapping)
			vals := make([]any, nSig)
			for i := range signals {
				if i < len(canonical) {
					vals[i] = canonical[i]
				}
			}

			// Record stats (skip int slots cycle/step at idx 0,1)
			for i, v := range vals {
				if f, ok := v.(float64); ok {
					stats[i].record(f)
				}
			}

			ts := time.Now().UTC().Format(time.RFC3339Nano)
			payload := buildPayload(ts, signals, vals)
			publish(client, topic, payload, qos)
			total++

			// Console row
			for i, v := range vals {
				if i > 0 { fmt.Print(" | ") }
				switch x := v.(type) {
				case int:
					fmt.Printf("%-*d", colW, x)
				case float64:
					fmt.Printf("%-*.2f", colW, x)
				}
			}
			fmt.Println()

			time.Sleep(interval)
		}
		fmt.Printf("--- cycle %d done ---\n", c)
	}

	elapsed := time.Since(start)
	fmt.Printf("\n[SIM] %d msgs  %v  %.1f msg/s\n\n", total, elapsed.Round(time.Millisecond), float64(total)/elapsed.Seconds())

	// Stats for float signals only
	fmt.Printf("%-22s  %8s  %8s  %8s\n", "signal", "min", "avg", "max")
	fmt.Println(dashes(52))
	for i, name := range signals {
		if stats[i].n == 0 { continue }
		fmt.Printf("%-22s  %8.2f  %8.2f  %8.2f\n", name, stats[i].min, stats[i].avg(), stats[i].max)
	}
}

// --- helpers ---

func publish(client mqtt.Client, topic, payload string, qos byte) {
	token := client.Publish(topic, qos, false, payload)
	token.Wait()
	if token.Error() != nil {
		log.Printf("publish %s: %v", topic, token.Error())
	}
}

func dashes(n int) string {
	b := make([]byte, n)
	for i := range b { b[i] = '-' }
	return string(b)
}

// --- main ---

func main() {
	broker   := flag.String("broker",   "tcp://localhost:1883",    "Broker URI")
	clientID := flag.String("client",   "go-mqtt-pub",             "Client ID")
	username := flag.String("user",     "",                        "MQTT username (optional)")
	password := flag.String("pass",     "",                        "MQTT password (optional)")
	qos      := flag.Int("qos",         0,                         "QoS 0/1/2")

	// single publish
	topic   := flag.String("topic",    "test/topic",              "Topic")
	payload := flag.String("msg",      `{"value": 42}`,           "Payload (single publish)")

	// simulation
	sim      := flag.String("sim",      "",                        "Simulation: valve")
	signalsF := flag.String("signals",  strings.Join(defaultSignals, ","), "Signal names (comma-separated, positional)")
	interval := flag.Duration("interval", 500*time.Millisecond,   "Publish interval")
	cycles   := flag.Int("cycles",      3,                        "Simulation cycles")
	steps    := flag.Int("steps",       20,                       "Steps per cycle")
	noise    := flag.Float64("noise",   0.02,                     "Noise 0.0–1.0")

	flag.Parse()

	opts := mqtt.NewClientOptions().
		AddBroker(*broker).
		SetClientID(*clientID).
		SetConnectTimeout(5 * time.Second)
	if *username != "" {
		opts.SetUsername(*username)
		opts.SetPassword(*password)
	}

	client := mqtt.NewClient(opts)
	if token := client.Connect(); token.Wait() && token.Error() != nil {
		log.Fatalf("connect %s: %v\n", *broker, token.Error())
	}
	defer client.Disconnect(250)
	fmt.Printf("Connected to %s\n", *broker)

	switch *sim {
	case "valve":
		signals := strings.Split(*signalsF, ",")
		for i, s := range signals { signals[i] = strings.TrimSpace(s) }
		runValveSim(client, *topic, byte(*qos), signals, *cycles, *steps, *interval, *noise)

	case "":
		fmt.Printf("Publishing [%s]: %s\n", *topic, *payload)
		token := client.Publish(*topic, byte(*qos), false, *payload)
		token.Wait()
		if token.Error() != nil {
			log.Fatalf("publish: %v\n", token.Error())
		}
		fmt.Println("Published.")
		time.Sleep(200 * time.Millisecond)

	default:
		log.Fatalf("unknown sim %q — available: valve\n", *sim)
	}
}
