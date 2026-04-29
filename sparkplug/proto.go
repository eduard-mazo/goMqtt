package sparkplug

import (
	"encoding/binary"
	"math"
)

// Protobuf wire types.
const (
	wireVarint    = 0
	wire64bit     = 1
	wireLenDelim  = 2
	wire32bit     = 5
)

// Payload mirrors the Sparkplug B proto2 Payload message (Appendix 1).
type Payload struct {
	Timestamp uint64
	Metrics   []*Metric
	Seq       uint64
	UUID      string
}

// Metric mirrors the Sparkplug B proto2 Metric message.
type Metric struct {
	Name      string
	Alias     uint64
	Timestamp uint64
	DataType  uint32

	IsHistorical bool
	IsTransient  bool
	IsNull       bool

	// oneof value — set exactly one.
	IntValue    *uint32
	LongValue   *uint64
	FloatValue  *float32
	DoubleValue *float64
	BoolValue   *bool
	StringValue *string
	BytesValue  []byte
}

// Marshal encodes a Payload to Sparkplug B protobuf binary.
func (p *Payload) Marshal() []byte {
	var b []byte

	if p.Timestamp != 0 {
		b = appendTag(b, 1, wireVarint)
		b = appendVarint(b, p.Timestamp)
	}

	for _, m := range p.Metrics {
		enc := m.marshal()
		b = appendTag(b, 2, wireLenDelim)
		b = appendVarint(b, uint64(len(enc)))
		b = append(b, enc...)
	}

	if p.Seq != 0 {
		b = appendTag(b, 3, wireVarint)
		b = appendVarint(b, p.Seq)
	}

	if p.UUID != "" {
		b = appendTag(b, 4, wireLenDelim)
		b = appendVarint(b, uint64(len(p.UUID)))
		b = append(b, []byte(p.UUID)...)
	}

	return b
}

func (m *Metric) marshal() []byte {
	var b []byte

	if m.Name != "" {
		b = appendTag(b, 1, wireLenDelim)
		b = appendVarint(b, uint64(len(m.Name)))
		b = append(b, []byte(m.Name)...)
	}

	if m.Alias != 0 {
		b = appendTag(b, 2, wireVarint)
		b = appendVarint(b, m.Alias)
	}

	if m.Timestamp != 0 {
		b = appendTag(b, 3, wireVarint)
		b = appendVarint(b, m.Timestamp)
	}

	if m.DataType != 0 {
		b = appendTag(b, 4, wireVarint)
		b = appendVarint(b, uint64(m.DataType))
	}

	if m.IsHistorical {
		b = appendTag(b, 5, wireVarint)
		b = appendVarint(b, 1)
	}

	if m.IsTransient {
		b = appendTag(b, 6, wireVarint)
		b = appendVarint(b, 1)
	}

	if m.IsNull {
		b = appendTag(b, 7, wireVarint)
		b = appendVarint(b, 1)
	}

	// oneof value — fields 10-16.
	switch {
	case m.IntValue != nil:
		b = appendTag(b, 10, wireVarint)
		b = appendVarint(b, uint64(*m.IntValue))

	case m.LongValue != nil:
		b = appendTag(b, 11, wireVarint)
		b = appendVarint(b, *m.LongValue)

	case m.FloatValue != nil:
		b = appendTag(b, 12, wire32bit)
		var buf [4]byte
		binary.LittleEndian.PutUint32(buf[:], math.Float32bits(*m.FloatValue))
		b = append(b, buf[:]...)

	case m.DoubleValue != nil:
		b = appendTag(b, 13, wire64bit)
		var buf [8]byte
		binary.LittleEndian.PutUint64(buf[:], math.Float64bits(*m.DoubleValue))
		b = append(b, buf[:]...)

	case m.BoolValue != nil:
		b = appendTag(b, 14, wireVarint)
		if *m.BoolValue {
			b = appendVarint(b, 1)
		} else {
			b = appendVarint(b, 0)
		}

	case m.StringValue != nil:
		b = appendTag(b, 15, wireLenDelim)
		b = appendVarint(b, uint64(len(*m.StringValue)))
		b = append(b, []byte(*m.StringValue)...)

	case m.BytesValue != nil:
		b = appendTag(b, 16, wireLenDelim)
		b = appendVarint(b, uint64(len(m.BytesValue)))
		b = append(b, m.BytesValue...)
	}

	return b
}

func appendTag(b []byte, fieldNum, wireType int) []byte {
	return appendVarint(b, uint64(fieldNum<<3|wireType))
}

func appendVarint(b []byte, v uint64) []byte {
	for v >= 0x80 {
		b = append(b, byte(v)|0x80)
		v >>= 7
	}
	return append(b, byte(v))
}

// --- Metric constructors ---

func MetricUInt32(name string, ts uint64, v uint32) *Metric {
	val := v
	return &Metric{Name: name, Timestamp: ts, DataType: DataTypeUInt32, IntValue: &val}
}

func MetricUInt64(name string, ts uint64, v uint64) *Metric {
	val := v
	return &Metric{Name: name, Timestamp: ts, DataType: DataTypeUInt64, LongValue: &val}
}

func MetricDouble(name string, ts uint64, v float64) *Metric {
	val := v
	return &Metric{Name: name, Timestamp: ts, DataType: DataTypeDouble, DoubleValue: &val}
}

func MetricBool(name string, ts uint64, v bool) *Metric {
	val := v
	return &Metric{Name: name, Timestamp: ts, DataType: DataTypeBoolean, BoolValue: &val}
}

func MetricString(name string, ts uint64, v string) *Metric {
	val := v
	return &Metric{Name: name, Timestamp: ts, DataType: DataTypeString, StringValue: &val}
}
