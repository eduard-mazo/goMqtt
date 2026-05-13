package api

import (
	"math/rand"
	"strings"
	"sync"
	"time"

	"goMqtt/sparkplug"
)

// SimValue is one sampled metric value produced by UNSSimulator.Next.
type SimValue struct {
	Signal    UNSSignal
	Value     float64 // Boolean signals use 0.0 / 1.0
	Timestamp uint64  // Unix milliseconds
}

// UNSSimulator generates plausible synthetic values for a set of UNS signals.
// DtDouble signals follow a Gaussian random walk; DtBoolean signals toggle
// probabilistically with p = 0.02 per tick.
type UNSSimulator struct {
	signals []UNSSignal
	state   map[string]float64 // MetricName → current value
	lastMs  uint64             // last emitted ms timestamp (monotonic guard)
	mu      sync.Mutex
}

// NewUNSSimulator creates a simulator pre-seeded with initial values.
// startMs seeds the monotonic timestamp guard; pass the LastMs() of a previous
// instance to avoid ts collisions when restarting the publisher at high rates.
//
// Initial values by DataType (keyed on last path segment of MetricName):
//   - DtDouble, element starts with "P"  → 5.0   (pressure-class signals)
//   - DtDouble, element starts with "T"  → 100.0 (temperature-class signals)
//   - DtDouble, other                     → 50.0
//   - DtBoolean                           → 0.0  (closed/off)
func NewUNSSimulator(signals []UNSSignal, startMs uint64) *UNSSimulator {
	state := make(map[string]float64, len(signals))
	for _, sig := range signals {
		switch sig.DataType {
		case sparkplug.DataTypeDouble:
			elem := sig.MetricName[strings.LastIndex(sig.MetricName, "/")+1:]
			switch {
			case strings.HasPrefix(elem, "P"):
				state[sig.MetricName] = 5.0
			case strings.HasPrefix(elem, "T"):
				state[sig.MetricName] = 100.0
			default:
				state[sig.MetricName] = 50.0
			}
		case sparkplug.DataTypeBoolean:
			state[sig.MetricName] = 0.0
		}
	}
	return &UNSSimulator{signals: signals, state: state, lastMs: startMs}
}

// LastMs returns the last emitted ms timestamp. Use this as startMs for the
// next simulator instance to guarantee monotonically increasing timestamps.
func (s *UNSSimulator) LastMs() uint64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.lastMs
}

// Next advances the simulation by one step and returns a sample for every signal.
func (s *UNSSimulator) Next() []SimValue {
	s.mu.Lock()
	defer s.mu.Unlock()

	ts := uint64(time.Now().UnixMilli())
	if ts <= s.lastMs {
		ts = s.lastMs + 1 // strictly increasing to avoid (ts, signal_path) collisions
	}
	s.lastMs = ts
	out := make([]SimValue, len(s.signals))

	for i, sig := range s.signals {
		switch sig.DataType {
		case sparkplug.DataTypeDouble:
			s.state[sig.MetricName] += rand.NormFloat64() * 0.5 //nolint:gosec
		case sparkplug.DataTypeBoolean:
			if rand.Float64() < 0.02 { //nolint:gosec
				if s.state[sig.MetricName] == 0 {
					s.state[sig.MetricName] = 1
				} else {
					s.state[sig.MetricName] = 0
				}
			}
		}
		out[i] = SimValue{Signal: sig, Value: s.state[sig.MetricName], Timestamp: ts}
	}
	return out
}
