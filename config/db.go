package config

import (
	"context"
	"sync"
	"time"

	"github.com/nahidhasan98/remind-name/logger"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

var (
	client     *mongo.Client
	clientOnce sync.Once
)

// getClient returns the MongoDB client shared by the whole application.
// The driver pools connections and reconnects by itself.
func getClient() *mongo.Client {
	clientOnce.Do(func() {
		c, err := mongo.Connect(context.Background(), options.Client().ApplyURI(DB_CONNECTION_STRING))
		if err != nil {
			// Only happens when the configuration is invalid, not when the server is down
			logger.Error("database initialization error: %v", err)
			panic("invalid database configuration")
		}
		client = c
	})
	return client
}

// DBConnect returns the database along with a context for a single operation.
func DBConnect() (*mongo.Database, context.Context, context.CancelFunc) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	return getClient().Database(DB_NAME), ctx, cancel
}

// DBDisconnect closes the shared client. Call it once, on shutdown.
func DBDisconnect() {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := getClient().Disconnect(ctx); err != nil {
		logger.Error("database disconnection error: %v", err)
	}
}

// Create necessary indexes
func createIndexes(ctx context.Context, db *mongo.Database, collectionName string) error {
	collection := db.Collection(collectionName)

	// Define the index models
	indexModels := []mongo.IndexModel{
		{
			Keys: bson.M{"time_from": 1}, // Index for optimizing time-based queries
		},
		{
			Keys: bson.M{"time_to": 1}, // Index for filtering users based on start time
		},
		{
			Keys: bson.M{"last_sent_at": 1}, // Index for filtering users based on end time
		},
	}

	// Create indexes
	_, err := collection.Indexes().CreateMany(ctx, indexModels)
	return err
}

// EnsureIndexes creates the indexes the application relies on.
func EnsureIndexes() {
	DB, ctx, cancel := DBConnect()
	defer cancel()

	if err := createIndexes(ctx, DB, SUB_COLLECTION); err != nil {
		logger.Error("error creating indexes: %v", err)
	}
}
