package service

import (
	"context"
	"fmt"
	"strconv"

	"github.com/senonide/gopirest/internal/model"
	"github.com/senonide/gopirest/internal/repository"
)

const (
	maxTitleLength  = 200
	maxAuthorLength = 100
	maxTagLength    = 50
	maxTagsCount    = 10
)

// PostService defines the interface for post business logic
type PostService interface {
	CreatePost(ctx context.Context, req *model.CreatePostRequest) (*model.PostResponse, error)
	GetPost(ctx context.Context, id string) (*model.PostResponse, error)
	GetPosts(ctx context.Context, page, limit int) (*model.PostsResponse, error)
	GetPublishedPosts(ctx context.Context, page, limit int) (*model.PostsResponse, error)
	UpdatePost(
		ctx context.Context, id string, req *model.UpdatePostRequest,
	) (*model.PostResponse, error)
	DeletePost(ctx context.Context, id string) error
	GetPostsByAuthor(ctx context.Context, author string) ([]*model.PostResponse, error)
}

// postService implements PostService
type postService struct {
	postRepo repository.PostRepository
}

// NewPostService creates a new post service
func NewPostService(postRepo repository.PostRepository) PostService {
	return &postService{
		postRepo: postRepo,
	}
}

// CreatePost creates a new post
func (s *postService) CreatePost(
	ctx context.Context, req *model.CreatePostRequest,
) (*model.PostResponse, error) {
	if err := s.validateCreateRequest(req); err != nil {
		return nil, fmt.Errorf("validation failed: %w", err)
	}

	post := model.FromCreateRequest(req)

	if err := s.postRepo.Create(ctx, post); err != nil {
		return nil, fmt.Errorf("failed to create post: %w", err)
	}

	return post.ToResponse(), nil
}

// GetPost retrieves a post by ID
func (s *postService) GetPost(ctx context.Context, id string) (*model.PostResponse, error) {
	if id == "" {
		return nil, fmt.Errorf("post ID cannot be empty")
	}

	post, err := s.postRepo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get post: %w", err)
	}

	return post.ToResponse(), nil
}

// GetPosts retrieves all posts with pagination
func (s *postService) GetPosts(ctx context.Context, page, limit int) (*model.PostsResponse, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 10
	}

	posts, total, err := s.postRepo.GetAll(ctx, page, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to get posts: %w", err)
	}

	postResponses := make([]model.PostResponse, 0, len(posts))
	for _, post := range posts {
		postResponses = append(postResponses, *post.ToResponse())
	}

	return &model.PostsResponse{
		Posts: postResponses,
		Total: int(total),
		Page:  page,
		Limit: limit,
	}, nil
}

// GetPublishedPosts retrieves only published posts with pagination
func (s *postService) GetPublishedPosts(
	ctx context.Context, page, limit int,
) (*model.PostsResponse, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 10
	}

	posts, total, err := s.postRepo.GetPublished(ctx, page, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to get published posts: %w", err)
	}

	postResponses := make([]model.PostResponse, 0, len(posts))
	for _, post := range posts {
		postResponses = append(postResponses, *post.ToResponse())
	}

	return &model.PostsResponse{
		Posts: postResponses,
		Total: int(total),
		Page:  page,
		Limit: limit,
	}, nil
}

// UpdatePost updates an existing post
func (s *postService) UpdatePost(
	ctx context.Context, id string, req *model.UpdatePostRequest,
) (*model.PostResponse, error) {
	if id == "" {
		return nil, fmt.Errorf("post ID cannot be empty")
	}

	if err := s.validateUpdateRequest(req); err != nil {
		return nil, fmt.Errorf("validation failed: %w", err)
	}

	existingPost, err := s.postRepo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("failed to get existing post: %w", err)
	}

	existingPost.ApplyUpdate(req)

	if err := s.postRepo.Update(ctx, id, existingPost); err != nil {
		return nil, fmt.Errorf("failed to update post: %w", err)
	}

	return existingPost.ToResponse(), nil
}

// DeletePost deletes a post by ID
func (s *postService) DeletePost(ctx context.Context, id string) error {
	if id == "" {
		return fmt.Errorf("post ID cannot be empty")
	}

	if err := s.postRepo.Delete(ctx, id); err != nil {
		return fmt.Errorf("failed to delete post: %w", err)
	}

	return nil
}

// GetPostsByAuthor retrieves posts by author
func (s *postService) GetPostsByAuthor(
	ctx context.Context, author string,
) ([]*model.PostResponse, error) {
	if author == "" {
		return nil, fmt.Errorf("author cannot be empty")
	}

	posts, err := s.postRepo.GetByAuthor(ctx, author)
	if err != nil {
		return nil, fmt.Errorf("failed to get posts by author: %w", err)
	}

	postResponses := make([]*model.PostResponse, 0, len(posts))
	for _, post := range posts {
		postResponses = append(postResponses, post.ToResponse())
	}

	return postResponses, nil
}

// validateCreateRequest validates create post request
func (s *postService) validateCreateRequest(req *model.CreatePostRequest) error {
	if req == nil {
		return fmt.Errorf("request cannot be nil")
	}

	if req.Title == "" {
		return fmt.Errorf("title is required")
	}

	if len(req.Title) > maxTitleLength {
		return fmt.Errorf("title cannot exceed %d characters", maxTitleLength)
	}

	if req.Content == "" {
		return fmt.Errorf("content is required")
	}

	if req.Author == "" {
		return fmt.Errorf("author is required")
	}

	if len(req.Author) > maxAuthorLength {
		return fmt.Errorf("author cannot exceed %d characters", maxAuthorLength)
	}

	// Validate tags
	if len(req.Tags) > maxTagsCount {
		return fmt.Errorf("cannot have more than %d tags", maxTagsCount)
	}

	for _, tag := range req.Tags {
		if len(tag) > maxTagLength {
			return fmt.Errorf("tag cannot exceed %d characters", maxTagLength)
		}
	}

	return nil
}

// validateUpdateRequest validates update post request
func (s *postService) validateUpdateRequest(req *model.UpdatePostRequest) error {
	if req == nil {
		return fmt.Errorf("request cannot be nil")
	}

	if req.Title != nil {
		if *req.Title == "" {
			return fmt.Errorf("title cannot be empty")
		}
		if len(*req.Title) > maxTitleLength {
			return fmt.Errorf("title cannot exceed %d characters", maxTitleLength)
		}
	}

	if req.Content != nil && *req.Content == "" {
		return fmt.Errorf("content cannot be empty")
	}

	if req.Author != nil {
		if *req.Author == "" {
			return fmt.Errorf("author cannot be empty")
		}
		if len(*req.Author) > maxAuthorLength {
			return fmt.Errorf("author cannot exceed %d characters", maxAuthorLength)
		}
	}

	if req.Tags != nil {
		if len(req.Tags) > maxTagsCount {
			return fmt.Errorf("cannot have more than %d tags", maxTagsCount)
		}

		for _, tag := range req.Tags {
			if len(tag) > maxTagLength {
				return fmt.Errorf("tag cannot exceed %d characters", maxTagLength)
			}
		}
	}

	return nil
}

// ParsePaginationParams parses pagination parameters from strings
func ParsePaginationParams(pageStr, limitStr string) (page, limit int) {
	page = 1
	limit = 10

	if pageStr != "" {
		if p, err := strconv.Atoi(pageStr); err == nil && p > 0 {
			page = p
		}
	}

	if limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil && l > 0 && l <= 100 {
			limit = l
		}
	}

	return page, limit
}
