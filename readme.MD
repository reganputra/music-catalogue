# Music Catalogue API

A comprehensive music catalogue API that integrates with Spotify's external API to provide music search, recommendations, and user preference management.

## Technologies

- **GORM** - ORM library for database operations
- **Gin** - HTTP web framework for Go
- **PostgreSQL** - Primary database with Docker support
- **Mockgen** - Mock generation for testing
- **Spotify Web API** - External API integration for music data

## Features

### ✅ Implemented
- **User Authentication**
  - Sign Up
  - Login with JWT token generation

### 🚧 Planned Features
- **Spotify Integration**
  - Music search via Spotify API
  - Get music recommendations
  - Like/Dislike functionality for tracks
  - User preference tracking

## API Endpoints

### Authentication

#### Sign Up
Creates a new user account.

**Endpoint:** `POST /users/register`

**Request Body:**
```json
{
  "email": "user@example.com",
  "username": "username",
  "password": "securepassword"
}
```

**Response:**
- `200 OK` - User created successfully
- `400 Bad Request` - Invalid input data
- `409 Conflict` - User already exists

#### Login
Authenticates a user and returns a JWT token.

**Endpoint:** `POST /users/login`

**Request Body:**
```json
{
  "email": "user@example.com",
  "password": "securepassword"
}
```

**Response:**
```json
{
  "accessToken": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."
}
```

**Status Codes:**
- `200 OK` - Login successful
- `400 Bad Request` - Invalid credentials
- `401 Unauthorized` - Authentication failed

### Spotify Integration (Planned)

#### Search Music
Search for tracks, artists, or albums using Spotify's database.

**Endpoint:** `GET /spotify/search`

**Query Parameters:**
- `q` (required) - Search query
- `type` (required) - Search type: `track`, `artist`, `album`, or `all`
- `limit` (optional) - Number of results (default: 20, max: 50)
- `offset` (optional) - Pagination offset (default: 0)

**Headers:**
```
Authorization: Bearer <jwt_token>
```

**Response:**
```json
{
  "tracks": [
    {
      "id": "spotify_track_id",
      "name": "Track Name",
      "artists": ["Artist Name"],
      "album": "Album Name",
      "preview_url": "https://preview.url",
      "external_url": "https://open.spotify.com/track/id"
    }
  ],
  "total": 100,
  "limit": 20,
  "offset": 0
}
```

#### Get Recommendations
Get personalized music recommendations based on user preferences.

**Endpoint:** `GET /spotify/recommendations`

**Headers:**
```
Authorization: Bearer <jwt_token>
```

**Query Parameters:**
- `seed_genres` (optional) - Comma-separated list of genres
- `seed_artists` (optional) - Comma-separated list of artist IDs
- `seed_tracks` (optional) - Comma-separated list of track IDs
- `limit` (optional) - Number of recommendations (default: 20, max: 100)

**Response:**
```json
{
  "tracks": [
    {
      "id": "spotify_track_id",
      "name": "Track Name",
      "artists": ["Artist Name"],
      "album": "Album Name",
      "preview_url": "https://preview.url",
      "external_url": "https://open.spotify.com/track/id"
    }
  ]
}
```

#### Like Track
Mark a track as liked by the user.

**Endpoint:** `POST /tracks/:trackId/like`

**Headers:**
```
Authorization: Bearer <jwt_token>
```

**Response:**
- `200 OK` - Track liked successfully
- `404 Not Found` - Track not found
- `401 Unauthorized` - Invalid token

#### Dislike Track
Mark a track as disliked by the user.

**Endpoint:** `POST /tracks/:trackId/dislike`

**Headers:**
```
Authorization: Bearer <jwt_token>
```

**Response:**
- `200 OK` - Track disliked successfully
- `404 Not Found` - Track not found
- `401 Unauthorized` - Invalid token

#### Get User Preferences
Retrieve user's liked and disliked tracks.

**Endpoint:** `GET /user/preferences`

**Headers:**
```
Authorization: Bearer <jwt_token>
```

**Response:**
```json
{
  "liked_tracks": [
    {
      "id": "spotify_track_id",
      "name": "Track Name",
      "artists": ["Artist Name"],
      "liked_at": "2025-08-16T10:50:00Z"
    }
  ],
  "disliked_tracks": [
    {
      "id": "spotify_track_id",
      "name": "Track Name",
      "artists": ["Artist Name"],
      "disliked_at": "2025-08-16T10:45:00Z"
    }
  ]
}
```

## Setup and Installation

### Prerequisites
- Go 1.19 or higher
- Docker and Docker Compose
- PostgreSQL (via Docker)
- Spotify Developer Account (for API credentials)

### Environment Configuration

