package sparkplug

import (
	"testing"
)

func TestPayloadMarshalUnmarshal(t *testing.T) {
	ts := uint64(123456789)
	seq := uint64(42)
	uuid := "test-uuid"

	p1 := &Payload{
		Timestamp: ts,
		Seq:       seq,
		UUID:      uuid,
		Metrics: []*Metric{
			MetricUInt32("m1", ts, 100),
			MetricDouble("m2", ts, 123.456),
			MetricBool("m3", ts, true),
			MetricString("m4", ts, "hello"),
		},
	}

	data := p1.Marshal()
	if len(data) == 0 {
		t.Fatal("marshaled data is empty")
	}

	p2 := &Payload{}
	if err := p2.Unmarshal(data); err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}

	if p2.Timestamp != p1.Timestamp {
		t.Errorf("timestamp mismatch: got %d, want %d", p2.Timestamp, p1.Timestamp)
	}
	if p2.Seq != p1.Seq {
		t.Errorf("seq mismatch: got %d, want %d", p2.Seq, p1.Seq)
	}
	if p2.UUID != p1.UUID {
		t.Errorf("uuid mismatch: got %s, want %s", p2.UUID, p1.UUID)
	}
	if len(p2.Metrics) != len(p1.Metrics) {
		t.Errorf("metrics count mismatch: got %d, want %d", len(p2.Metrics), len(p1.Metrics))
	}

	for i, m1 := range p1.Metrics {
		m2 := p2.Metrics[i]
		if m2.Name != m1.Name {
			t.Errorf("metric %d name mismatch: got %s, want %s", i, m2.Name, m1.Name)
		}
		if m2.DataType != m1.DataType {
			t.Errorf("metric %d datatype mismatch: got %d, want %d", i, m2.DataType, m1.DataType)
		}
	}
}

func TestMetricAliasing(t *testing.T) {
	reg := NewRegistry()
	reg.Register("test-metric", 1)

	m1 := MetricUInt32("test-metric", NowMs(), 100)
	
	// Simulation of PublishNData logic
	if alias, ok := reg.GetAlias(m1.Name); ok {
		m1.Alias = alias
		m1.Name = ""
	}

	data := m1.marshal()
	
	m2 := &Metric{}
	if err := m2.unmarshal(data); err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}

	if m2.Alias != 1 {
		t.Errorf("alias mismatch: got %d, want 1", m2.Alias)
	}
	if m2.Name != "" {
		t.Errorf("name should be empty when aliased, got %s", m2.Name)
	}

	// Recovery from registry
	if name, ok := reg.GetName(m2.Alias); ok {
		m2.Name = name
	}

	if m2.Name != "test-metric" {
		t.Errorf("failed to recover name: got %s, want test-metric", m2.Name)
	}
}

func TestDataSet(t *testing.T) {
	ts := NowMs()
	ds := &DataSet{
		NumOfColumns: 2,
		Columns:      []string{"col1", "col2"},
		Types:        []uint32{DataTypeUInt32, DataTypeString},
		Rows: []*Row{
			{
				Elements: []*DataSetValue{
					{IntValue: uint32Ptr(1)},
					{StringValue: stringPtr("row1")},
				},
			},
		},
	}

	m1 := &Metric{
		Name:         "dataset-metric",
		Timestamp:    ts,
		DataType:     DataTypeDataSet,
		DataSetValue: ds,
	}

	data := m1.marshal()
	m2 := &Metric{}
	if err := m2.unmarshal(data); err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}

	if m2.DataSetValue == nil {
		t.Fatal("DataSetValue is nil")
	}
	if m2.DataSetValue.NumOfColumns != 2 {
		t.Errorf("NumOfColumns mismatch: got %d", m2.DataSetValue.NumOfColumns)
	}
	if len(m2.DataSetValue.Rows) != 1 {
		t.Errorf("Rows count mismatch: got %d", len(m2.DataSetValue.Rows))
	}
}

func uint32Ptr(v uint32) *uint32 { return &v }
func stringPtr(v string) *string { return &v }
