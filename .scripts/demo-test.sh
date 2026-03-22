#!/bin/bash
set -e

cd "$(dirname "$0")/.."

echo "Building API..."
go build -o todo-api .

echo "Starting API server..."
./todo-api &
API_PID=$!

cleanup() {
    echo "Stopping API server..."
    kill $API_PID 2>/dev/null || true
    rm -f todos.db
}
trap cleanup EXIT

echo "Waiting for server to start..."
sleep 2

mkdir -p reports

echo "Running Schemathesis tests..."
docker run --network host \
    -v "$(pwd)/openapi.yaml:/app/openapi.yaml" \
    -v "$(pwd)/reports:/app/reports" \
    ghcr.io/schemathesis/schemathesis:stable \
    run -w auto /app/openapi.yaml --url http://localhost:8080 \
    --report junit \
    --report-junit-path /app/reports/junit.xml \
    --coverage-format html \
    --coverage-report-html-path /app/reports/coverage.html

echo ""
echo "Reports saved to ./reports/"
echo "  - reports/coverage.html  (open in browser)"
echo "  - reports/junit.xml       (CI/CD integration)"
