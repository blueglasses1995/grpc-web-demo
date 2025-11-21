#!/bin/bash

set -e

echo "=== gRPC Code Generation Script ==="

# ディレクトリ作成
mkdir -p gen/go/user/v1 gen/go/product/v1 gen/go/chat/v1
mkdir -p gen/python
mkdir -p gen/ts

# Go code generation
echo ""
echo "📦 Generating Go code..."
protoc \
  --proto_path=proto \
  --go_out=gen/go \
  --go_opt=paths=source_relative \
  --go-grpc_out=gen/go \
  --go-grpc_opt=paths=source_relative \
  proto/user.proto \
  proto/product.proto \
  proto/chat.proto

echo "✅ Go code generated"

# Python code generation
echo ""
echo "🐍 Generating Python code..."
python3 -m grpc_tools.protoc \
  --proto_path=proto \
  --python_out=gen/python \
  --grpc_python_out=gen/python \
  proto/user.proto \
  proto/product.proto \
  proto/chat.proto

echo "✅ Python code generated"

# TypeScript/JavaScript code generation (gRPC-Web)
echo ""
echo "📘 Generating TypeScript code (gRPC-Web)..."
protoc \
  --proto_path=proto \
  --js_out=import_style=commonjs:gen/ts \
  --grpc-web_out=import_style=typescript,mode=grpcwebtext:gen/ts \
  proto/user.proto \
  proto/product.proto \
  proto/chat.proto

echo "✅ TypeScript code generated"

echo ""
echo "🎉 All proto code generation completed!"
echo ""
echo "Generated files:"
echo "  - Go:         gen/go/"
echo "  - Python:     gen/python/"
echo "  - TypeScript: gen/ts/"
