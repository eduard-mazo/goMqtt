package api

import (
	"math"
	"math/rand"
	"strings"
	"sync"
	"time"

	"goMqtt/sparkplug"
)

// SolarSimulator generates physically plausible synthetic values for solar plant signals.
// It is aware of signal semantics (code prefix + unit) so values stay in realistic ranges.
type SolarSimulator struct {
	signals []UNSSignal
	state   map[string]float64 // MetricName → current value
	lastMs  uint64
	mu      sync.Mutex

	// simulated "time of day" to give solar radiation a diurnal curve
	tickCount uint64
}

// NewSolarSimulator builds a simulator with physically reasonable initial values.
func NewSolarSimulator(signals []UNSSignal, startMs uint64) *SolarSimulator {
	state := make(map[string]float64, len(signals))
	for _, sig := range signals {
		state[sig.MetricName] = solarInitialValue(sig)
	}
	return &SolarSimulator{
		signals: signals,
		state:   state,
		lastMs:  startMs,
	}
}

// LastMs returns the last emitted timestamp. Seed the next simulator with this
// to guarantee strictly increasing timestamps across restarts.
func (s *SolarSimulator) LastMs() uint64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.lastMs
}

// Signals returns the full signal list (read-only view for the UI).
func (s *SolarSimulator) Signals() []UNSSignal {
	return s.signals
}

// Next advances one simulation step and returns a sample for every signal.
func (s *SolarSimulator) Next() []SimValue {
	s.mu.Lock()
	defer s.mu.Unlock()

	ts := uint64(time.Now().UnixMilli())
	if ts <= s.lastMs {
		ts = s.lastMs + 1
	}
	s.lastMs = ts
	s.tickCount++

	// diurnal factor: sine wave 0→1→0 over 1440 ticks (≈ 24h at 1 tick/minute)
	phase := float64(s.tickCount%1440) / 1440.0
	solar := math.Max(0, math.Sin(math.Pi*phase))

	out := make([]SimValue, len(s.signals))
	for i, sig := range s.signals {
		s.state[sig.MetricName] = solarNextValue(sig, s.state[sig.MetricName], solar)
		out[i] = SimValue{Signal: sig, Value: s.state[sig.MetricName], Timestamp: ts}
	}
	return out
}

// NextSelected advances one step and returns samples only for the named signals.
func (s *SolarSimulator) NextSelected(names map[string]struct{}) []SimValue {
	s.mu.Lock()
	defer s.mu.Unlock()

	ts := uint64(time.Now().UnixMilli())
	if ts <= s.lastMs {
		ts = s.lastMs + 1
	}
	s.lastMs = ts

	phase := float64(s.tickCount%1440) / 1440.0
	solar := math.Max(0, math.Sin(math.Pi*phase))

	var out []SimValue
	for _, sig := range s.signals {
		if _, ok := names[sig.MetricName]; !ok {
			continue
		}
		s.state[sig.MetricName] = solarNextValue(sig, s.state[sig.MetricName], solar)
		out = append(out, SimValue{Signal: sig, Value: s.state[sig.MetricName], Timestamp: ts})
	}
	return out
}

// SetValue overrides the current simulated value for a named metric.
// Used when publishing an explicit value via the API.
func (s *SolarSimulator) SetValue(metricName string, value float64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.state[metricName] = value
}

// --- helpers ---

