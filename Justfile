set dotenv-load

default: build

setup:
    go mod tidy
    go fix ./...

tidy:
    go mod tidy

fix:
    go fix ./...

build:
    go build ./...

align:
    go tool betteralign ./...

verify-work:
    go build ./...
    go vet ./...

run *args:
    go run ./cmd/downloader {{args}}

run-tui *args:
    go run ./cmd/tui {{args}}

docker-build:
    docker build -t awair-downloader .

docker-build-dev:
    docker build -f Dockerfile.dev -t awair-downloader-dev .

docker-run *args:
    docker run --env-file .env awair-downloader {{args}}

docker-run-dev *args:
    docker run --env-file .env awair-downloader-dev {{args}}

db-tail db="awair.db":
    sqlite3 -column -header {{db}} "SELECT * FROM readings ORDER BY timestamp DESC LIMIT 10"

compose-up:
    docker compose up -d --build

compose-down:
    docker compose down

compose-logs:
    docker compose logs -f downloader

pg-tail:
    docker compose exec postgres sh -c 'psql -U "$POSTGRES_USER" -d "$POSTGRES_DB" -c "SELECT * FROM readings ORDER BY timestamp DESC LIMIT 10"'
