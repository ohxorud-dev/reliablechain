package main

import (
	"context"
	"estate_chain/internal/model"
	"log"
	"math/rand"
	"os"
	"strconv"
	"time"

	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
	"go.uber.org/zap"
)

func getMandatoryEnv(key string, sugar *zap.SugaredLogger) string {
	data := os.Getenv(key)
	if data == "" {
		sugar.Fatal("Missing mandatory environment variable: ", key)
	}
	return data
}

func main() {
	logger, err := zap.NewDevelopment()
	if err != nil {
		log.Fatal("Failed to initialize logger: ", err)
	}
	sugar := logger.Sugar()

	db_uri := getMandatoryEnv("DB_URI", sugar)
	nonceBits, err := strconv.Atoi(getMandatoryEnv("NONCE_BITS", sugar))
	if err != nil {
		sugar.Fatal("Failed to parse target bits: ", err)
	}

	serverAPI := options.ServerAPI(options.ServerAPIVersion1)
	opts := options.Client().ApplyURI(db_uri).SetServerAPIOptions(serverAPI)

	client, err := mongo.Connect(opts)
	if err != nil {
		sugar.Fatal("Failed to connect DB: ", err)
	}

	defer func() {
		if err := client.Disconnect(context.TODO()); err != nil {
			panic(err)
		}
	}()

	bc := model.NewBlockchain(client.Database("estatechain").Collection("blockchain"), nonceBits)

	timeTaken := int64(0)
	task := int64(0)

	for task < 100 {
		start := time.Now()
		bc.AddBlock(strconv.Itoa(rand.Int()))
		elapsed := time.Since(start)

		task++
		println("This operation took", elapsed, "ns")
		println()
		timeTaken += elapsed.Nanoseconds()
	}

	println("Mined blocks:", task)
	println("Total time:", timeTaken, "ns")
	println("Average time:", timeTaken/task, "ns")
}
