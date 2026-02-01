#!/bin/bash

# Build Lambda function for AWS deployment

set -e

echo "Building Lambda function..."

cd lambda/aws

# Download dependencies
go mod download

# Build for Linux
GOOS=linux GOARCH=amd64 go build -o main main.go

# Create zip file
zip -j function.zip main

# Cleanup
rm main

echo "Lambda build complete: lambda/aws/function.zip"
echo ""
echo "To deploy manually:"
echo "aws lambda update-function-code --function-name CloudTempProcessor --zip-file fileb://function.zip"
