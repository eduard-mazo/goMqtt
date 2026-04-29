package sparkplug

import (
	"log"
	"sync"
	"time"

	mqtt "github.com/eclipse/paho.mqtt.golang"
)

// Node represents a Sparkplug B Edge of Network (EoN) node.
// It owns bdSeq (per-session birth/death sequence) and seq (per-message sequence).
type Node struct {
	GroupID string
	NodeID  string

	mu    sync.Mutex
	bdSeq uint64 // increments each CONNECT; wraps 255→0
	seq   uint64 // 0 in NBIRTH, +1 per message; wraps 255→0
}

// NewNode constructs an EoN node for the given group and node identifiers.
func NewNode(groupID, nodeID string) *Node {
	return &Node{GroupID: groupID, NodeID: nodeID}
}

// NowMs returns the current time as Unix epoch milliseconds (Sparkplug B timestamp unit).
func NowMs() uint64 {
	return uint64(time.Now().UnixMilli())
}

// NewClientOptions builds paho ClientOptions with a binary NDEATH will message.
// The will uses QoS 1 and the bdSeq that will be used in the next NBIRTH.
// Caller must call Connect() on the returned client immediately; do not
// publish NBIRTH until Connect succeeds.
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

	// Binary will: NDEATH payload with current bdSeq, QoS=1, retained=false.
	opts.SetBinaryWill(deathTopic, deathPayload, 1, false)

	return opts
}

// PublishNBirth publishes the NBIRTH message (seq=0) and advances bdSeq.
// Must be called once after a successful Connect.
// caller-supplied metrics are appended after the mandatory bdSeq metric.
func (n *Node) PublishNBirth(client mqtt.Client, metrics []*Metric) {
	n.mu.Lock()
	currentBdSeq := n.bdSeq
	n.seq = 0
	n.mu.Unlock()

	ts := NowMs()

	// Mandatory bdSeq metric in NBIRTH (spec §6.3.2).
	bdSeqMetric := MetricUInt64("bdSeq", ts, currentBdSeq)

	all := make([]*Metric, 0, 1+len(metrics))
	all = append(all, bdSeqMetric)
	all = append(all, metrics...)

	p := &Payload{Timestamp: ts, Seq: 0, Metrics: all}
	topic := NodeTopic(n.GroupID, NBIRTH, n.NodeID)
	n.publishBinary(client, topic, p.Marshal(), 0)

	// Advance bdSeq after NBIRTH so next session gets bdSeq+1.
	n.mu.Lock()
	n.bdSeq = (n.bdSeq + 1) % 256
	n.mu.Unlock()
}

// PublishNData publishes an NDATA message with the next seq number.
func (n *Node) PublishNData(client mqtt.Client, metrics []*Metric) {
	seq := n.nextSeq()
	ts := NowMs()
	p := &Payload{Timestamp: ts, Seq: seq, Metrics: metrics}
	topic := NodeTopic(n.GroupID, NDATA, n.NodeID)
	n.publishBinary(client, topic, p.Marshal(), 0)
}

// PublishNDeath publishes an explicit graceful NDEATH (QoS=1).
// Call this on clean shutdown before Disconnect.
func (n *Node) PublishNDeath(client mqtt.Client) {
	n.mu.Lock()
	currentBdSeq := n.bdSeq
	n.mu.Unlock()

	payload := n.buildNDEATHPayloadWith(currentBdSeq)
	topic := NodeTopic(n.GroupID, NDEATH, n.NodeID)
	n.publishBinary(client, topic, payload, 1)
}

// SubscribeNCMD subscribes to the node command topic.
// onRebirth is called whenever the host sends a Node Control/Rebirth command.
func (n *Node) SubscribeNCMD(client mqtt.Client, onRebirth func()) {
	topic := NodeTopic(n.GroupID, NCMD, n.NodeID)
	token := client.Subscribe(topic, 1, func(_ mqtt.Client, msg mqtt.Message) {
		// Minimal NCMD handler: any command payload triggers rebirth check.
		// A production implementation would decode the protobuf and inspect
		// the "Node Control/Rebirth" boolean metric.
		log.Printf("[NCMD] received on %s (%d bytes)", msg.Topic(), len(msg.Payload()))
		if onRebirth != nil {
			onRebirth()
		}
	})
	token.Wait()
	if token.Error() != nil {
		log.Printf("subscribe NCMD %s: %v", topic, token.Error())
	}
}

// nextSeq returns the current seq and advances it, wrapping 255→0.
// seq=0 is reserved for NBIRTH; post-NBIRTH seq starts at 1.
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

func (n *Node) publishBinary(client mqtt.Client, topic string, payload []byte, qos byte) {
	token := client.Publish(topic, qos, false, payload)
	token.Wait()
	if token.Error() != nil {
		log.Printf("publish %s: %v", topic, token.Error())
	}
}
