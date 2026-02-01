# CloudTemp Monitor - Terraform Configuration

terraform {
  required_version = ">= 1.0"
  required_providers {
    aws = {
      source  = "hashicorp/aws"
      version = "~> 5.0"
    }
  }
}

provider "aws" {
  region                      = var.aws_region
  access_key                  = "test"
  secret_key                  = "test"
  skip_credentials_validation = true
  skip_metadata_api_check     = true
  skip_requesting_account_id  = true

  s3_use_path_style           = true


  endpoints {
    s3     = "http://localhost:4566"
    lambda = "http://localhost:4566"
    iot    = "http://localhost:4566"
    iam    = "http://localhost:4566"
    sqs    = "http://localhost:4566"
    sts    = "http://localhost:4566"
  }
}

# Variables
variable "aws_region" {
  description = "AWS region for deployment"
  type        = string
  default     = "us-east-1"
}

variable "bucket_name" {
  description = "S3 bucket name"
  type        = string
  default     = "cloudtemp-monitor"
}

variable "thing_name" {
  description = "IoT Thing name"
  type        = string
  default     = "cloudtemp-thing"
}

variable "alert_threshold" {
  description = "Temperature alert threshold in Celsius"
  type        = number
  default     = 30
}

# S3 Bucket
resource "aws_s3_bucket" "cloudtemp" {
  bucket = var.bucket_name
}

resource "aws_s3_bucket_server_side_encryption_configuration" "cloudtemp" {
  bucket = aws_s3_bucket.cloudtemp.id

  rule {
    apply_server_side_encryption_by_default {
      sse_algorithm = "AES256"
    }
  }
}

# IoT Thing
resource "aws_iot_thing" "cloudtemp" {
  name = var.thing_name
}

# IoT Policy
resource "aws_iot_policy" "cloudtemp" {
  name = "CloudTempPolicy"

  policy = jsonencode({
    Version = "2012-10-17"
    Statement = [
      {
        Effect = "Allow"
        Action = [
          "iot:Connect",
          "iot:Publish",
          "iot:Subscribe",
          "iot:Receive"
        ]
        Resource = [
          "arn:aws:iot:${var.aws_region}:*:client/cloudtemp-*",
          "arn:aws:iot:${var.aws_region}:*:topic/home/temperature",
          "arn:aws:iot:${var.aws_region}:*:topic/$aws/things/${var.thing_name}/shadow/*"
        ]
      },
      {
        Effect = "Allow"
        Action = [
          "iot:UpdateThingShadow",
          "iot:GetThingShadow"
        ]
        Resource = "arn:aws:iot:${var.aws_region}:*:thing/${var.thing_name}"
      }
    ]
  })
}

# SQS Queue for IoT Rule
resource "aws_sqs_queue" "iot_queue" {
  name = "cloudtemp-iot-queue"
}

# IAM Role for IoT Rule
resource "aws_iam_role" "iot_rule_role" {
  name = "CloudTempIoTRuleRole"

  assume_role_policy = jsonencode({
    Version = "2012-10-17"
    Statement = [
      {
        Effect = "Allow"
        Principal = {
          Service = "iot.amazonaws.com"
        }
        Action = "sts:AssumeRole"
      }
    ]
  })
}

resource "aws_iam_role_policy_attachment" "iot_rule_sqs" {
  role       = aws_iam_role.iot_rule_role.name
  policy_arn = "arn:aws:iam::aws:policy/service-role/AmazonSQSFullAccess"
}

# IoT Rule
resource "aws_iot_topic_rule" "cloudtemp" {
  name        = "CloudTempRule"
  enabled     = true
  sql         = "SELECT * FROM 'home/temperature'"
  sql_version = "2016-03-23"

  sqs {
    queue_url     = aws_sqs_queue.iot_queue.id
    role_arn      = aws_iam_role.iot_rule_role.arn
    use_base64    = false
  }
}

# IAM Role for Lambda
resource "aws_iam_role" "lambda_role" {
  name = "CloudTempLambdaRole"

  assume_role_policy = jsonencode({
    Version = "2012-10-17"
    Statement = [
      {
        Effect = "Allow"
        Principal = {
          Service = "lambda.amazonaws.com"
        }
        Action = "sts:AssumeRole"
      }
    ]
  })
}

resource "aws_iam_role_policy_attachment" "lambda_basic" {
  role       = aws_iam_role.lambda_role.name
  policy_arn = "arn:aws:iam::aws:policy/service-role/AWSLambdaBasicExecutionRole"
}

resource "aws_iam_role_policy" "lambda_s3" {
  name = "CloudTempLambdaS3Policy"
  role = aws_iam_role.lambda_role.name

  policy = jsonencode({
    Version = "2012-10-17"
    Statement = [
      {
        Effect = "Allow"
        Action = [
          "s3:PutObject",
          "s3:GetObject"
        ]
        Resource = "${aws_s3_bucket.cloudtemp.arn}/*"
      }
    ]
  })
}

# Lambda Function
resource "aws_lambda_function" "cloudtemp_processor" {
  filename         = "${path.module}/../lambda/aws/bootstrap.zip"
  function_name    = "CloudTempProcessor"
  role            = aws_iam_role.lambda_role.arn
  handler         = "bootstrap"
  runtime         = "provided.al2023"
  source_code_hash = filebase64sha256("${path.module}/../lambda/aws/bootstrap.zip")

  environment {
    variables = {
      S3_BUCKET_NAME  = var.bucket_name
      ALERT_THRESHOLD = var.alert_threshold
    }
  }
}

# Event Source Mapping for SQS -> Lambda
resource "aws_lambda_event_source_mapping" "sqs_to_lambda" {
  event_source_arn = aws_sqs_queue.iot_queue.arn
  function_name    = aws_lambda_function.cloudtemp_processor.arn
  batch_size       = 10
}

# Backend IAM User
resource "aws_iam_user" "backend" {
  name = "cloudtemp-backend"
}

resource "aws_iam_access_key" "backend" {
  user = aws_iam_user.backend.name
}

resource "aws_iam_user_policy" "backend" {
  name = "CloudTempBackendPolicy"
  user = aws_iam_user.backend.name

  policy = jsonencode({
    Version = "2012-10-17"
    Statement = [
      {
        Effect = "Allow"
        Action = [
          "iot:GetThingShadow",
          "iot:UpdateThingShadow"
        ]
        Resource = "arn:aws:iot:${var.aws_region}:*:thing/${var.thing_name}"
      },
      {
        Effect = "Allow"
        Action = [
          "s3:GetObject",
          "s3:ListObjectsV2"
        ]
        Resource = [
          aws_s3_bucket.cloudtemp.arn,
          "${aws_s3_bucket.cloudtemp.arn}/*"
        ]
      }
    ]
  })
}

# Outputs
output "iot_endpoint" {
  description = "IoT Data endpoint"
  value       = "localhost"
}

output "s3_bucket" {
  description = "S3 bucket name"
  value       = aws_s3_bucket.cloudtemp.id
}

output "backend_access_key_id" {
  description = "Backend IAM access key ID"
  value       = aws_iam_access_key.backend.id
  sensitive   = true
}

output "backend_secret_access_key" {
  description = "Backend IAM secret access key"
  value       = aws_iam_access_key.backend.secret
  sensitive   = true
}
