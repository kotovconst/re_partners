# RE Partners - Packing Service Solution

## Software Engineering Challenge Submission

A production-ready REST API service that calculates the optimal number of packs needed to fulfill orders, minimizing both the number of packs used and excess items.

## Problem Statement

Given a set of available pack sizes (250, 500, 1000, 2000, 5000) and a number of items to order, the service calculates the optimal combination of packs that:
1. Ships at least the requested number of items
2. Minimizes excess items
3. Minimizes the number of packs used

## Quick Start

### Using Docker (Recommended)

```bash
# Start the service with PostgreSQL
docker-compose up

# The API will be available at http://localhost:8080
# The UI will be available at http://localhost:8080/
```

### Local Development

```bash
# Install dependencies
go mod download

# Set up database
createdb packing_service
psql -d packing_service -f db/schema/packing_schema.sql

# Run the service
go run cmd/server/main.go

# Or use Make
make run
```

## Web Interface

The application includes a beautiful web UI accessible at `http://localhost:8080/` that provides:
- Visual display of available pack sizes
- Interactive calculator for optimal pack combinations
- Quick example buttons for testing
- Real-time calculation results with statistics

## API Endpoints

### 1. Get Available Pack Sizes

```http
GET /api/v1/packs/sizes
```

**Response:**
```json
{
  "pack_sizes": [5000, 2000, 1000, 500, 250]
}
```

### 2. Calculate Optimal Packs

```http
POST /api/v1/packs/calculate
Content-Type: application/json

{
  "items_ordered": 12001
}
```

**Response:**
```json
{
  "items_ordered": 12001,
  "packs": [
    {"size": 5000, "quantity": 2},
    {"size": 2000, "quantity": 1},
    {"size": 250, "quantity": 1}
  ],
  "summary": {
    "total_packs": 4,
    "total_items": 12250,
    "excess_items": 249,
    "packs_string": "2 x 5000, 1 x 2000, 1 x 250"
  }
}
```

### 3. Calculate Packs (URL Parameter)

```http
GET /api/v1/packs/calculate/12001
```

Returns the same response as the POST endpoint.

### 4. Health Check

```http
GET /health
```

## Solution Examples

| Items Ordered | Optimal Solution | Total Items | Excess | Why Optimal |
|---------------|------------------|-------------|--------|-------------|
| 1 | 1 × 250 | 250 | 249 | Smallest available pack |
| 250 | 1 × 250 | 250 | 0 | Exact match |
| 251 | 1 × 500 | 500 | 249 | Better than 2 × 250 (fewer packs) |
| 501 | 1 × 500, 1 × 250 | 750 | 249 | Minimal excess |
| 750 | 1 × 500, 1 × 250 | 750 | 0 | Exact match |
| 12001 | 2 × 5000, 1 × 2000, 1 × 250 | 12250 | 249 | Optimal combination |

## Architecture

The solution follows Clean Architecture principles:

```
re_partners/
├── cmd/server/          # Application entry point
├── internal/
│   ├── core/           # Business logic
│   │   ├── domain/     # Core entities and algorithms
│   │   ├── ports/      # Interface definitions
│   │   └── services/   # Business services
│   ├── adapters/       # Infrastructure
│   │   └── postgres/   # Database implementation
│   └── handlers/       # HTTP handlers
├── public/             # Web UI files
├── db/                 # Database schema
├── docker-compose.yml  # Docker configuration
├── Dockerfile          # Container definition
├── Makefile           # Build commands
└── README.md
```

## Algorithm

The packing algorithm uses a sophisticated approach:

1. **Exact Match Search**: Attempts to find combinations that exactly match the requested items
2. **Minimal Excess Optimization**: If no exact match, finds the solution with minimal excess
3. **Pack Count Optimization**: Among equal-excess solutions, prefers fewer packs

### Algorithm Complexity
- Time Complexity: O(n × m) where n = items, m = pack sizes
- Space Complexity: O(n) for memoization

The algorithm implementation can be found in `internal/core/domain/pack.go`.

## Testing

```bash
# Run all tests
make test

# Run with coverage
make test-coverage

# View coverage report
open coverage.html
```

### Test Coverage

The solution includes comprehensive tests covering:
- All examples from requirements
- Edge cases (1 item, exact matches, large orders)
- Invalid inputs (negative, zero)
- Algorithm correctness
- HTTP handlers
- Database operations

## Development

### Available Make Commands

```bash
make help           # Show all commands
make run           # Run the application
make test          # Run tests
make build         # Build binary
make docker-build  # Build Docker image
make docker-run    # Run with Docker
make fmt           # Format code
make lint          # Run linter
make db-setup      # Setup database
make db-reset      # Reset database
```

### Project Structure Details

- **Domain Layer** (`internal/core/domain/`): Core packing algorithm
- **Service Layer** (`internal/core/services/`): Business logic orchestration
- **Repository Layer** (`internal/adapters/postgres/`): Data persistence
- **Handler Layer** (`internal/handlers/`): HTTP request handling
- **Web UI** (`public/`): Interactive web interface

## Configuration

### Environment Variables

Environment variables (see `.env.example`):
- `DATABASE_URL`: PostgreSQL connection string (default: `postgres://postgres:postgres@localhost:5432/packing_service?sslmode=disable`)
- `PORT`: Server port (default: 8080)

### Pack Sizes

Default pack sizes are: 250, 500, 1000, 2000, 5000

These can be modified in the database:
```sql
-- Add a new pack size
INSERT INTO pack_sizes (size) VALUES (750);

-- Deactivate a pack size
UPDATE pack_sizes SET is_active = false WHERE size = 1000;
```

Or programmatically via service:
```go
packService.AddPackSize(ctx, 750)
```

## Performance

- Response time: < 10ms for typical calculations
- Supports concurrent requests
- Database connection pooling
- Database audit trail for all calculations
- Efficient algorithm with memoization

## Technologies Used

- **Go 1.20+**: Programming language
- **Gin**: HTTP web framework
- **PostgreSQL 12+**: Database
- **Docker**: Containerization
- **Clean Architecture**: Software design pattern
- **HTML/CSS/JavaScript**: Web UI

## Solution Highlights

✅ **Correctness**: Handles all test cases correctly
✅ **Efficiency**: Optimal algorithm with minimal complexity
✅ **Production Ready**: Error handling, logging, database persistence
✅ **Clean Code**: Follows Go best practices and Clean Architecture
✅ **Well Tested**: Comprehensive test coverage
✅ **Documented**: Clear API documentation and code comments
✅ **User Interface**: Interactive web UI for easy testing
✅ **Containerized**: Docker support for easy deployment

## API Documentation

Additional API documentation can be found in `API_ENDPOINTS.md`.

## License

MIT License

## Contact

For questions about this solution: engineering@repartners.com

---

**Author**: RE Partners Engineering Challenge Submission
**Date**: March 2024
**Version**: 1.0.0