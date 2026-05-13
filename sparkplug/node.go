package sparkplug

import (
	"log"
	"sync"
	"time"

	mqtt "github.com/eclipse/paho.mqtt.golang"
)

// Node represents a Sparkplug B Edge of Network (EoN) node.
type Node struct {
	GroupID string
	NodeID  string

	mu    sync.Mutex
	bdSeq uint64 // increments each CONNECT; wraps 255→0
	seq   uint64 // 0 in NBIRTH, +1 per message; wraps 255→0

	registry *Registry
}

// NewNode constructs an EoN node for the given group and node identifiers.
func NewNode(groupID, nodeID string) *Node {
	return &Node{
		GroupID:  groupID,
		NodeID:   nodeID,
		registry: NewRegistry(),
	}
}

// NowMs returns the current time as Unix epoch milliseconds (Sparkplug B timestamp unit).
func NowMs() uint64 {
	return uint64(time.Now().UnixMilli())
}

// NewClientOptions builds paho ClientOptions with a binary NDEATH will message.
func (n *Node) NewClientOptions(broker, clientID, username, password string) *mqtt.ClientOptions {
	n.mu.Lock()
	currentBdSeq := n.bdSeq
	n.mu.Unlock()

	deathPayload := n.buildNDEATHPayloadWith(currentBdSeq)
	deathTopic := NodeTopic(n.GroupID, NDEATH, n.NodeID)

	opts := mqtt.NewClientOptions().
		AddBroker(broker).
		SetClientID(clientID).
		SetConnectTimeout(5 * time.Second).
		SetAutoReconnect(false)

	if username != "" {
		opts.SetUsername(username)
		opts.SetPassword(password)
	}

	opts.SetBinaryWill(deathTopic, deathPayload, 1, false)
	return opts
}

// PublishNBirth publishes the NBIRTH message and resets sequence and registry.
func (n *Node) PublishNBirth(client mqtt.Client, metrics []*Metric) error {
	n.mu.Lock()
	currentBdSeq := n.bdSeq
	n.seq = 0
	n.registry.Clear()
	n.mu.Unlock()

	ts := NowMs()
	bdSeqMetric := MetricUInt64("bdSeq", ts, currentBdSeq)
	
	all := make([]*Metric, 0, 1+len(metrics))
	all = append(all, bdSeqMetric)
	all = append(all, metrics...)

	// Assign aliases in NBIRTH
	for i, m := range all {
		alias := uint64(i)
		m.Alias = alias
		n.registry.Register(m.Name, alias)
	}

	p := &Payload{Timestamp: ts, Seq: 0, Metrics: all}
	topic := NodeTopic(n.GroupID, NBIRTH, n.NodeID)
	err := n.publishBinary(client, topic, p.Marshal(), 0)
	if err != nil {
		return err
	}

	n.mu.Lock()
	n.bdSeq = (n.bdSeq + 1) % 256
	n.mu.Unlock()
	return nil
}

// PublishNData publishes an NDATA message using metric aliases.
func (n *Node) PublishNData(client mqtt.Client, metrics []*Metric) error {
	seq := n.nextSeq()
	ts := NowMs()

	for _, m := range metrics {
		if alias, ok := n.registry.GetAlias(m.Name); ok {
			m.Alias = alias
			m.Name = "" // Omit name when using alias
		}
	}

	p := &Payload{Timestamp: ts, Seq: seq, Metrics: metrics}
	topic := NodeTopic(n.GroupID, NDATA, n.NodeID)
	return n.publishBinary(client, topic, p.Marshal(), 0)
}

// PublishNDataSelected publishes NDATA for a subset of metrics identified by name.
// Metrics not present in the registry are silently skipped.
func (n *Node) PublishNDataSelected(client mqtt.Client, metrics []*Metric) error {
	seq := n.nextSeq()
	ts := NowMs()

	var selected []*Metric
	for _, m := range metrics {
		if alias, ok := n.registry.GetAlias(m.Name); ok {
			m.Alias = alias
			m.Name = ""
			selected = append(selected, m)
		}
	}
	if len(selected) == 0 {
		return nil
	}

	p := &Payload{Timestamp: ts, Seq: seq, Metrics: selected}
	topic := NodeTopic(n.GroupID, NDATA, n.NodeID)
	return n.publishBinary(client, topic, p.Marshal(), 0)
}

