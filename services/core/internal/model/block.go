package model

import (
	"encoding/hex"
	"time"
)

type Block struct {
	Timestamp int64
	Data      string
	PrevHash  string
	Hash      string
	Nonce     int
}

func NewBlock(data string, prevBlockHash string, nonceBits int) *Block {
	block := &Block{time.Now().Unix(), data, prevBlockHash, "", 0}
	pow := NewProofOfWork(block, nonceBits)
	nonce, hash := pow.Run()

	block.Hash = hex.EncodeToString(hash)
	block.Nonce = nonce
	return block
}
