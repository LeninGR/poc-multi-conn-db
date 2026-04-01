#!/bin/bash
set -e

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

echo -e "${GREEN}🚀 Starting POC Multi-Connection Database${NC}"

# Check if Docker is running
if ! docker info > /dev/null 2>&1; then
    echo -e "${RED}❌ Docker is not running. Please start Docker first.${NC}"
    exit 1
fi

# Function to handle cleanup on exit
cleanup() {
    echo -e "\n${YELLOW}⚠️  Shutting down...${NC}"
    docker-compose down
}

# Trap to cleanup on script exit
trap cleanup EXIT

# Start all services
echo -e "\n${GREEN}📦 Building and starting containers...${NC}"
docker-compose up --build

# Note: This will run until Ctrl+C
