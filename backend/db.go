package main

import (
	"context"
	"log"
	"time"

	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

var DB *mongo.Database

func connectDB() {
	client, err := mongo.Connect(options.Client().ApplyURI(readSecret("MONGO_URI")))
	if err != nil {
		log.Fatal(err)
	}
	
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := client.Ping(ctx, nil); err != nil {
		log.Fatal("cannot reach MongoDB: ", err)
	}
	
	DB = client.Database("package_tracker")
	log.Println("connected to MongoDB")
}