# AWS Resources Setup Guide

This guide walks you through setting up the required AWS resources for CloudTemp Monitor.

## Prerequisites

- AWS CLI installed and configured
- AWS account with appropriate permissions

## 1. S3 Bucket

Create an S3 bucket for storing temperature history and alerts:

```bash
aws s3api create-bucket \
  --bucket cloudtemp-monitor \
  --region us-east-1 \
  --create-bucket-configuration LocationConstraint=us-east-1
```

Enable bucket encryption (optional but recommended):

```bash
aws s3api put-bucket-encryption \
  --bucket cloudtemp-monitor \
  --server-side-encryption-configuration \
  '{
    "Rules": [
      {
        "ApplyServerSideEncryptionByDefault": {
          "SSEAlgorithm": "AES256"
        }
      }
    ]
  }'
```

## 2. IoT Thing

Create an IoT thing:

```bash
aws iot create-thing --thing-name cloudtemp-thing
```

### Create Certificates

```bash
# Create keys and certificate
aws iot create-keys-and-certificate \
  --set-as-active \
  --certificate-pem-outfile device.pem.crt \
  --public-key-outfile device.public.key \
  --private-key-outfile device.private.key

# Get the root CA
curl https://www.amazontrust.com/repository/AmazonRootCA1.pem > root-CA-cert.pem

# Note the certificate ARN (you'll need it later)
CERTIFICATE_ARN=$(aws iot create-keys-and-certificate --set-as-active --query 'certificateArn' --output text)
```

### Attach Policy

Create an IoT policy:

```json
{
  "Version": "2012-10-17",
  "Statement": [
    {
      "Effect": "Allow",
      "Action": [
        "iot:Connect",
        "iot:Publish",
        "iot:Subscribe",
        "iot:Receive"
      ],
      "Resource": [
        "arn:aws:iot:*:*:client/cloudtemp-*",
        "arn:aws:iot:*:*:topic/home/temperature",
        "arn:aws:iot:*:*:topic/$aws/things/cloudtemp-thing/shadow/*",
        "arn:aws:iot:*:*:topicfilter/home/temperature"
      ]
    },
    {
      "Effect": "Allow",
      "Action": [
        "iot:UpdateThingShadow",
        "iot:GetThingShadow"
      ],
      "Resource": "arn:aws:iot:*:*:thing/cloudtemp-thing"
    }
  ]
}
```

Create and attach the policy:

```bash
# Save the policy to iot-policy.json
aws iot create-policy \
  --policy-name CloudTempPolicy \
  --policy-document file://iot-policy.json

# Attach policy to certificate
aws iot attach-policy \
  --policy-name CloudTempPolicy \
  --target $CERTIFICATE_ARN

# Attach certificate to thing
aws iot attach-thing-principal \
  --thing-name cloudtemp-thing \
  --principal $CERTIFICATE_ARN
```

## 3. IoT Rule

Create an IoT rule to forward messages to SQS:

```bash
# First, create an SQS queue
aws sqs create-queue --queue-name cloudtemp-iot-queue

# Get queue URL and ARN
QUEUE_URL=$(aws sqs get-queue-url --queue-name cloudtemp-iot-queue --query 'QueueUrl' --output text)
QUEUE_ARN=$(aws sqs get-queue-attributes \
  --queue-url $QUEUE_URL \
  --attribute-names QueueArn \
  --query 'Attributes.QueueArn' \
  --output text)

# Get your AWS account ID
ACCOUNT_ID=$(aws sts get-caller-identity --query 'Account' --output text)
REGION=$(aws configure get region)

# Create IoT rule
aws iot create-topic-rule \
  --rule-name CloudTempRule \
  --topic-rule-payload '{
    "sql": "SELECT * FROM '\''home/temperature'\''",
    "actions": [
      {
        "sqs": {
          "queueUrl": "'"$QUEUE_URL"'",
          "roleArn": "arn:aws:iam::'"$ACCOUNT_ID"':role/CloudTempIoTRuleRole",
          "useBase64": false
        }
      }
    ]
  }'
```

