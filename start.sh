#!/bin/bash

# Start script for the Go Fiber backend

echo "🚀 Starting Go Fiber Backend Server..."
echo "📍 Server will be available at: http://localhost:3000"
echo "📚 API Documentation: http://localhost:3000 (see static page)"
echo "🔍 Health Check: http://localhost:3000/api/v1/health"
echo ""
echo "Press Ctrl+C to stop the server"
echo "----------------------------------------"

# Set environment variables if needed
export PORT=3000

# Start the application
go run main.go
