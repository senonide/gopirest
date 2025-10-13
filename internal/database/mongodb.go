package database

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/senonide/gopirest/internal/config"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"go.mongodb.org/mongo-driver/mongo/readpref"
)

const (
	maxConnIdleTimeSeconds = 30
)

// MongoDB represents the MongoDB connection manager
type MongoDB struct {
	client   *mongo.Client
	database *mongo.Database
	config   *config.Config
}

// NewMongoDB creates a new MongoDB connection manager
func NewMongoDB(cfg *config.Config) (*MongoDB, error) {
	ctx, cancel := context.WithTimeout(context.Background(), cfg.GetTimeout())
	defer cancel()

	clientOptions := options.Client().ApplyURI(cfg.GetMongoURI())

	clientOptions.SetMaxPoolSize(100)
	clientOptions.SetMinPoolSize(5)
	clientOptions.SetMaxConnIdleTime(maxConnIdleTimeSeconds * time.Second)
	clientOptions.SetServerSelectionTimeout(5 * time.Second)

	client, err := mongo.Connect(ctx, clientOptions)
	if err != nil {
		return nil, fmt.Errorf("failed to create MongoDB client: %w", err)
	}

	if err := client.Ping(ctx, readpref.Primary()); err != nil {
		return nil, fmt.Errorf("failed to ping MongoDB: %w", err)
	}

	log.Printf("Successfully connected to MongoDB at %s", cfg.Database.Host)

	return &MongoDB{
		client:   client,
		database: client.Database(cfg.Database.Name),
		config:   cfg,
	}, nil
}

// GetDatabase returns the MongoDB database instance
func (m *MongoDB) GetDatabase() *mongo.Database {
	return m.database
}

// GetClient returns the MongoDB client instance
func (m *MongoDB) GetClient() *mongo.Client {
	return m.client
}

// Close closes the MongoDB connection
func (m *MongoDB) Close(ctx context.Context) error {
	if m.client == nil {
		return nil
	}

	if err := m.client.Disconnect(ctx); err != nil {
		return fmt.Errorf("failed to disconnect from MongoDB: %w", err)
	}

	log.Println("MongoDB connection closed")
	return nil
}

// Ping tests the MongoDB connection
func (m *MongoDB) Ping(ctx context.Context) error {
	if m.client == nil {
		return fmt.Errorf("MongoDB client is not initialized")
	}

	return m.client.Ping(ctx, readpref.Primary())
}

// IsHealthy checks if the database connection is healthy
func (m *MongoDB) IsHealthy(ctx context.Context) bool {
	return m.Ping(ctx) == nil
}

// CreateIndexes creates necessary database indexes
func (m *MongoDB) CreateIndexes(ctx context.Context) error {
	// Create indexes for the posts collection
	postsCollection := m.database.Collection("posts")

	indexes := []mongo.IndexModel{
		{
			Keys:    map[string]int{"author": 1},
			Options: options.Index().SetName("author_1"),
		},
		{
			Keys:    map[string]int{"published": 1},
			Options: options.Index().SetName("published_1"),
		},
		{
			Keys:    map[string]int{"createdAt": -1},
			Options: options.Index().SetName("createdAt_-1"),
		},
		{
			Keys:    map[string]int{"tags": 1},
			Options: options.Index().SetName("tags_1"),
		},
	}

	_, err := postsCollection.Indexes().CreateMany(ctx, indexes)
	if err != nil {
		return fmt.Errorf("failed to create indexes: %w", err)
	}

	log.Println("Successfully created database indexes")
	return nil
}
