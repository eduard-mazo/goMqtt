package api

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"goMqtt/sparkplug"
)

// SolarPlant is the top-level structure of a solar plant JSON file.
// It fully describes the plant topology: group/node identity and all
// physical devices with their signal catalogs.
type SolarPlant struct {
	GroupID     string        `json:"group_id"`    // e.g. "EPM_SSFV"
	EdgeNodeID  string        `json:"edge_node_id"` // e.g. "Sede30"
	BrokerBase  string        `json:"broker_base"`  // e.g. "EPM/SSFV/EPM/Sede30"
	Description string        `json:"description"`
	Devices     []SolarDevice `json:"devices"`
}

// SolarDevice represents one physical device in the plant.
type SolarDevice struct {
	DeviceID   string        `json:"device_id"`   // e.g. "INV_1", "MED_1", "EST_1"
	Type       string        `json:"type"`        // "Inversor" | "Medidor" | "EstacionMet" | "Frontera"
	NumStrings int           `json:"num_strings"` // DC strings for indexed signals (IDC_x, VDC_x, ...)
	Signals    []SolarSignal `json:"signals"`
}

// SolarSignal is one signal template within a device.
// When Indexed is true the Code must contain "_x" which will be expanded
// to "_1", "_2", ... "_NumStrings".
type SolarSignal struct {
	Code            string `json:"code"`             // e.g. "AP", "IDC_x", "AL_COM"
	Description     string `json:"description"`
	TipoVariable    string `json:"tipo_variable"`    // e.g. "Corriente AC", "Potencia"
	Caracterizacion string `json:"caracterizacion"`  // e.g. "Fase A", "String x"
	Unidad          string `json:"unidad"`           // e.g. "kW", "A", "°C"
	TipoValor       string `json:"tipo_valor"`       // "Instantaneo" | "Acumulado"
	Qualifier       string `json:"qualifier"`        // "MvMoment" | "Status"
	IOA             int    `json:"ioa"`              // base IOA (0 = auto-assign)
	Indexed         bool   `json:"indexed"`          // expand _x suffix per string channel
}

// IsSolarJSON reports whether raw JSON content describes a solar plant
// (has a "devices" key) rather than a legacy UNS path list.
func IsSolarJSON(content string) bool {
	var probe struct {
		Devices []json.RawMessage `json:"devices"`
	}
	return json.Unmarshal([]byte(content), &probe) == nil && len(probe.Devices) > 0
}

// LoadSolarSignals reads a solar plant JSON file and returns UNSSignals.
func LoadSolarSignals(path string) ([]UNSSignal, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("solar_loader: open %q: %w", path, err)
	}
	return ParseSolarContent(string(data))
}

// ParseSolarContent parses solar plant JSON from an in-memory string.
func ParseSolarContent(content string) ([]UNSSignal, error) {
	var plant SolarPlant
	if err := json.Unmarshal([]byte(content), &plant); err != nil {
		return nil, fmt.Errorf("solar_loader: parse: %w", err)
	}
	if plant.BrokerBase == "" {
		return nil, fmt.Errorf("solar_loader: broker_base is required")
	}
	if len(plant.Devices) == 0 {
		return nil, fmt.Errorf("solar_loader: no devices defined")
	}

	var signals []UNSSignal
	autoIOA := 10000

	for _, dev := range plant.Devices {
		numStrings := dev.NumStrings
		if numStrings < 1 {
			numStrings = 1
		}

		for _, sig := range dev.Signals {
			if sig.Indexed && strings.Contains(sig.Code, "_x") {
				for ch := 1; ch <= numStrings; ch++ {
					code := strings.Replace(sig.Code, "_x", fmt.Sprintf("_%d", ch), 1)
					ioa := sig.IOA
					if ioa == 0 {
						ioa = autoIOA
					}
					ioa += (ch - 1) * 10
					signals = append(signals, buildSolarSignal(plant, dev, sig, code, ioa))
				}
				if sig.IOA == 0 {
					autoIOA += numStrings * 10
				}
			} else {
				ioa := sig.IOA
				if ioa == 0 {
					ioa = autoIOA
					autoIOA += 10
				}
				signals = append(signals, buildSolarSignal(plant, dev, sig, sig.Code, ioa))
			}
		}
	}

	if len(signals) == 0 {
		return nil, fmt.Errorf("solar_loader: no signals generated from plant %q", plant.BrokerBase)
	}
	return signals, nil
}

func buildSolarSignal(plant SolarPlant, dev SolarDevice, sig SolarSignal, code string, ioa int) UNSSignal {
	metricName := plant.BrokerBase + "/" + dev.DeviceID + "/" + code

	var dt uint32
	var iec104Type string
	switch sig.Qualifier {
	case "Status":
		dt = sparkplug.DataTypeBoolean
		iec104Type = "M_SP_TB_1"
	default:
		dt = sparkplug.DataTypeDouble
		if sig.TipoValor == "Acumulado" {
			iec104Type = "M_IT_TB_1"
		} else {
			iec104Type = "M_ME_TF_1"
		}
	}

	ioas := fmt.Sprintf("%d", ioa)
	return UNSSignal{
		MetricName:   metricName,
		UNSPath:      metricName,
		DataType:     dt,
		IEC104Type:   iec104Type,
		GroupID:      plant.GroupID,
		EdgeNodeID:   plant.EdgeNodeID,
		DeviceID:     dev.DeviceID,
		Unit:         sig.Unidad,
		TipoVariable: sig.TipoVariable,
		TipoValor:    sig.TipoValor,
		Qualifier:    sig.Qualifier,
		IOA:          ioa,
		Properties: map[string]string{
			"signal_path":   metricName,
			"element":       code,
			"device":        dev.DeviceID,
			"device_type":   dev.Type,
			"iec104_type":   iec104Type,
			"unit":          sig.Unidad,
			"tipo_variable": sig.TipoVariable,
			"tipo_valor":    sig.TipoValor,
			"qualifier":     sig.Qualifier,
			"quality":       "0",
			"ioa":           ioas,
			"source":        "SPARKPLUG_B",
		},
	}
}
