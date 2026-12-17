package internal

import (
	"crypto/md5"
	"math/big"

	"github.com/google/uuid"
)

func GetPositionForServer(id uuid.UUID) uint64 {
	return getHashSum(id)
}

func GetHashSumForVideo(id uuid.UUID) uint64 {
	return getHashSum(id)
}

func getHashSum(id uuid.UUID) uint64 {
	sum := md5.Sum(id[:])
	n := new(big.Int).SetBytes(sum[:])
	return n.Uint64()
}
