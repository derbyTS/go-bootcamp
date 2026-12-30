// Package mongodb
package mongodb

import (
	"context"
	"log"

	"grpcapi/pkg/utils"

	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

func CreateMongoClient() (*mongo.Client, error) {
	// client, err := mongo.Connect(options.Client().ApplyURI("username:password@mongodb://localhost:27017"))
	client, err := mongo.Connect(options.Client().ApplyURI("mongodb://localhost:27017"))
	if err != nil {
		log.Println("Error connecting to MongoDB: ", err)
		return nil, utils.ErrorHandler(err, "Unable to connect to database")
	}

	ctx := context.Background()
	err = client.Ping(ctx, nil)
	if err != nil {
		return nil, utils.ErrorHandler(err, "Unable to ping database")
	}

	log.Println("Connected to MongoDB")
	return client, nil
}
