package model

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// Post represents a blog post or article
type Post struct {
	ID        primitive.ObjectID `bson:"_id,omitempty" json:"id,omitempty"` //nolint:tagliatelle
	Title     string             `bson:"title" json:"title" binding:"required,min=1,max=200"`
	Content   string             `bson:"content" json:"content" binding:"required,min=1"`
	Author    string             `bson:"author" json:"author" binding:"required,min=1,max=100"`
	Tags      []string           `bson:"tags,omitempty" json:"tags,omitempty"`
	CreatedAt time.Time          `bson:"createdAt" json:"created_at"`
	UpdatedAt time.Time          `bson:"updatedAt" json:"updated_at"`
	Published bool               `bson:"published" json:"published"`
}

// CreatePostRequest represents the request payload for creating a post
type CreatePostRequest struct {
	Title     string   `json:"title" binding:"required,min=1,max=200"`
	Content   string   `json:"content" binding:"required,min=1"`
	Author    string   `json:"author" binding:"required,min=1,max=100"`
	Tags      []string `json:"tags,omitempty"`
	Published bool     `json:"published"`
}

// UpdatePostRequest represents the request payload for updating a post
type UpdatePostRequest struct {
	Title     *string  `json:"title,omitempty" binding:"omitempty,min=1,max=200"`
	Content   *string  `json:"content,omitempty" binding:"omitempty,min=1"`
	Author    *string  `json:"author,omitempty" binding:"omitempty,min=1,max=100"`
	Tags      []string `json:"tags,omitempty"`
	Published *bool    `json:"published,omitempty"`
}

// PostResponse represents the response payload for post operations
type PostResponse struct {
	ID        string    `json:"id"`
	Title     string    `json:"title"`
	Content   string    `json:"content"`
	Author    string    `json:"author"`
	Tags      []string  `json:"tags,omitempty"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Published bool      `json:"published"`
}

// ToResponse converts a Post model to PostResponse
func (p *Post) ToResponse() *PostResponse {
	return &PostResponse{
		ID:        p.ID.Hex(),
		Title:     p.Title,
		Content:   p.Content,
		Author:    p.Author,
		Tags:      p.Tags,
		CreatedAt: p.CreatedAt,
		UpdatedAt: p.UpdatedAt,
		Published: p.Published,
	}
}

// FromCreateRequest creates a Post from CreatePostRequest
func FromCreateRequest(req *CreatePostRequest) *Post {
	now := time.Now()
	return &Post{
		Title:     req.Title,
		Content:   req.Content,
		Author:    req.Author,
		Tags:      req.Tags,
		Published: req.Published,
		CreatedAt: now,
		UpdatedAt: now,
	}
}

// ApplyUpdate applies UpdatePostRequest to existing Post
func (p *Post) ApplyUpdate(req *UpdatePostRequest) {
	if req.Title != nil {
		p.Title = *req.Title
	}
	if req.Content != nil {
		p.Content = *req.Content
	}
	if req.Author != nil {
		p.Author = *req.Author
	}
	if req.Tags != nil {
		p.Tags = req.Tags
	}
	if req.Published != nil {
		p.Published = *req.Published
	}
	p.UpdatedAt = time.Now()
}

// PostsResponse represents the response for multiple posts
type PostsResponse struct {
	Posts []PostResponse `json:"posts"`
	Total int            `json:"total"`
	Page  int            `json:"page"`
	Limit int            `json:"limit"`
}
