package api

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"

	"goMqtt/sparkplug"
)

// UNSSignal represents one SCADA tag — parsed from a UNS text file or a solar plant JSON.
type UNSSignal struct {
	MetricName   string            // full UNS path used as Sparkplug B metric.Name
	UNSPath      string            // same as MetricName (structural path)
	DataType     uint32            // sparkplug.DataTypeDouble | DataTypeBoolean | DataTypeUInt32
	IEC104Type   string            // "M_ME_TF_1" | "M_SP_TB_1" | "M_IT_TB_1"
	GroupID      string            // Sparkplug B group_id  e.g. "EPM_SSFV"
	EdgeNodeID   string            // Sparkplug B edge_node_id e.g. "Sede30"
	DeviceID     string            // Sparkplug B device_id e.g. "INV_1" (empty = node-level)
	Unit         string            // engineering unit e.g. "kW", "A", "°C"
	TipoVariable string            // physical taxonomy e.g. "Corriente AC", "Potencia"
	TipoValor    string            // "Instantaneo" | "Acumulado"
	Qualifier    string            // "MvMoment" | "Status"
	IOA          int               // IEC-104 Information Object Address
	Properties   map[string]string // extra key/value pairs embedded in NBIRTH properties
}

// LoadUNSSignals parses a plain-text UNS signal file (one path per line).
//
// Each line has the form:
//
//	GAS/EPM/<region>/<area>/<node>/.../<qualifier>/<name>
//
// Parsing rules:
//   - Empty lines and lines starting with '#' are ignored.
//   - Lines with fewer than 6 segments return an error.
//   - MetricName = segments[0 : len-1] joined with "/" (full path, qualifier excluded)
//   - Qualifier   = segments[len-1]  → MvMoment→Double/M_ME_TF_1, Status→Boolean/M_SP_TB_1
//   - GroupID     = segments[0] + "_" + segments[1]
//   - EdgeNodeID  = segments[4]
func LoadUNSSignals(path string) ([]UNSSignal, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("uns_loader: open %q: %w", path, err)
	}
	defer f.Close()
	sigs, err := parseUNSSignals(f)
	if err != nil {
		return nil, fmt.Errorf("uns_loader: read %q: %w", path, err)
	}
	if len(sigs) == 0 {
		return nil, fmt.Errorf("uns_loader: no signals found in %q", path)
	}
	return sigs, nil
}

// ParseUNSContent parses UNS signals from an in-memory string (e.g. browser upload).
func ParseUNSContent(content string) ([]UNSSignal, error) {
	sigs, err := parseUNSSignals(strings.NewReader(content))
	if err != nil {
		return nil, fmt.Errorf("uns_loader: parse content: %w", err)
	}
	if len(sigs) == 0 {
		return nil, fmt.Errorf("uns_loader: no signals found in uploaded content")
	}
	return sigs, nil
}

func parseUNSSignals(r io.Reader) ([]UNSSignal, error) {
	var signals []UNSSignal
	lineNo := 0

	scanner := bufio.NewScanner(r)
	for scanner.Scan() {
		lineNo++
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		segs := strings.Split(line, "/")
		if len(segs) < 6 {
			return nil, fmt.Errorf("line %d has %d segments, need ≥ 6: %q",
				lineNo, len(segs), line)
		}

		n := len(segs)
		qualifier := segs[n-1]
		// MetricName = all segments except the trailing qualifier.
		// Format: .../<node>/.../<tag>/<qualifier>  — qualifier is the last element.
		metricName := strings.Join(segs[:n-1], "/")

		var dataType uint32
		var iec104Type string
		switch qualifier {
		case "MvMoment":
			dataType = sparkplug.DataTypeDouble
			iec104Type = "M_ME_TF_1"
		case "Status":
			dataType = sparkplug.DataTypeBoolean
			iec104Type = "M_SP_TB_1"
		default:
			dataType = sparkplug.DataTypeDouble
			iec104Type = "UNKNOWN"
		}

		groupID := segs[0] + "_" + segs[1]
		edgeNodeID := segs[4]

		signals = append(signals, UNSSignal{
			MetricName: metricName,
			UNSPath:    metricName,
			DataType:   dataType,
			IEC104Type: iec104Type,
			GroupID:    groupID,
			EdgeNodeID: edgeNodeID,
		})
	}

	return signals, scanner.Err()
}
