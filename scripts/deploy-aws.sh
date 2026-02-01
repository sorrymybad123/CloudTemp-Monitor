#!/bin/bash

# Deploy AWS resources using Terraform

set -e

echo "Deploying CloudTemp Monitor to AWS..."

# Check if terraform is installed
if ! command -v terraform &> /dev/null; then
    echo "Terraform is not installed. Please install Terraform first."
    exit 1
fi

cd terraform

# Initialize Terraform
echo "Initializing Terraform..."
terraform init

# Plan the deployment
echo "Planning deployment..."
terraform plan -out=tfplan

# Apply the deployment
echo "Applying deployment..."
terraform apply tfplan

# Extract outputs
echo "Extracting deployment outputs..."
IOT_ENDPOINT=$(terraform output -raw iot_endpoint)
S3_BUCKET=$(terraform output -raw s3_bucket)
ACCESS_KEY_ID=$(terraform output -raw backend_access_key_id)
SECRET_ACCESS_KEY=$(terraform output -raw backend_secret_access_key)

echo ""
echo "===================================="
echo "Deployment complete!"
echo "===================================="
echo ""
echo "IoT Endpoint: $IOT_ENDPOINT"
echo "S3 Bucket: $S3_BUCKET"
echo ""
echo "Backend IAM Credentials:"
echo "  Access Key ID: $ACCESS_KEY_ID"
echo "  Secret Access Key: $SECRET_ACCESS_KEY"
echo ""
echo "Next steps:"
echo "1. Configure simulator with IoT endpoint and certificates"
echo "2. Set environment variables for backend:"
echo "   export AWS_ACCESS_KEY_ID=$ACCESS_KEY_ID"
echo "   export AWS_SECRET_ACCESS_KEY=$SECRET_ACCESS_KEY"
echo "   export AWS_REGION=us-east-1"
echo "3. Run backend with USE_AWS=true"
echo "   cd backend && USE_AWS=true go run main.go"
echo ""
