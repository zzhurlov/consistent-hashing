package consistenthashing

import (
	"fmt"
	"testing"
)

var (
	startNodesPool = []string{"0", "1", "2", "3"}
)

func TestNewRing(t *testing.T) {
	tests := []struct {
		name             string
		nodeIDs          []string
		replicas         int
		expectedIDs      []string
		expectedReplicas int
		expectedError    bool
	}{
		{
			name:             "create ring",
			nodeIDs:          startNodesPool,
			replicas:         4,
			expectedIDs:      startNodesPool,
			expectedReplicas: 4,
		},
		{
			name:             "default replicas",
			nodeIDs:          startNodesPool,
			replicas:         0,
			expectedIDs:      startNodesPool,
			expectedReplicas: DefaultVirtualNodes,
		},
		{
			name:             "create empty ring",
			nodeIDs:          []string{},
			replicas:         4,
			expectedIDs:      []string{},
			expectedReplicas: 4,
		},
		{
			name:             "create empty ring with default replicas",
			replicas:         0,
			expectedIDs:      []string{},
			expectedReplicas: DefaultVirtualNodes,
		},
		{
			name:             "duplicate node IDs",
			nodeIDs:          []string{"0", "1", "0", "1"},
			replicas:         4,
			expectedIDs:      []string{"0", "1"},
			expectedReplicas: 4,
		},
		{
			name:             "one replica",
			nodeIDs:          startNodesPool,
			replicas:         1,
			expectedIDs:      startNodesPool,
			expectedReplicas: 1,
		},
		{
			name:             "maximum replicas",
			nodeIDs:          []string{"0"},
			replicas:         MaxVirtualNodes,
			expectedIDs:      []string{"0"},
			expectedReplicas: MaxVirtualNodes,
		},
		{
			name:          "negative replicas",
			nodeIDs:       startNodesPool,
			replicas:      -1,
			expectedError: true,
		},
		{
			name:          "too many replicas",
			nodeIDs:       startNodesPool,
			replicas:      MaxVirtualNodes + 1,
			expectedError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r, err := NewRing(tt.nodeIDs, tt.replicas)
			if tt.expectedError {
				if err == nil {
					t.Error("expected error for invalid replica count")
				}
				return
			}
			if err != nil {
				t.Fatalf("failed to create ring: %v", err)
			}

			checkRing(t, r, tt.expectedIDs, tt.expectedReplicas)
		})
	}
}

func TestFindRelevant(t *testing.T) {
	first := &Node{ID: "0"}
	second := &Node{ID: "1"}
	third := &Node{ID: "2"}
	r := &Ring{
		VirtualNodes: []*VirtualNode{
			{Node: first, Pos: 10},
			{Node: second, Pos: 30},
			{Node: third, Pos: 50},
			{Node: second, Pos: 70},
		},
	}

	tests := []struct {
		hashSum  uint64
		expected *Node
	}{
		{hashSum: 0, expected: first},
		{hashSum: 10, expected: first},
		{hashSum: 11, expected: second},
		{hashSum: 30, expected: second},
		{hashSum: 35, expected: third},
		{hashSum: 50, expected: third},
		{hashSum: 51, expected: second},
		{hashSum: 70, expected: second},
		{hashSum: 71, expected: first},
		{hashSum: ^uint64(0), expected: first},
	}

	for _, tt := range tests {
		n := r.findRelevant(tt.hashSum)
		if n != tt.expected {
			t.Errorf("wrong node for hash=%d; expected=%v, got=%v", tt.hashSum, tt.expected, n)
		}
	}

	for _, replicas := range []int{1, 4} {
		singleRing, err := NewRing([]string{"0"}, replicas)
		if err != nil {
			t.Fatalf("failed to create ring: %v", err)
		}
		for _, hashSum := range []uint64{0, 10, ^uint64(0)} {
			n := singleRing.findRelevant(hashSum)
			if n != singleRing.Nodes["0"] {
				t.Errorf("wrong node in single node ring; hash=%d, expected=%v, got=%v",
					hashSum, singleRing.Nodes["0"], n)
			}
		}
	}

	emptyRing, err := NewRing([]string{}, 4)
	if err != nil {
		t.Fatalf("failed to create ring: %v", err)
	}
	n := emptyRing.GetNode("key")
	if n != nil {
		t.Errorf("expected nil for empty ring; got=%v", n)
	}
}

