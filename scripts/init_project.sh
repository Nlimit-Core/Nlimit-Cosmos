#!/bin/bash

# Initialize Tri-Phase Cosmos SDK Project

set -e

echo "🚀 Initializing Tri-Phase Cosmos SDK Project..."

# Check dependencies
echo "📦 Checking dependencies..."
command -v go >/dev/null 2>&1 || { echo "Go is required"; exit 1; }
command -v docker >/dev/null 2>&1 || { echo "Docker is required"; exit 1; }
command -v git >/dev/null 2>&1 || { echo "Git is required"; exit 1; }

echo "✅ All dependencies found"

# Download Go modules
echo "📥 Downloading Go modules..."
go mod download

# Build orchestrator
echo "🔨 Building orchestrator..."
mkdir -p bin
cd orchestrator && go build -o ../bin/orchestrator ./cmd
cd ..

echo "✅ Orchestrator built successfully"

# Start Docker services
echo "🐳 Starting Docker services..."
docker-compose up -d

# Wait for services to be ready
echo "⏳ Waiting for services to be ready..."
sleep 10

# Check health
echo "🏥 Checking health..."
curl -s http://localhost:8080/health | jq . || echo "Orchestrator not ready yet"

echo "✅ Project initialized successfully!"
echo ""
echo "🎉 Next steps:"
echo "  1. Check services: docker-compose ps"
echo "  2. View logs: docker-compose logs -f"
echo "  3. Test API: curl http://localhost:8080/health"
echo ""