func solarInitialValue(sig UNSSignal) float64 {
	switch sig.DataType {
	case sparkplug.DataTypeBoolean:
		return 0
	case sparkplug.DataTypeUInt32:
		return 0
	}
	code := lastSegment(sig.MetricName)
	switch {
	// Potencias
	case code == "AP" || code == "IP":
		return 15.0 // kW
	case code == "RP":
		return 2.0 // kVar
	case code == "SP":
		return 15.5 // kVA
	case code == "FP" || strings.HasPrefix(code, "FP_"):
		return 0.96
	// Corrientes AC
	case code == "IA" || code == "IB" || code == "IC" ||
		strings.HasPrefix(code, "AP_") || strings.HasPrefix(code, "RP_") || strings.HasPrefix(code, "SP_"):
		if sig.Unit == "A" {
			return 8.0
		}
		return 580.0 // potencia por fase en kW
	// Tensiones AC
	case code == "UAB" || code == "UBC" || code == "UCA":
		return 490.0 // V línea
	case code == "UA" || code == "UB" || code == "UC":
		return 228.0 // V fase
	// Proceso
	case code == "EF":
		return 0.93
	case code == "FR":
		return 60.0 // Hz
	// Temperatura e irradiancia
	case code == "T" || code == "TA":
		return 25.0 // °C
	case code == "TP":
		return 35.0 // °C
	case code == "RD":
		return 500.0 // W/m²
	case code == "IR":
		return 0.0 // MΩ
	// DC strings
	case strings.HasPrefix(code, "IDC"):
		return 5.0 // A
	case strings.HasPrefix(code, "VDC"):
		return 545.0 // V
	// Energías acumuladas
	case code == "ET" || code == "API" || code == "AN" || code == "QPZ" || code == "QN":
		return 100000.0
	default:
		return 0.0
	}
}

func solarNextValue(sig UNSSignal, current, solar float64) float64 {
	if sig.DataType == sparkplug.DataTypeBoolean {
		if rand.Float64() < 0.005 { //nolint:gosec
			if current == 0 {
				return 1
			}
			return 0
		}
		return current
	}
	if sig.DataType == sparkplug.DataTypeUInt32 {
		if rand.Float64() < 0.01 { //nolint:gosec
			return float64(rand.Intn(8)) //nolint:gosec
		}
		return current
	}

	code := lastSegment(sig.MetricName)
	switch {
	case sig.TipoValor == "Acumulado":
		// Counters grow proportionally to solar irradiance
		rate := 0.5 * solar
		return R2(current + rate + rand.NormFloat64()*0.01) //nolint:gosec

	case code == "RD":
		target := solar * 950
		return R2(clampSolar(current+rand.NormFloat64()*10+0.1*(target-current), 0, 1100)) //nolint:gosec
	case code == "TA":
		return R2(clampSolar(current+rand.NormFloat64()*0.3, 10, 45)) //nolint:gosec
	case code == "TP":
		return R2(clampSolar(current+rand.NormFloat64()*0.5, 15, 75)) //nolint:gosec
	case code == "T":
		return R2(clampSolar(current+rand.NormFloat64()*0.4, 20, 65)) //nolint:gosec

	case code == "AP" || code == "IP":
		target := solar * 28.0
		next := current + 0.2*(target-current) + rand.NormFloat64()*0.3 //nolint:gosec
		return R2(clampSolar(next, 0, 32))

	case strings.HasPrefix(code, "IDC"):
		target := solar * 7.5
		next := current + 0.15*(target-current) + rand.NormFloat64()*0.1 //nolint:gosec
		return R2(clampSolar(next, 0, 10))

	case strings.HasPrefix(code, "VDC"):
		return R2(clampSolar(current+rand.NormFloat64()*2, 480, 600)) //nolint:gosec

	case code == "IA" || code == "IB" || code == "IC":
		if sig.Unit == "A" {
			target := solar * 14.0
			next := current + 0.15*(target-current) + rand.NormFloat64()*0.2 //nolint:gosec
			return R2(clampSolar(next, 0, 16))
		}
		// potencia por fase
		target := solar * 550
		return R2(clampSolar(current+rand.NormFloat64()*5+0.1*(target-current), 0, 650)) //nolint:gosec

	case code == "UAB" || code == "UBC" || code == "UCA":
		return R2(clampSolar(current+rand.NormFloat64()*1.5, 460, 520)) //nolint:gosec
	case code == "UA" || code == "UB" || code == "UC":
		return R2(clampSolar(current+rand.NormFloat64()*1.0, 210, 245)) //nolint:gosec

	case code == "FR":
		return R2(clampSolar(current+rand.NormFloat64()*0.05, 59.5, 60.5)) //nolint:gosec
	case code == "EF":
		return R2(clampSolar(current+rand.NormFloat64()*0.003, 0.88, 0.99)) //nolint:gosec

	default:
		return R2(current + rand.NormFloat64()*0.5) //nolint:gosec
	}
}

func lastSegment(path string) string {
	idx := strings.LastIndex(path, "/")
	if idx < 0 {
		return path
	}
	return path[idx+1:]
}

func clampSolar(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}
