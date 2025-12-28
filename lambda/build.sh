#!/bin/bash

set -e

echo "Building Lambda function..."

# Build for Lambda runtime (Amazon Linux 2)
GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -tags lambda.norpc -o bootstrap main.go

echo "Creating deployment package..."
zip -j function.zip bootstrap

echo "✓ Lambda function built: function.zip"
echo ""
echo "File size: $(du -h function.zip | cut -f1)"
echo ""
echo "Next steps:"
echo "1. Deploy using AWS SAM CLI:"
echo "   sam deploy --guided --template-file template.yaml"
echo ""
echo "2. Or deploy using AWS CLI:"
echo "   aws lambda create-function --function-name diesel-tracking-api \\"
echo "     --runtime provided.al2 --handler bootstrap \\"
echo "     --zip-file fileb://function.zip \\"
echo "     --role arn:aws:iam::ACCOUNT_ID:role/lambda-execution-role"
