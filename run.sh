#!/bin/bash

echo "MySQL Index Performance Test Setup"
echo "=================================="

# Start Docker containers
echo "Starting Docker containers..."
docker-compose up -d

# Wait for MySQL to be ready
echo "Waiting for MySQL to initialize..."
sleep 30

# Check if MySQL is ready
echo "Checking MySQL connection..."
until docker exec mysql_index_test mysqladmin ping -h"localhost" --silent; do
    echo "Waiting for MySQL to be ready..."
    sleep 5
done

echo "MySQL is ready!"

# Build and run Go application
echo "Building and running Go application..."
docker-compose exec golang go run main.go

echo ""
echo "Test completed! Check the results above."
echo ""
echo "To stop the containers:"
echo "docker-compose down"