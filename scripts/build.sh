#!/bin/bash

# Build script for CloudTemp Monitor

set -e

echo "Building CloudTemp Monitor..."

# Build backend
echo "Building backend..."
cd backend
go mod download
go build -o ../bin/backend main.go
cd ..

# Build lambda
echo "Building lambda..."
cd lambda/aws
go mod download
GOOS=linux GOARCH=amd64 go build -o ../../bin/lambda main.go
cd ../..

# Build frontend
echo "Building frontend..."
cd frontend
npm install
npm run build
cd ..

echo "Build complete!"
echo "Backend binary: bin/backend"
echo "Lambda binary: bin/lambda"
echo "Frontend build: frontend/dist"
