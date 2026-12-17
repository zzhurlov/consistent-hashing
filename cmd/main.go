package main

import (
	"fmt"

	"github.com/google/uuid"
	"github.com/zzhurlov/consistent-hashing/internal"
)

var serverIDs []uuid.UUID = make([]uuid.UUID, 4)
var videos []uuid.UUID = make([]uuid.UUID, 4)
var testVideo uuid.UUID
var newServerID uuid.UUID

func init() {
	for i := range serverIDs {
		serverIDs[i] = uuid.New()
	}
	for i := range serverIDs {
		videos[i] = uuid.New()
	}
	testVideo = uuid.MustParse("d46e86f7-7031-47fe-8bc4-ed5239612a4e")
	newServerID = uuid.MustParse("694ee752-98e3-4859-96ce-c07af870dce6")
}

func main() {

	fmt.Printf("-------STATE NODES--------\n\n")

	r := internal.NewRing(serverIDs)
	for _, n := range r.Nodes {
		fmt.Println(*n)
	}

	fmt.Printf("\n-------HASH SUM TEST VIDEO-------\n\n")
	
	hashSumTestVideo := internal.GetHashSumForVideo(testVideo)
	fmt.Println(hashSumTestVideo)

	fmt.Printf("\n-------CHOOSEN NODE--------\n\n")

	node := r.GetEdge(testVideo)
	fmt.Println("NODE:", *node)

	r.AddEdge(newServerID)
	fmt.Printf("\n-------STATE NODES AFTER EDGE ADDITION--------\n\n")

	for _, n := range r.Nodes {
		fmt.Println(*n)
	}

	fmt.Printf("\n-------CHOOSEN NODE AFTER EDGE ADDITION--------\n\n")

	node = r.GetEdge(testVideo)
	fmt.Println("NODE:", *node)

	// pos := internal.HashId(id)

	// fmt.Println(pos)
}
