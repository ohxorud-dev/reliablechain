package model

import (
	"context"
	"log"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

type Blockchain struct {
	collection *mongo.Collection
	latest     *Block
	nonceBits  int
}

func (bc *Blockchain) InsertBlock(block *Block) {
	_, err := bc.collection.InsertOne(context.Background(), block)
	bc.latest = block
	if err != nil {
		log.Panic("Failed to add block: ", err)
	}
}

func (bc *Blockchain) AddBlock(data string) {
	bc.InsertBlock(NewBlock(data, bc.Latest().Hash, bc.nonceBits))
}

func (bc *Blockchain) Iterator() *BlockchainIterator {
	latest := bc.Latest()
	bci := &BlockchainIterator{latest, bc.collection}
	return bci
}

func (bc *Blockchain) Latest() Block {
	var block Block

	err := bc.collection.FindOne(
		context.Background(),
		bson.D{},
		options.FindOne().SetSort(bson.M{"timestamp": -1}),
	).Decode(&block)
	if err != nil {
		log.Panic("Failed to get latest record: ", err)
	}

	return block
}

func (bc *Blockchain) AddGenesisBlock() {
	bc.InsertBlock(NewBlock("", "", bc.nonceBits))
}

func NewBlockchain(collection *mongo.Collection, nonceBits int) *Blockchain {
	var latest Block
	isEmpty := collection.FindOne(context.Background(), Block{}).Decode(&latest) != nil

	bc := Blockchain{collection, nil, nonceBits}
	if isEmpty {
		bc.AddGenesisBlock()
	} else {
		latest = bc.Latest()
		bc.latest = &latest
	}

	return &bc
}
