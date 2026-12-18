package consistenthashing

import (
	"fmt"
	"sort"
	"testing"
)

var (
	startNodesPool = []string{"0", "1", "2", "3"}
)

func TestNewRing(t *testing.T) {
	r := NewRing(startNodesPool)

	if len(r.Nodes) != len(startNodesPool) {
		t.Fatalf("count of nodes != started node length; expected=%d, got=%d", len(startNodesPool), len(r.Nodes))
	}

	var ids []string
	for i := range r.Nodes {
		ids = append(ids, r.Nodes[i].ID)
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	for i := range startNodesPool {
		if ids[i] != startNodesPool[i] {
			t.Errorf("not the same value; expected=%s, got=%s", startNodesPool[i], ids[i])
		}
	}

	for i := 1; i < len(r.Nodes); i++ {
		if r.Nodes[i-1].Pos > r.Nodes[i].Pos {
			t.Errorf("nodes are not sorted; %d > %d", r.Nodes[i-1].Pos, r.Nodes[i].Pos)
		}
	}

	emptyRing := NewRing([]string{})
	if len(emptyRing.Nodes) != 0 {
		t.Errorf("expected empty ring; got=%d nodes", len(emptyRing.Nodes))
	}
}

func TestFindRelevant(t *testing.T) {
	first := &Node{ID: "0", Pos: 10}
	second := &Node{ID: "1", Pos: 30}
	third := &Node{ID: "2", Pos: 50}
	r := &Ring{Nodes: []*Node{first, second, third}}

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
		{hashSum: 51, expected: first},
		{hashSum: ^uint64(0), expected: first},
	}

	for _, tt := range tests {
		n := r.findRelevant(tt.hashSum)
		if n != tt.expected {
			t.Errorf("wrong node for hash=%d; expected=%v, got=%v", tt.hashSum, tt.expected, n)
		}
	}

	singleRing := &Ring{Nodes: []*Node{first}}
	for _, hashSum := range []uint64{0, 10, 11} {
		n := singleRing.findRelevant(hashSum)
		if n != first {
			t.Errorf("wrong node in single node ring; hash=%d, expected=%v, got=%v", hashSum, first, n)
		}
	}

	emptyRing := NewRing([]string{})
	n := emptyRing.findRelevant(10)
	if n != nil {
		t.Errorf("expected nil for empty ring; got=%v", n)
	}
}

func TestAddNode(t *testing.T) {
	tests := []struct {
		name        string
		nodeIDs     []string
		nodeID      string
		expectedIDs []string
	}{
		{
			name:        "add to existing ring",
			nodeIDs:     startNodesPool,
			nodeID:      "4",
			expectedIDs: []string{"0", "1", "2", "3", "4"},
		},
		{
			name:        "add to empty ring",
			nodeIDs:     []string{},
			nodeID:      "0",
			expectedIDs: []string{"0"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := NewRing(tt.nodeIDs)
			r.AddNode(tt.nodeID)

			if len(r.Nodes) != len(tt.expectedIDs) {
				t.Fatalf("wrong node count; expected=%d, got=%d", len(tt.expectedIDs), len(r.Nodes))
			}

			var ids []string
			for i := range r.Nodes {
				ids = append(ids, r.Nodes[i].ID)
			}
			sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
			for i := range tt.expectedIDs {
				if ids[i] != tt.expectedIDs[i] {
					t.Errorf("not the same value; expected=%s, got=%s", tt.expectedIDs[i], ids[i])
				}
			}

			for i := 1; i < len(r.Nodes); i++ {
				if r.Nodes[i-1].Pos > r.Nodes[i].Pos {
					t.Errorf("nodes are not sorted; %d > %d", r.Nodes[i-1].Pos, r.Nodes[i].Pos)
				}
			}
		})
	}
}

func TestRemoveNode(t *testing.T) {
	r := NewRing(startNodesPool)

	tests := []struct {
		name     string
		nodeIDs  []string
		nodeID   string
		expected bool
	}{
		{
			name:     "remove first node",
			nodeIDs:  startNodesPool,
			nodeID:   r.Nodes[0].ID,
			expected: true,
		},
		{
			name:     "remove middle node",
			nodeIDs:  startNodesPool,
			nodeID:   r.Nodes[1].ID,
			expected: true,
		},
		{
			name:     "remove last node",
			nodeIDs:  startNodesPool,
			nodeID:   r.Nodes[len(r.Nodes)-1].ID,
			expected: true,
		},
		{
			name:     "remove missing node",
			nodeIDs:  startNodesPool,
			nodeID:   "4",
			expected: false,
		},
		{
			name:     "remove only node",
			nodeIDs:  []string{"0"},
			nodeID:   "0",
			expected: true,
		},
		{
			name:     "remove from empty ring",
			nodeIDs:  []string{},
			nodeID:   "0",
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := NewRing(tt.nodeIDs)

			var expectedIDs []string
			for i := range r.Nodes {
				if r.Nodes[i].ID != tt.nodeID {
					expectedIDs = append(expectedIDs, r.Nodes[i].ID)
				}
			}

			ok := r.RemoveNode(tt.nodeID)
			if ok != tt.expected {
				t.Errorf("wrong remove result; expected=%t, got=%t", tt.expected, ok)
			}

			if len(r.Nodes) != len(expectedIDs) {
				t.Fatalf("wrong node count; expected=%d, got=%d", len(expectedIDs), len(r.Nodes))
			}

			for i := range expectedIDs {
				if r.Nodes[i].ID != expectedIDs[i] {
					t.Errorf("not the same value; expected=%s, got=%s", expectedIDs[i], r.Nodes[i].ID)
				}
			}
		})
	}
}

func TestConsistencyAfterAdd(t *testing.T) {
	AddId := "4"
	r := NewRing(startNodesPool)
	keys := make([]string, 1000)
	nByKey := make(map[string]*Node)

	for i := range keys {
		keys[i] = fmt.Sprintf("key-%d", i)
		nByKey[keys[i]] = r.GetRelevantNode(keys[i])
	}

	ok := r.AddNode(AddId)
	if !ok {
		t.Error("failed to add node")
	}

	for i := range keys {
		currentN := r.GetRelevantNode(keys[i])
		if currentN != nByKey[keys[i]] && currentN.ID != AddId {
			t.Error("failed to check consistency due to wrong consistent hashing")
		}
	}
}
func TestConsistencyAfterRemove(t *testing.T) {
	remId := "1"
	r := NewRing(startNodesPool)
	keys := make([]string, 1000)
	nByKey := make(map[string]*Node)

	for i := range keys {
		keys[i] = fmt.Sprintf("key-%d", i)
		nByKey[keys[i]] = r.GetRelevantNode(keys[i])
	}

	ok := r.RemoveNode(remId)
	if !ok {
		t.Error("failed to remove node")
	}

	for i := range keys {
		currentN := r.GetRelevantNode(keys[i])
		if currentN != nByKey[keys[i]] && nByKey[keys[i]].ID != remId {
			t.Error("failed to check consistency due to wrong consistent hashing")
		}
		if currentN.ID == remId {
			t.Error("can't find removed node for keys")
		}
	}
}
