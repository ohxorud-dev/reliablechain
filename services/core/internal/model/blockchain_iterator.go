package model

import (
	"go.mongodb.org/mongo-driver/v2/mongo"
)

type BlockchainIterator struct {
	current    Block
	collection *mongo.Collection
}
