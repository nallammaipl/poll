package handlers

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/joho/godotenv"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

func ConnectDB() (*mongo.Client, error) {

	// Step 1: Load environment variables
	if err := godotenv.Load(); err != nil {
		return nil, fmt.Errorf("failed to load .env file: %w", err)
	}

	// Step 2: Get MongoDB connection string
	uri := os.Getenv("MONGODB_URI")

	if uri == "" {
		return nil, fmt.Errorf("MONGODB_URI environment variable is missing")
	}

	// Step 3: Configure MongoDB client
	serverAPI := options.ServerAPI(
		options.ServerAPIVersion1,
	)

	opts := options.Client().
		ApplyURI(uri).
		SetServerAPIOptions(serverAPI)

	// Step 4: Connect to MongoDB
	client, err := mongo.Connect(opts)
	if err != nil {
		return nil, err
	}

	// Step 5: Check whether MongoDB is reachable
	ctx, cancel := context.WithTimeout(
		context.Background(),
		10*time.Second,
	)
	defer cancel()

	err = client.Database("admin").
		RunCommand(ctx, bson.D{
			{Key: "ping", Value: 1},
		}).
		Err()

	if err != nil {
		_ = client.Disconnect(context.Background())
		return nil, fmt.Errorf("MongoDB ping failed: %w", err)
	}

	fmt.Println("MongoDB connected successfully!")

	return client, nil
}