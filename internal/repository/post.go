package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/senonide/gopirest/internal/model"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// PostRepository defines the interface for post data operations
type PostRepository interface {
	Create(ctx context.Context, post *model.Post) error
	GetByID(ctx context.Context, id string) (*model.Post, error)
	GetAll(ctx context.Context, page, limit int) ([]*model.Post, int64, error)
	Update(ctx context.Context, id string, post *model.Post) error
	Delete(ctx context.Context, id string) error
	GetByAuthor(ctx context.Context, author string) ([]*model.Post, error)
	GetPublished(ctx context.Context, page, limit int) ([]*model.Post, int64, error)
}

// mongoPostRepository implements PostRepository using MongoDB
type mongoPostRepository struct {
	collection *mongo.Collection
	timeout    time.Duration
}

// NewPostRepository creates a new post repository
func NewPostRepository(db *mongo.Database, timeout time.Duration) PostRepository {
	return &mongoPostRepository{
		collection: db.Collection("posts"),
		timeout:    timeout,
	}
}

// Create creates a new post in the database
func (r *mongoPostRepository) Create(ctx context.Context, post *model.Post) error {
	ctx, cancel := context.WithTimeout(ctx, r.timeout)
	defer cancel()

	if post.ID.IsZero() {
		post.ID = primitive.NewObjectID()
	}

	result, err := r.collection.InsertOne(ctx, post)
	if err != nil {
		return fmt.Errorf("failed to create post: %w", err)
	}

	if oid, ok := result.InsertedID.(primitive.ObjectID); ok {
		post.ID = oid
	}

	return nil
}

// GetByID retrieves a post by its ID
func (r *mongoPostRepository) GetByID(ctx context.Context, id string) (*model.Post, error) {
	ctx, cancel := context.WithTimeout(ctx, r.timeout)
	defer cancel()

	objectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return nil, fmt.Errorf("invalid post ID: %w", err)
	}

	var post model.Post
	err = r.collection.FindOne(ctx, bson.M{"_id": objectID}).Decode(&post)
	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, fmt.Errorf("post not found")
		}
		return nil, fmt.Errorf("failed to get post: %w", err)
	}

	return &post, nil
}

// GetAll retrieves all posts with pagination
func (r *mongoPostRepository) GetAll(
	ctx context.Context, page, limit int,
) ([]*model.Post, int64, error) {
	ctx, cancel := context.WithTimeout(ctx, r.timeout)
	defer cancel()

	skip := (page - 1) * limit

	total, err := r.collection.CountDocuments(ctx, bson.M{})
	if err != nil {
		return nil, 0, fmt.Errorf("failed to count posts: %w", err)
	}

	findOptions := options.Find()
	findOptions.SetSkip(int64(skip))
	findOptions.SetLimit(int64(limit))
	findOptions.SetSort(bson.D{{Key: "createdAt", Value: -1}}) // Sort by newest first

	cursor, err := r.collection.Find(ctx, bson.M{}, findOptions)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to find posts: %w", err)
	}
	defer cursor.Close(ctx)

	var posts []*model.Post
	for cursor.Next(ctx) {
		var post model.Post
		if err := cursor.Decode(&post); err != nil {
			return nil, 0, fmt.Errorf("failed to decode post: %w", err)
		}
		posts = append(posts, &post)
	}

	if err := cursor.Err(); err != nil {
		return nil, 0, fmt.Errorf("cursor error: %w", err)
	}

	return posts, total, nil
}

// Update updates an existing post
func (r *mongoPostRepository) Update(ctx context.Context, id string, post *model.Post) error {
	ctx, cancel := context.WithTimeout(ctx, r.timeout)
	defer cancel()

	objectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return fmt.Errorf("invalid post ID: %w", err)
	}

	post.UpdatedAt = time.Now()

	update := bson.M{
		"$set": bson.M{
			"title":     post.Title,
			"content":   post.Content,
			"author":    post.Author,
			"tags":      post.Tags,
			"published": post.Published,
			"updatedAt": post.UpdatedAt,
		},
	}

	result, err := r.collection.UpdateOne(ctx, bson.M{"_id": objectID}, update)
	if err != nil {
		return fmt.Errorf("failed to update post: %w", err)
	}

	if result.MatchedCount == 0 {
		return fmt.Errorf("post not found")
	}

	return nil
}

// Delete deletes a post by ID
func (r *mongoPostRepository) Delete(ctx context.Context, id string) error {
	ctx, cancel := context.WithTimeout(ctx, r.timeout)
	defer cancel()

	objectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return fmt.Errorf("invalid post ID: %w", err)
	}

	result, err := r.collection.DeleteOne(ctx, bson.M{"_id": objectID})
	if err != nil {
		return fmt.Errorf("failed to delete post: %w", err)
	}

	if result.DeletedCount == 0 {
		return fmt.Errorf("post not found")
	}

	return nil
}

// GetByAuthor retrieves posts by author
func (r *mongoPostRepository) GetByAuthor(
	ctx context.Context, author string,
) ([]*model.Post, error) {
	ctx, cancel := context.WithTimeout(ctx, r.timeout)
	defer cancel()

	cursor, err := r.collection.Find(ctx, bson.M{"author": author})
	if err != nil {
		return nil, fmt.Errorf("failed to find posts by author: %w", err)
	}
	defer cursor.Close(ctx)

	var posts []*model.Post
	for cursor.Next(ctx) {
		var post model.Post
		if err := cursor.Decode(&post); err != nil {
			return nil, fmt.Errorf("failed to decode post: %w", err)
		}
		posts = append(posts, &post)
	}

	if err := cursor.Err(); err != nil {
		return nil, fmt.Errorf("cursor error: %w", err)
	}

	return posts, nil
}

// GetPublished retrieves only published posts with pagination
func (r *mongoPostRepository) GetPublished(
	ctx context.Context, page, limit int,
) ([]*model.Post, int64, error) {
	ctx, cancel := context.WithTimeout(ctx, r.timeout)
	defer cancel()

	skip := (page - 1) * limit
	filter := bson.M{"published": true}

	total, err := r.collection.CountDocuments(ctx, filter)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to count published posts: %w", err)
	}

	findOptions := options.Find()
	findOptions.SetSkip(int64(skip))
	findOptions.SetLimit(int64(limit))
	findOptions.SetSort(bson.D{{Key: "createdAt", Value: -1}}) // Sort by newest first

	cursor, err := r.collection.Find(ctx, filter, findOptions)
	if err != nil {
		return nil, 0, fmt.Errorf("failed to find published posts: %w", err)
	}
	defer cursor.Close(ctx)

	var posts []*model.Post
	for cursor.Next(ctx) {
		var post model.Post
		if err := cursor.Decode(&post); err != nil {
			return nil, 0, fmt.Errorf("failed to decode post: %w", err)
		}
		posts = append(posts, &post)
	}

	if err := cursor.Err(); err != nil {
		return nil, 0, fmt.Errorf("cursor error: %w", err)
	}

	return posts, total, nil
}
