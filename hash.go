package consistenthashing

import (
	"crypto/md5"
	"math/big"
)

func GetNodePosition(id string) uint64 {
	return getHashSum(id)
}

func GetKeyHash(id string) uint64 {
	return getHashSum(id)
}

func getHashSum(id string) uint64 {
	sum := md5.Sum([]byte(id))
	n := new(big.Int).SetBytes(sum[:])
	return n.Uint64()
}