func TestAddNode(t *testing.T) {
	tests := []struct {
		name             string
		nodeIDs          []string
		nodeID           string
		replicas         int
		expectedReplicas int
		expectedIDs      []string
		expected         bool
	}{
		{
			name:             "add to existing ring",
			nodeIDs:          startNodesPool,
			nodeID:           "4",
			replicas:         4,
			expectedReplicas: 4,
			expectedIDs:      []string{"0", "1", "2", "3", "4"},
			expected:         true,
		},
		{
			name:             "add to empty ring",
			nodeIDs:          []string{},
			nodeID:           "0",
			replicas:         4,
			expectedReplicas: 4,
			expectedIDs:      []string{"0"},
			expected:         true,
		},
		{
			name:             "add to empty ring with default replicas",
			nodeIDs:          []string{},
			nodeID:           "0",
			replicas:         0,
			expectedReplicas: DefaultVirtualNodes,
			expectedIDs:      []string{"0"},
			expected:         true,
		},
		{
			name:             "add existing node",
			nodeIDs:          startNodesPool,
			nodeID:           "0",
			replicas:         4,
			expectedReplicas: 4,
			expectedIDs:      startNodesPool,
			expected:         false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r, err := NewRing(tt.nodeIDs, tt.replicas)
			if err != nil {
				t.Fatalf("failed to create ring: %v", err)
			}

			ok := r.AddNode(tt.nodeID)
			if ok != tt.expected {
				t.Errorf("wrong add result; expected=%t, got=%t", tt.expected, ok)
			}

			checkRing(t, r, tt.expectedIDs, tt.expectedReplicas)
		})
	}
}

func TestRemoveNode(t *testing.T) {
	tests := []struct {
		name        string
		nodeIDs     []string
		nodeID      string
		expectedIDs []string
		expected    bool
	}{
		{
			name:        "remove first node",
			nodeIDs:     startNodesPool,
			nodeID:      "0",
			expectedIDs: []string{"1", "2", "3"},
			expected:    true,
		},
		{
			name:        "remove middle node",
			nodeIDs:     startNodesPool,
			nodeID:      "1",
			expectedIDs: []string{"0", "2", "3"},
			expected:    true,
		},
		{
			name:        "remove last node",
			nodeIDs:     startNodesPool,
			nodeID:      "3",
			expectedIDs: []string{"0", "1", "2"},
			expected:    true,
		},
		{
			name:        "remove missing node",
			nodeIDs:     startNodesPool,
			nodeID:      "4",
			expectedIDs: startNodesPool,
			expected:    false,
		},
		{
			name:        "remove only node",
			nodeIDs:     []string{"0"},
			nodeID:      "0",
			expectedIDs: []string{},
			expected:    true,
		},
		{
			name:        "remove from empty ring",
			nodeIDs:     []string{},
			nodeID:      "0",
			expectedIDs: []string{},
			expected:    false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			replicas := 4
			r, err := NewRing(tt.nodeIDs, replicas)
			if err != nil {
				t.Fatalf("failed to create ring: %v", err)
			}

			ok := r.RemoveNode(tt.nodeID)
			if ok != tt.expected {
				t.Errorf("wrong remove result; expected=%t, got=%t", tt.expected, ok)
			}

			checkRing(t, r, tt.expectedIDs, replicas)

			if tt.expected {
				if r.RemoveNode(tt.nodeID) {
					t.Error("removed node should not be removed twice")
				}

				if !r.AddNode(tt.nodeID) {
					t.Fatal("failed to add removed node again")
				}
				checkRing(t, r, tt.nodeIDs, replicas)
			}
		})
	}
}

func TestConsistencyAfterAdd(t *testing.T) {
	addID := "4"
	r, err := NewRing(startNodesPool, DefaultVirtualNodes)
	if err != nil {
		t.Fatalf("failed to create ring: %v", err)
	}
	keys := make([]string, 1000)
	nByKey := make(map[string]string)

	for i := range keys {
		keys[i] = fmt.Sprintf("key-%d", i)
		n := r.GetNode(keys[i])
		if n == nil {
			t.Fatalf("node not found for key=%s", keys[i])
		}
		nByKey[keys[i]] = n.ID
	}

	ok := r.AddNode(addID)
	if !ok {
		t.Fatal("failed to add node")
	}

	var moved int
	for i := range keys {
		currentN := r.GetNode(keys[i])
		if currentN == nil {
			t.Fatalf("node not found for key=%s", keys[i])
		}

		if currentN.ID != nByKey[keys[i]] {
			moved++
			if currentN.ID != addID {
				t.Errorf("key=%s moved from %s to %s; expected=%s",
					keys[i], nByKey[keys[i]], currentN.ID, addID)
			}
		}
	}

	if moved == 0 || moved == len(keys) {
		t.Errorf("expected some keys to move; moved=%d, total=%d", moved, len(keys))
	}
}