1. **Database Setup**
   ```yaml
   # internal/configs/config.yaml
   service:
     port: ":8080"
     secretJWT: "YjllZTQ4ODUtNWRlYS00N2MwLTgwMWUtYzUzYjE2OWFlMGQ2"
   
   database:
     dataSourceName: "postgres://admin:root@localhost:5432/music_catalogue?sslmode=disable"
   
   # Add Spotify API configuration
   spotify:
     clientId: "your_spotify_client_id"
     clientSecret: "your_spotify_client_secret"
     redirectURI: "http://localhost:8080/callback"
   ```

2. **Spotify API Setup**
   - Go to [Spotify Developer Dashboard](https://developer.spotify.com/dashboard)
   - Create a new application
   - Copy Client ID and Client Secret
   - Add redirect URI: `http://localhost:8080/callback`

### Running the Application

1. **Start PostgreSQL with Docker**
   ```bash
   docker-compose up -d
   ```

2. **Install Dependencies**
   ```bash
   go mod tidy
   ```

3. **Run Database Migrations**
   The application automatically runs migrations on startup.

4. **Start the Server**
   ```bash
   go run cmd/main.go
   ```

   The server will start on `http://localhost:8080`

### Docker Setup

```yaml
# docker-compose.yaml
version: '3.8'
services:
  postgres:
    image: postgres:15
    container_name: music_catalogue_db
    environment:
      POSTGRES_USER: admin
      POSTGRES_PASSWORD: root
      POSTGRES_DB: music_catalogue
    ports:
      - "5432:5432"
    volumes:
      - postgres_data:/var/lib/postgresql/data

volumes:
  postgres_data:
```

## Testing

### Running Tests
```bash
# Run all tests
go test ./...

# Run tests with coverage
go test -cover ./...

# Run specific package tests
go test ./internal/handler/users/...
```

### Mock Generation
Generate mocks for testing:
```bash
go generate ./...
```

## Database Schema

### Users Table
```sql
CREATE TABLE users (
    id SERIAL PRIMARY KEY,
    email VARCHAR(255) UNIQUE NOT NULL,
    username VARCHAR(255) UNIQUE NOT NULL,
    password VARCHAR(255) NOT NULL,
    created_by VARCHAR(255) NOT NULL,
    updated_by VARCHAR(255) NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP
);
```

### User Preferences Table (Planned)
```sql
CREATE TABLE user_preferences (
    id SERIAL PRIMARY KEY,
    user_id INTEGER REFERENCES users(id),
    spotify_track_id VARCHAR(255) NOT NULL,
    track_name VARCHAR(255) NOT NULL,
    artists TEXT[] NOT NULL,
    preference_type VARCHAR(20) NOT NULL, -- 'like' or 'dislike'
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
```

## Error Handling

The API uses standard HTTP status codes:

- `200 OK` - Success
- `201 Created` - Resource created successfully
- `400 Bad Request` - Invalid request data
- `401 Unauthorized` - Authentication required
- `403 Forbidden` - Insufficient permissions
- `404 Not Found` - Resource not found
- `409 Conflict` - Resource already exists
- `500 Internal Server Error` - Server error

Error responses follow this format:
```json
{
  "error": "Error message description",
  "code": "ERROR_CODE",
  "timestamp": "2025-08-16T10:50:00Z"
}
```

## Security

- JWT tokens for authentication
- Password hashing using bcrypt
- Input validation and sanitization
- SQL injection prevention via GORM
- Rate limiting (planned)
- CORS configuration (planned)

## Contributing

1. Fork the repository
2. Create a feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add some amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

## License

This project is licensed under the MIT License - see the LICENSE file for details.

## API Testing with cURL

### Authentication Examples

**Sign Up:**
```bash
curl -X POST http://localhost:8080/users/register \
  -H "Content-Type: application/json" \
  -d '{
    "email": "test@example.com",
    "username": "testuser",
    "password": "securepassword123"
  }'
```

**Login:**
```bash
curl -X POST http://localhost:8080/users/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "test@example.com",
    "password": "securepassword123"
  }'
```

### Spotify Integration Examples (Planned)

**Search for music:**
```bash
curl -X GET "http://localhost:8080/spotify/search?q=bohemian%20rhapsody&type=track" \
  -H "Authorization: Bearer YOUR_JWT_TOKEN"
```

**Get recommendations:**
```bash
curl -X GET "http://localhost:8080/spotify/recommendations?seed_genres=rock,pop&limit=10" \
  -H "Authorization: Bearer YOUR_JWT_TOKEN"
```

**Like a track:**
```bash
curl -X POST http://localhost:8080/tracks/4uLU6hMCjMI75M1A2tKUQC/like \
  -H "Authorization: Bearer YOUR_JWT_TOKEN"
```

---

*This documentation covers both implemented and planned features. The Spotify integration features are currently in development.*