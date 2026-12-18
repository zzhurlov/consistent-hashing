package consistenthashing

import (
	"fmt"
	"slices"
	"sort"
)

const (
    MinVirtualNodes     = 0
    MaxVirtualNodes     = 4096
    DefaultVirtualNodes = 256 // deviation = 1/sqrt(V) = 6.25%
)

type Node struct {
	ID   string
}

type VirtualNode struct {
	Pos  uint64
	Node *Node
}

func newVirtualNode(n *Node, pos uint64) *VirtualNode {
	return &VirtualNode{Node: n, Pos: pos}
}

type Ring struct {
	Nodes        map[string]*Node
	VirtualNodes []*VirtualNode
	Replicas     int
}

func NewRing(nodeIDs []string, replicas int) (*Ring, error) {
	nodeIDs = uniqueIds(nodeIDs)
	if replicas < MinVirtualNodes || replicas > MaxVirtualNodes {
		return nil, fmt.Errorf("amount of vNodes must be between %d and %d", MinVirtualNodes, MaxVirtualNodes)
	}
	if replicas == 0 {
		replicas = DefaultVirtualNodes
	}
	
	if len(nodeIDs) == 0 {
		return &Ring{Nodes: make(map[string]*Node), Replicas: replicas}, nil
	}

	var (
		nodes        = make(map[string]*Node)
		virtualNodes []*VirtualNode
	)

	for _, id := range nodeIDs {
		n, VN := addNode(id, replicas)
		nodes[id] = n
		virtualNodes = append(virtualNodes, VN...)
	}

	sortVirtualNodes(virtualNodes)

	return &Ring{Nodes: nodes, VirtualNodes: virtualNodes, Replicas: replicas}, nil
}

func (r *Ring) GetNode(key string) *Node {
	hashSum := GetKeyHash(key)
	return r.findRelevant(hashSum)
}

func (r *Ring) AddNode(nodeID string) bool {
	if _, ok := r.Nodes[nodeID]; ok {
		return false
	}
	n, VN := addNode(nodeID, r.Replicas)
	r.Nodes[nodeID] = n
	r.VirtualNodes = append(r.VirtualNodes, VN...)
	sortVirtualNodes(r.VirtualNodes)
	return true
}

func (r *Ring) RemoveNode(nodeID string) bool {
	if len(r.Nodes) == 0 {
		return false
	}
	if _, ok := r.Nodes[nodeID]; !ok {
		return false
	} 
	
	// бинарный поиск здесь не удобно из-за сортировки по Pos	
	// ind := sort.Search(len(r.Nodes), func(i int) bool {return r.Nodes[i].ID == nodeID})
	// if ind == len(r.Nodes) {
	// 	return false
	// }

	// // O(n)
	// ind := slices.IndexFunc(r.VirtualNodes, func(n *VirtualNode) bool {return n.Node.ID == nodeID})
	// if ind == -1 {
	// 	return false
	// }

	// O(n)
	r.VirtualNodes = slices.DeleteFunc(r.VirtualNodes, func(n *VirtualNode) bool {return n.Node.ID == nodeID})
	delete(r.Nodes, nodeID)
	return true
}

func (r *Ring) findRelevant(hashSum uint64) *Node {
	if len(r.VirtualNodes) == 0 {
		return nil
	}

	var n *VirtualNode

	Loop:
		for i := range r.VirtualNodes {
			switch r.VirtualNodes[i] {
			case r.VirtualNodes[0]:
				if hashSum > r.VirtualNodes[len(r.VirtualNodes)-1].Pos || hashSum <= r.VirtualNodes[0].Pos {
					n = r.VirtualNodes[0]
					break Loop
				}
			default:
				if hashSum > r.VirtualNodes[i-1].Pos && hashSum <= r.VirtualNodes[i].Pos {
					n = r.VirtualNodes[i]
					break Loop
				}
			}
		}

	return n.Node
}

func addNode(nodeID string, replicas int) (*Node, []*VirtualNode) {
	n := &Node{ID: nodeID}
	var VN []*VirtualNode	
	for i := range replicas {
		nodeKey := fmt.Sprintf("%s:%d", nodeID, i)
		pos := GetNodePosition(nodeKey)
		vn := newVirtualNode(n, pos)
		VN = append(VN, vn)
	}
	return n, VN
}

func sortVirtualNodes(virtualNodes []*VirtualNode) {
	sort.Slice(virtualNodes, func(i, j int) bool {
		return virtualNodes[i].Pos < virtualNodes[j].Pos
	})
}

func uniqueIds(nodeIDs []string) []string {
	seen := make(map[string]struct{})
	unique := make([]string, 0, len(nodeIDs))

	for _, id := range nodeIDs {
		if _, ok := seen[id]; !ok {
			unique = append(unique, id)
			seen[id] = struct{}{}
		}
	}
	return unique
}
