#!/bin/bash

# MongoDB Integration Test Script for GopiRest API
# This script tests the MongoDB Docker Compose setup and API functionality

set -e

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# Configuration
API_URL="http://localhost:8080"
MONGO_URL="mongodb://gopirest_user:gopirest_password@localhost:27017/gopirest"
TIMEOUT=30

# Helper functions
log_info() {
    echo -e "${BLUE}[INFO]${NC} $1"
}

log_success() {
    echo -e "${GREEN}[SUCCESS]${NC} $1"
}

log_warning() {
    echo -e "${YELLOW}[WARNING]${NC} $1"
}

log_error() {
    echo -e "${RED}[ERROR]${NC} $1"
}

# Check if command exists
command_exists() {
    command -v "$1" >/dev/null 2>&1
}

# Wait for service to be ready
wait_for_service() {
    local url=$1
    local service_name=$2
    local max_attempts=30
    local attempt=1

    log_info "Waiting for $service_name to be ready..."

    while [ $attempt -le $max_attempts ]; do
        if curl -s -f "$url" >/dev/null 2>&1; then
            log_success "$service_name is ready!"
            return 0
        fi

        echo -n "."
        sleep 2
        attempt=$((attempt + 1))
    done

    log_error "$service_name failed to start within $((max_attempts * 2)) seconds"
    return 1
}

# Test MongoDB connection
test_mongodb_connection() {
    log_info "Testing MongoDB connection..."

    if command_exists mongosh; then
        if mongosh "$MONGO_URL" --quiet --eval "db.runCommand('ping')" >/dev/null 2>&1; then
            log_success "MongoDB connection successful"
            return 0
        else
            log_error "MongoDB connection failed"
            return 1
        fi
    elif command_exists mongo; then
        if mongo "$MONGO_URL" --quiet --eval "db.runCommand('ping')" >/dev/null 2>&1; then
            log_success "MongoDB connection successful"
            return 0
        else
            log_error "MongoDB connection failed"
            return 1
        fi
    else
        log_warning "MongoDB client not found, skipping direct connection test"
        return 0
    fi
}

# Test API endpoints
test_api_health() {
    log_info "Testing API health endpoint..."

    response=$(curl -s -w "%{http_code}" "$API_URL/health" -o /tmp/health_response.json)
    http_code="${response: -3}"

    if [ "$http_code" = "200" ]; then
        log_success "Health endpoint is working"
        cat /tmp/health_response.json | jq . 2>/dev/null || cat /tmp/health_response.json
        return 0
    else
        log_error "Health endpoint failed (HTTP $http_code)"
        return 1
    fi
}

test_post_operations() {
    log_info "Testing POST operations..."

    # Create a post
    post_data='{"title":"Test Post","content":"This is a test post created by the integration test","author":"Test Script","published":true}'

    response=$(curl -s -w "%{http_code}" -X POST "$API_URL/api/v1/posts" \
        -H "Content-Type: application/json" \
        -d "$post_data" \
        -o /tmp/create_response.json)

    http_code="${response: -3}"

    if [ "$http_code" = "201" ]; then
        log_success "Post creation successful"

        # Extract post ID for further tests
        if command_exists jq; then
            POST_ID=$(jq -r '.data.id' /tmp/create_response.json 2>/dev/null)
            log_info "Created post with ID: $POST_ID"
        else
            log_warning "jq not found, cannot extract post ID for further tests"
            POST_ID=""
        fi

        return 0
    else
        log_error "Post creation failed (HTTP $http_code)"
        cat /tmp/create_response.json 2>/dev/null || echo "No response body"
        return 1
    fi
}

test_get_operations() {
    log_info "Testing GET operations..."

    # Get all posts
    response=$(curl -s -w "%{http_code}" "$API_URL/api/v1/posts" -o /tmp/get_posts_response.json)
    http_code="${response: -3}"

    if [ "$http_code" = "200" ]; then
        log_success "Get all posts successful"

        if command_exists jq; then
            post_count=$(jq '.data.total' /tmp/get_posts_response.json 2>/dev/null)
            log_info "Total posts in database: $post_count"
        fi

        return 0
    else
        log_error "Get all posts failed (HTTP $http_code)"
        return 1
    fi
}

test_specific_post() {
    if [ -z "$POST_ID" ]; then
        log_warning "Skipping specific post test (no POST_ID available)"
        return 0
    fi

    log_info "Testing GET specific post..."

    response=$(curl -s -w "%{http_code}" "$API_URL/api/v1/posts/$POST_ID" -o /tmp/get_post_response.json)
    http_code="${response: -3}"

    if [ "$http_code" = "200" ]; then
        log_success "Get specific post successful"
        return 0
    else
        log_error "Get specific post failed (HTTP $http_code)"
        return 1
    fi
}

# Cleanup function
cleanup() {
    log_info "Cleaning up test data..."
    rm -f /tmp/*_response.json 2>/dev/null || true
}

# Main test execution
main() {
    log_info "Starting MongoDB and API integration tests..."

    # Check prerequisites
    if ! command_exists curl; then
        log_error "curl is required but not installed"
        exit 1
    fi

    if ! command_exists docker; then
        log_error "Docker is required but not installed"
        exit 1
    fi

    # Start services
    log_info "Starting Docker Compose services..."
    docker compose up -d

    # Wait for MongoDB to be ready
    log_info "Waiting for MongoDB to be ready..."
    sleep 10

    # Wait for API to be ready
    if ! wait_for_service "$API_URL/health" "GopiRest API"; then
        log_error "API failed to start, checking logs..."
        docker compose logs api
        exit 1
    fi

    # Run tests
    test_count=0
    passed_count=0

    tests=(
        "test_mongodb_connection"
        "test_api_health"
        "test_post_operations"
        "test_get_operations"
        "test_specific_post"
    )

    for test_func in "${tests[@]}"; do
        test_count=$((test_count + 1))
        echo
        if $test_func; then
            passed_count=$((passed_count + 1))
        fi
    done

    # Summary
    echo
    log_info "Test Summary:"
    log_info "Tests run: $test_count"
    log_success "Tests passed: $passed_count"

    if [ $passed_count -eq $test_count ]; then
        log_success "All tests passed! 🎉"
        exit_code=0
    else
        failed_count=$((test_count - passed_count))
        log_error "Tests failed: $failed_count"
        exit_code=1
    fi

    # Cleanup
    cleanup

    # Optionally stop services
    if [ "${KEEP_SERVICES:-}" != "true" ]; then
        log_info "Stopping Docker Compose services..."
        docker compose down
    else
        log_info "Keeping services running (KEEP_SERVICES=true)"
    fi

    exit $exit_code
}

# Handle script interruption
trap cleanup EXIT INT TERM

# Run main function
main "$@"