## 4. IAM Role for IoT Rule

Create an IAM role for the IoT rule:

```json
{
  "Version": "2012-10-17",
  "Statement": [
    {
      "Effect": "Allow",
      "Principal": {
        "Service": "iot.amazonaws.com"
      },
      "Action": "sts:AssumeRole"
    }
  ]
}
```

```bash
# Create role
aws iam create-role \
  --role-name CloudTempIoTRuleRole \
  --assume-role-policy-document file://trust-policy.json

# Attach policy to allow SQS access
aws iam attach-role-policy \
  --role-name CloudTempIoTRuleRole \
  --policy-arn arn:aws:iam::aws:policy/service-role/AmazonSQSFullAccess
```

## 5. Lambda Function

Build and deploy the Lambda function:

```bash
cd lambda/aws

# Build the function
GOOS=linux GOARCH=amd64 go build -o main main.go

# Create zip file
zip function.zip main

# Create Lambda function
aws lambda create-function \
  --function-name CloudTempProcessor \
  --runtime go1.x \
  --role arn:aws:iam::$ACCOUNT_ID:role/CloudTempLambdaRole \
  --handler main \
  --zip-file fileb://function.zip \
  --environment Variables={S3_BUCKET_NAME=cloudtemp-monitor,ALERT_THRESHOLD=30}

# Add SQS trigger
aws lambda create-event-source-mapping \
  --function-name CloudTempProcessor \
  --batch-size 10 \
  --maximum-batching-window-in-seconds 5 \
  --event-source-arn $QUEUE_ARN
```

## 6. IAM Role for Lambda

```json
{
  "Version": "2012-10-17",
  "Statement": [
    {
      "Effect": "Allow",
      "Principal": {
        "Service": "lambda.amazonaws.com"
      },
      "Action": "sts:AssumeRole"
    }
  ]
}
```

```bash
aws iam create-role \
  --role-name CloudTempLambdaRole \
  --assume-role-policy-document file://lambda-trust-policy.json

# Attach policies
aws iam attach-role-policy \
  --role-name CloudTempLambdaRole \
  --policy-arn arn:aws:iam::aws:policy/service-role/AWSLambdaBasicExecutionRole

aws iam attach-role-policy \
  --role-name CloudTempLambdaRole \
  --policy-arn arn:aws:iam::aws:policy/AmazonS3FullAccess
```

## 7. Backend IAM User (for reading data)

Create an IAM user for the backend:

```bash
aws iam create-user --user-name cloudtemp-backend

# Create access key
aws iam create-access-key --user-name cloudtemp-backend

# Create and attach policy
aws iam put-user-policy \
  --user-name cloudtemp-backend \
  --policy-name CloudTempBackendPolicy \
  --policy-document '{
    "Version": "2012-10-17",
    "Statement": [
      {
        "Effect": "Allow",
        "Action": [
          "iot:GetThingShadow",
          "iot:UpdateThingShadow"
        ],
        "Resource": "arn:aws:iot:*:*:thing/cloudtemp-thing"
      },
      {
        "Effect": "Allow",
        "Action": [
          "s3:GetObject",
          "s3:ListObjectsV2"
        ],
        "Resource": [
          "arn:aws:s3:::cloudtemp-monitor/*",
          "arn:aws:s3:::cloudtemp-monitor"
        ]
      }
    ]
  }'
```

## Testing

After setting up all resources, you can test with the simulator:

```bash
cd simulator
go mod download
export MQTT_BROKER="ssl://<your-iot-endpoint>.amazonaws.com:8883"
export CLIENT_ID="temp-simulator"
go run main.go
```

## Notes

- Replace `<your-iot-endpoint>` with your actual IoT endpoint (get it with `aws iot describe-endpoint`)
- Store your certificates securely and never commit them to version control
- Consider using AWS Secrets Manager for managing sensitive configuration
- Enable CloudWatch Logs for Lambda function monitoring