// PublishNDeath publishes an explicit graceful NDEATH.
func (n *Node) PublishNDeath(client mqtt.Client) error {
	n.mu.Lock()
	currentBdSeq := n.bdSeq
	n.mu.Unlock()

	payload := n.buildNDEATHPayloadWith(currentBdSeq)
	topic := NodeTopic(n.GroupID, NDEATH, n.NodeID)
	return n.publishBinary(client, topic, payload, 1)
}

// PublishDBirth publishes a DBIRTH message for a child device.
func (n *Node) PublishDBirth(client mqtt.Client, deviceID string, metrics []*Metric) error {
	seq := n.nextSeq()
	ts := NowMs()

	// In a real implementation, we might want a separate registry per device.
	// For simplicity, we use the node's registry but prefix names or manage separately.
	// Here we'll just assign aliases and not worry about collisions with node metrics
	// if the names are unique across the node.
	for i, m := range metrics {
		alias := uint64(len(metrics) + i + 100) // Simple offset to avoid collision for this demo
		m.Alias = alias
		n.registry.Register(deviceID+"/"+m.Name, alias)
	}

	p := &Payload{Timestamp: ts, Seq: seq, Metrics: metrics}
	topic := DeviceTopic(n.GroupID, DBIRTH, n.NodeID, deviceID)
	return n.publishBinary(client, topic, p.Marshal(), 0)
}

// PublishDData publishes a DDATA message for a child device.
func (n *Node) PublishDData(client mqtt.Client, deviceID string, metrics []*Metric) error {
	seq := n.nextSeq()
	ts := NowMs()

	for _, m := range metrics {
		if alias, ok := n.registry.GetAlias(deviceID + "/" + m.Name); ok {
			m.Alias = alias
			m.Name = ""
		}
	}

	p := &Payload{Timestamp: ts, Seq: seq, Metrics: metrics}
	topic := DeviceTopic(n.GroupID, DDATA, n.NodeID, deviceID)
	return n.publishBinary(client, topic, p.Marshal(), 0)
}

// PublishDDeath publishes a DDEATH message for a child device.
func (n *Node) PublishDDeath(client mqtt.Client, deviceID string) error {
	seq := n.nextSeq()
	ts := NowMs()
	p := &Payload{Timestamp: ts, Seq: seq}
	topic := DeviceTopic(n.GroupID, DDEATH, n.NodeID, deviceID)
	return n.publishBinary(client, topic, p.Marshal(), 0)
}

// SubscribeNCMD subscribes to node commands and handles Rebirth requests.
func (n *Node) SubscribeNCMD(client mqtt.Client, onRebirth func()) {
	topic := NodeTopic(n.GroupID, NCMD, n.NodeID)
	token := client.Subscribe(topic, 1, func(_ mqtt.Client, msg mqtt.Message) {
		p := &Payload{}
		if err := p.Unmarshal(msg.Payload()); err != nil {
			log.Printf("[NCMD] failed to unmarshal: %v", err)
			return
		}
		
		for _, m := range p.Metrics {
			name := m.Name
			if name == "" {
				name, _ = n.registry.GetName(m.Alias)
			}

			if name == "Node Control/Rebirth" && m.BoolValue != nil && *m.BoolValue {
				log.Printf("[NCMD] Rebirth requested")
				if onRebirth != nil {
					onRebirth()
				}
				return
			}
		}
		
		// If no specific metric found, trigger onRebirth if requested (legacy behavior)
		if onRebirth != nil {
			onRebirth()
		}
	})
	token.Wait()
}

// Bdseq returns the current birth/death sequence counter.
func (n *Node) Bdseq() uint64 {
	n.mu.Lock()
	defer n.mu.Unlock()
	return n.bdSeq
}

func (n *Node) nextSeq() uint64 {
	n.mu.Lock()
	defer n.mu.Unlock()
	n.seq = (n.seq % 255) + 1
	return n.seq
}

func (n *Node) buildNDEATHPayloadWith(bdSeq uint64) []byte {
	ts := NowMs()
	p := &Payload{
		Timestamp: ts,
		Metrics:   []*Metric{MetricUInt64("bdSeq", ts, bdSeq)},
	}
	return p.Marshal()
}

func (n *Node) publishBinary(client mqtt.Client, topic string, payload []byte, qos byte) error {
	if client == nil {
		return nil
	}
	token := client.Publish(topic, qos, false, payload)
	token.Wait()
	if token.Error() != nil {
		log.Printf("publish %s: %v", topic, token.Error())
		return token.Error()
	}
	return nil
}