func TestConsistencyAfterRemove(t *testing.T) {
	remID := "1"
	r, err := NewRing(startNodesPool, DefaultVirtualNodes)
	if err != nil {
		t.Fatalf("failed to create ring: %v", err)
	}
	keys := make([]string, 1000)
	nByKey := make(map[string]string)

	for i := range keys {
		keys[i] = fmt.Sprintf("key-%d", i)
		n := r.GetNode(keys[i])
		if n == nil {
			t.Fatalf("node not found for key=%s", keys[i])
		}
		nByKey[keys[i]] = n.ID
	}

	ok := r.RemoveNode(remID)
	if !ok {
		t.Fatal("failed to remove node")
	}

	var moved int
	for i := range keys {
		currentN := r.GetNode(keys[i])
		if currentN == nil {
			t.Fatalf("node not found for key=%s", keys[i])
		}

		if currentN.ID != nByKey[keys[i]] {
			moved++
			if nByKey[keys[i]] != remID {
				t.Errorf("key=%s moved from %s to %s; only keys from %s should move",
					keys[i], nByKey[keys[i]], currentN.ID, remID)
			}
		}
		if currentN.ID == remID {
			t.Errorf("key=%s is still assigned to removed node=%s", keys[i], remID)
		}
	}

	if moved == 0 || moved == len(keys) {
		t.Errorf("expected some keys to move; moved=%d, total=%d", moved, len(keys))
	}
}

func checkRing(t *testing.T, r *Ring, expectedIDs []string, replicas int) {
	t.Helper()

	if r == nil {
		t.Fatal("expected ring; got=nil")
	}
	if r.Replicas != replicas {
		t.Errorf("wrong replica count; expected=%d, got=%d", replicas, r.Replicas)
	}
	if len(r.Nodes) != len(expectedIDs) {
		t.Errorf("wrong physical node count; expected=%d, got=%d", len(expectedIDs), len(r.Nodes))
	}

	expectedCount := len(expectedIDs) * replicas
	if len(r.VirtualNodes) != expectedCount {
		t.Errorf("wrong virtual node count; expected=%d, got=%d", expectedCount, len(r.VirtualNodes))
	}

	expectedPositions := make(map[uint64]string)
	for _, id := range expectedIDs {
		n, ok := r.Nodes[id]
		if !ok || n == nil {
			t.Errorf("physical node not found; id=%s", id)
		} else if n.ID != id {
			t.Errorf("wrong physical node ID; expected=%s, got=%s", id, n.ID)
		}

		for i := range replicas {
			nodeKey := fmt.Sprintf("%s:%d", id, i)
			expectedPositions[GetNodePosition(nodeKey)] = id
		}
	}

	for i, vn := range r.VirtualNodes {
		if vn == nil || vn.Node == nil {
			t.Fatalf("virtual node or physical node is nil; index=%d", i)
		}

		if r.Nodes[vn.Node.ID] != vn.Node {
			t.Errorf("wrong physical node reference; id=%s", vn.Node.ID)
		}

		id, ok := expectedPositions[vn.Pos]
		if !ok {
			t.Errorf("unexpected or duplicate virtual node position; pos=%d", vn.Pos)
		} else {
			if vn.Node.ID != id {
				t.Errorf("wrong virtual node owner; expected=%s, got=%s", id, vn.Node.ID)
			}
			delete(expectedPositions, vn.Pos)
		}

		if i > 0 && r.VirtualNodes[i-1].Pos > vn.Pos {
			t.Errorf("virtual nodes are not sorted; %d > %d", r.VirtualNodes[i-1].Pos, vn.Pos)
		}
	}
	if len(expectedPositions) != 0 {
		t.Errorf("missing virtual nodes; count=%d", len(expectedPositions))
	}
}
