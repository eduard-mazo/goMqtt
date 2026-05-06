package sparkplug

import (
	"testing"
)

func TestNodeSequence(t *testing.T) {
	node := NewNode("group", "node")

	// Initial seq should be 0
	if node.seq != 0 {
		t.Errorf("initial seq should be 0, got %d", node.seq)
	}

	// First nextSeq should be 1 (0 is reserved for NBIRTH)
	s1 := node.nextSeq()
	if s1 != 1 {
		t.Errorf("first nextSeq should be 1, got %d", s1)
	}

	// Advance to 255
	for i := 0; i < 254; i++ {
		node.nextSeq()
	}
	if node.seq != 255 {
		t.Errorf("seq should be 255, got %d", node.seq)
	}

	// Next should wrap to 1 (0 is reserved for NBIRTH)
	sWrap := node.nextSeq()
	if sWrap != 1 {
		t.Errorf("seq should wrap to 1, got %d", sWrap)
	}
}

func TestNodeBdSeq(t *testing.T) {
	node := NewNode("group", "node")

	if node.bdSeq != 0 {
		t.Errorf("initial bdSeq should be 0, got %d", node.bdSeq)
	}

	// PublishNBirth advances bdSeq (mocking client)
	// We don't need a real client because we're testing the internal state
	node.PublishNBirth(nil, nil)
	if node.bdSeq != 1 {
		t.Errorf("bdSeq should be 1, got %d", node.bdSeq)
	}

	// Wrap test
	node.bdSeq = 255
	node.PublishNBirth(nil, nil)
	if node.bdSeq != 0 {
		t.Errorf("bdSeq should wrap to 0, got %d", node.bdSeq)
	}
}
