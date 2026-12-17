package internal

import (
	"sort"

	"github.com/google/uuid"
)

type Node struct {
	ID   uuid.UUID
	Pos  uint64
}

type Ring struct {
	Nodes []*Node
}

func NewRing(ids []uuid.UUID) *Ring {
	nodes := make([]*Node, 0, len(ids))

	for _, id := range ids {
		pos := GetPositionForServer(id)
		n := newNode(id, pos)
		nodes = append(nodes, n)
	}

	sortNodes(nodes)

	return &Ring{Nodes: nodes}
}

func newNode(id uuid.UUID, pos uint64) *Node {
	return &Node{ID: id, Pos: pos}
}

func (r *Ring) GetEdge(videoID uuid.UUID) *Node {
	hashSum := GetHashSumForVideo(videoID)
	return r.findRelevant(hashSum)
}

func (r *Ring) AddEdge(serverID uuid.UUID) {
	pos := GetPositionForServer(serverID)
	n := newNode(serverID, pos)
	r.Nodes = append(r.Nodes, n)
	sortNodes(r.Nodes)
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
