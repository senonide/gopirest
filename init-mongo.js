// MongoDB initialization script for gopirest database
db = db.getSiblingDB('gopirest');

// Create a user for the gopirest database
db.createUser({
  user: 'gopirest_user',
  pwd: 'gopirest_password',
  roles: [
    {
      role: 'readWrite',
      db: 'gopirest'
    }
  ]
});

// Create posts collection with some sample data
db.createCollection('posts');

// Insert sample posts
db.posts.insertMany([
  {
    title: 'Welcome to GopiRest API',
    content: 'This is a sample post created during database initialization.',
    author: 'System',
    createdAt: new Date()
  },
  {
    title: 'Getting Started with MongoDB',
    content: 'Learn how to use MongoDB with Go and Gin framework.',
    author: 'Developer',
    createdAt: new Date()
  }
]);

print('Database gopirest initialized with sample data');
