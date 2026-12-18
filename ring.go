package consistenthashing

import (
	"slices"
	"sort"
)

type Node struct {
	ID   string
	Pos  uint64
}

func newNode(id string, pos uint64) *Node {
	return &Node{ID: id, Pos: pos}
}

type Ring struct {
	Nodes []*Node
}

func NewRing(nodeIDs []string) *Ring {
	if len(nodeIDs) == 0 {
		return &Ring{Nodes: make([]*Node, 0)}
	}

	nodes := make([]*Node, 0, len(nodeIDs))

	for _, id := range nodeIDs {
		pos := GetNodePosition(id)
		n := newNode(id, pos)
		nodes = append(nodes, n)
	}

	sortNodes(nodes)

	return &Ring{Nodes: nodes}
}

func (r *Ring) GetRelevantNode(key string) *Node {
	hashSum := GetKeyHash(key)
	return r.findRelevant(hashSum)
}

func (r *Ring) AddNode(nodeID string) bool {
	pos := GetNodePosition(nodeID)
	n := newNode(nodeID, pos)
	r.Nodes = append(r.Nodes, n)
	sortNodes(r.Nodes)
	return true
}

func (r *Ring) RemoveNode(nodeID string) bool {
	if len(r.Nodes) == 0 {
		return false
	}
	
	// бинарный поиск здесь не удобно из-за сортировки по Pos	
	// ind := sort.Search(len(r.Nodes), func(i int) bool {return r.Nodes[i].ID == nodeID})
	// if ind == len(r.Nodes) {
	// 	return false
	// }

	// O(n)
	ind := slices.IndexFunc(r.Nodes, func(n *Node) bool {return n.ID == nodeID})
	if ind == -1 {
		return false
	}

	// O(n)
	r.Nodes = slices.Delete(r.Nodes, ind, ind+1)
	return true
}

func (r *Ring) findRelevant(hashSum uint64) *Node {
	var n *Node

	Loop:
		for i := range r.Nodes {
			switch r.Nodes[i] {
			case r.Nodes[0]:
				if hashSum > r.Nodes[len(r.Nodes)-1].Pos || hashSum <= r.Nodes[0].Pos {
					n = r.Nodes[0]
					break Loop
				}
			default:
				if hashSum > r.Nodes[i-1].Pos && hashSum <= r.Nodes[i].Pos {
					n = r.Nodes[i]
					break Loop
				}
			}
		}

	return n
}

func sortNodes(nodes []*Node) {
	sort.Slice(nodes, func(i, j int) bool {
		return nodes[i].Pos < nodes[j].Pos
	})
}
