# Challenges Backend

A Go-based REST API server with JWT authentication and file upload functionality.

## Features

### 1. JWT Authentication (HS256)
- **Register**: Create new user account with username and password
- **Login**: Authenticate and receive JWT access token and refresh token
- **Token Revocation**: Force logout mechanism using `ForceReloginUntil` timestamp
- **Refresh Token**: Rotate tokens with reuse detection for security

### 2. File Upload API
- **Upload Endpoint**: `POST /auth/upload`
- **Authorization**: Protected route requiring valid JWT token
- **Validation**: 
  - File size limit: 8MB
  - Content type: Only images (JPEG, PNG, GIF)
  - Form field name: `data`
- **Storage**: Files saved to `/tmp` (configurable via `STORAGE_PATH`)
- **Metadata**: File information stored in PostgreSQL database

## Tech Stack

- **Language**: Go 1.25
- **Web Framework**: Gin
- **Database**: PostgreSQL with GORM
- **Authentication**: JWT (HS256)
- **Password Hashing**: bcrypt

## Prerequisites

- Go 1.25 or higher
- PostgreSQL 15 or higher
- Docker and Docker Compose (optional, for containerized setup)

## Environment Variables

A `.env` file is already included in the repository with development values. You can use it as-is or modify it for your needs.

**For Production**: Change the `JWT_SECRET` to a strong, randomly generated key:
```bash
openssl rand -base64 64
```

The default `.env` file contains:
- Development database credentials
- Development JWT secret (change in production!)
- Default file upload settings

### File Size Configuration

`MAX_FILE_SIZE` must be specified in **bytes** as a plain integer (no expressions allowed):

```env
# Examples:
MAX_FILE_SIZE=1048576        # 1MB (1024 * 1024 bytes)
MAX_FILE_SIZE=5242880        # 5MB (5 * 1024 * 1024 bytes)
MAX_FILE_SIZE=8388608        # 8MB (8 * 1024 * 1024 bytes) - Default
MAX_FILE_SIZE=10485760       # 10MB (10 * 1024 * 1024 bytes)
```

**Note**: You cannot use expressions like `1024 * 1024` in `.env` files. Calculate the value first and use the result.

## Running the Application

### Option 1: Using Docker Compose (Recommended)

1. Create `.env` file with your configuration
2. Run:
```bash
docker-compose up --build
```

The application will be available at `http://localhost:8080`

### Option 2: Local Development

1. Install dependencies:
```bash
go mod download
```

2. Start PostgreSQL database (or use existing instance)

3. Create `.env` file with your configuration

4. Run the application:
```bash
go run cmd/main.go
```

The application will be available at `http://localhost:8080`

## API Endpoints

### Public Endpoints

- `POST /register` - Register new user
  ```json
  {
    "username": "user123",
    "password": "password123"
  }
  ```

- `POST /login` - Login and get access token
  ```json
  {
    "username": "user123",
    "password": "password123"
  }
  ```
  Response:
  ```json
  {
    "access_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."
  }
  ```
  Refresh token is set as HTTP-only cookie.

- `POST /refresh` - Refresh access token using refresh token cookie

### Protected Endpoints (Require Authorization Header: `Bearer <access_token>`)

- `POST /auth/upload` - Upload image file
  - Form field: `data` (file input)
  - Content-Type: `multipart/form-data`
  - Response:
  ```json
  {
    "message": "Upload successful",
    "file": {
      "id": 1,
      "file_name": "image.jpg",
      "content_type": "image/jpeg",
      "size": 123456,
      "path": "/tmp/uuid.jpg",
      "uploaded_by": 1,
      "created_at": "2024-01-01T00:00:00Z"
    }
  }
  ```

- `POST /auth/logout` - Logout and revoke all tokens

## Database Schema

The application uses GORM AutoMigrate to create tables:
- `users` - User accounts
- `user_tokens` - Refresh token management with family tracking
- `file_metadata` - Uploaded file information

## Security Features

- **Password Hashing**: bcrypt with default cost
- **JWT Security**: HS256 signing with configurable secret
- **Token Rotation**: Refresh token rotation with reuse detection
- **Force Relogin**: Immediate token revocation mechanism
- **HTTP-Only Cookies**: Refresh tokens stored in secure cookies
- **Input Validation**: File size, type, and content validation

## Project Structure

```
challenges-backend/
├── cmd/
│   └── main.go              # Application entry point
├── internal/
│   ├── config/              # Configuration management
│   ├── handlers/            # HTTP handlers
│   ├── middlewares/         # Auth and error handling
│   ├── models/              # Data models
│   ├── repository/         # Database operations
│   ├── services/            # Business logic
│   └── utils/               # Utility functions (JWT, etc.)
├── assets/                  # Static files (HTML test page)
├── docker-compose.yml       # Docker Compose configuration
├── DockerFile              # Docker build file
└── go.mod                  # Go dependencies
```

## Testing

A test HTML page is available at `http://localhost:8080` for manual testing of all endpoints.

## Notes

- The application uses a layered architecture (Handler → Service → Repository)
- Error handling is centralized through middleware
- Environment variables are used for all configuration
- Database migrations run automatically on startup

## License

This project is part of a coding challenge/assessment.

