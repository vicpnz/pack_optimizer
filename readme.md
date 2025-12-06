# About this project

This is a web service that calculates the optimal combination of pack sizes to fulfill customer orders. The system ensures customers receive complete packs with the minimum number of items and fewest packs possible.

## The Problem

Customers order items in any quantity, but items ship in fixed pack sizes like 250, 500, 1000, 2000, and 5000. The challenge is finding the best pack combination that:

1. Uses only whole packs (can't break them open)
2. Sends the least total items to fulfill the order
3. Uses as few packs as possible (within rule 2)

For example, if someone orders 251 items, sending one 500-pack is better than two 250-packs because it sends fewer total items (500 vs 500).

## The Algorithm

I'm using dynamic programming with a bulk optimization strategy. The algorithm builds lookup tables that tell us the minimum number of packs needed for any quantity up to a threshold (usually around 100,000 items). For larger orders, it uses the biggest pack size for the bulk portion and optimizes the remainder.

## API

The service exposes three main endpoints:

**GET /api/health** - Shows server status, current load, and active configuration. Useful for monitoring.

**POST /api/calculate** - The main endpoint. Send it a JSON body with the number of items and optionally your pack sizes. It returns the optimal pack combination.

Example request:
```json
{
  "items": 251,
  "pack_sizes": [250, 500, 1000, 2000, 5000]
}
```

Example response:
```json
{
  "result": {
    "500": 1
  }
}
```

If you don't specify pack sizes, it uses the defaults from the server configuration.

## Running the Application

### With Docker

The easiest way to run everything is with Docker Compose:

```bash
docker-compose up --build
```

This starts both the API server on port 8080 and the React UI on port 3000. The API handles all the calculations while the UI gives you a friendly interface to interact with it.

### Configuration

Create a `.env` file in the project root to configure the server:

```bash
PORT=8080
LOG_ENABLED=true
MAX_CONCURRENT=5
DEFAULT_PACK_SIZES=250,500,1000,2000,5000
CALCULATION_TIMEOUT=3
```

The most important setting is `MAX_CONCURRENT`, which limits how many calculations can run simultaneously. This prevents the server from getting overwhelmed under heavy load. I've set it to 5 by default, which works well for most scenarios.

### Running Locally Without Docker

If you prefer to run it directly:

```bash
# Start the API server
go run ./cmd/server/main.go

# In another terminal, start the React UI
cd web/ui
npm install
npm start
```

The API will be at `http://localhost:8080` and the UI at `http://localhost:3000`.

## The Web UI

The React interface is pretty straightforward. You can add or remove pack sizes, enter the number of items you need, and hit calculate. The results show you exactly which packs to send and how many of each.

There's a server status indicator at the top that turns green when connected and red if the API is down. The UI also displays summary stats like total packs needed and total items being sent.

## Tests

I've written comprehensive unit tests for the optimizer algorithm. To run them:

```bash
# Run all tests
go test ./internal/pack_optimizer/

# Run with verbose output to see each test case
go test -v ./internal/pack_optimizer/

# Check test coverage
go test -cover ./internal/pack_optimizer/

# Run performance benchmarks
go test -bench=. ./internal/pack_optimizer/
```

The tests cover all the examples from the original requirements, edge cases like zero or negative items, different pack configurations, and large orders. There are also benchmarks to track performance.

The test suite includes about 50 test cases and should give you around 95% code coverage. If you make changes to the algorithm, running these tests will catch any regressions.

## Concurrency Control

One thing worth mentioning is the concurrency limiter. Pack calculations are CPU-intensive, especially for large orders. Without control, hundreds of simultaneous requests could overwhelm the server.

I implemented a semaphore pattern that limits concurrent calculations to 5 by default. If all slots are busy, new requests wait up to 3 seconds before timing out with a 503 error. This keeps the server stable under heavy load while still being responsive.

You can monitor this through the health endpoint, which shows how many calculation slots are in use at any given time.

## Performance

For typical requests, it takes 50-180 milliseconds including table creation. 
Large orders with millions of items benefit from bulk optimization and typically complete in the same amount of time.

## Logging

The server logs all requests, calculations, and errors with timestamps. You can disable logging by setting `LOG_ENABLED=false` in your environment or `.env` file, though I'd recommend keeping it on in development.

Logs show useful information like calculation timing, which pack sizes were used, and when the concurrency limiter kicks in.

## Project Structure

The code is organized into clean packages:

- `internal/pack_optimizer` - The core algorithm
- `internal/handler` - HTTP request handlers
- `internal/limiter` - Concurrency control
- `internal/config` - Configuration management
- `internal/logger` - Structured logging
- `web/ui` - React frontend

Everything in `internal` is private to this application. The API is defined by the HTTP handlers, and the UI communicates through standard REST calls.

## About the Dynamic Programming

I considered a greedy approach (always use the largest pack first), but it doesn't always give optimal results. For example, with packs of 250 and 500, ordering 251 items would give you two 250-packs with greedy, but one 500-pack is actually better.

Brute force would work but is way too slow for production use. Dynamic programming gives us both correctness and speed by building up solutions to smaller subproblems.

## Running Tests

```bash
# Run all tests
go test ./internal/pack_optimizer/

# Run with verbose output
go test -v ./internal/pack_optimizer/

# Run with coverage
go test -cover ./internal/pack_optimizer/

# Generate coverage report
go test -coverprofile=coverage.out ./internal/pack_optimizer/
go tool cover -html=coverage.out


# Run all benchmarks
go test -bench=. ./internal/pack_optimizer/

# Run specific benchmark
go test -bench=BenchmarkCalculate_Small ./internal/pack_optimizer/

# Run benchmarks with memory stats
go test -bench=. -benchmem ./internal/pack_optimizer/
```