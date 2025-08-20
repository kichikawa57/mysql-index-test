.PHONY: up down reset test clean logs status

# Start the environment
up:
	docker-compose up -d
	@echo "Waiting for MySQL to be ready..."
	@sleep 30
	@echo "Environment is ready!"

# Stop the environment
down:
	docker-compose down

# Reset database (drop and recreate)
reset: down
	@echo "Removing MySQL data volume..."
	docker volume rm mysql-index-test_mysql_data 2>/dev/null || true
	@echo "Starting fresh MySQL instance..."
	docker-compose up -d mysql
	@echo "Waiting for MySQL to initialize..."
	@sleep 30
	@until docker exec mysql_index_test mysqladmin ping -h"localhost" --silent; do \
		echo "Waiting for MySQL to be ready..."; \
		sleep 5; \
	done
	@echo "MySQL has been reset and is ready!"

# Reset and rebuild Go container
reset-all: reset
	@echo "Rebuilding Go container..."
	docker-compose build --no-cache golang
	docker-compose up -d
	@echo "Full reset complete!"

# Run the test
test: up
	@echo "Running index performance test..."
	docker-compose exec golang go run main.go

# Quick test (assumes environment is already running)
test-quick:
	@echo "Running index performance test..."
	docker-compose exec golang go run main.go

# Clean everything (containers, volumes, images)
clean:
	docker-compose down -v --rmi all
	docker system prune -f

# Show logs
logs:
	docker-compose logs -f

# Show container status
status:
	docker-compose ps

# Reset data only (keep containers running)
reset-data:
	@echo "Truncating tables..."
	docker exec mysql_index_test mysql -u testuser -ptestpass testdb -e "TRUNCATE TABLE orders; TRUNCATE TABLE users;"
	@echo "Database tables have been reset!"

# Connect to MySQL
mysql:
	docker exec -it mysql_index_test mysql -u testuser -ptestpass testdb

# Show database info
info:
	@echo "=== Container Status ==="
	docker-compose ps
	@echo ""
	@echo "=== MySQL Status ==="
	docker exec mysql_index_test mysqladmin -u testuser -ptestpass status
	@echo ""
	@echo "=== Table Info ==="
	docker exec mysql_index_test mysql -u testuser -ptestpass testdb -e "SELECT 'users' as table_name, COUNT(*) as row_count FROM users UNION SELECT 'orders', COUNT(*) FROM orders;"

help:
	@echo "MySQL Index Performance Test - Available Commands:"
	@echo ""
	@echo "Setup Commands:"
	@echo "  make up          - Start Docker environment"
	@echo "  make down        - Stop Docker environment"
	@echo "  make reset       - Reset MySQL database (removes all data)"
	@echo "  make reset-all   - Reset everything (database + rebuild containers)"
	@echo "  make reset-data  - Reset table data only (faster)"
	@echo ""
	@echo "Test Commands:"
	@echo "  make test        - Run performance test (starts environment if needed)"
	@echo "  make test-quick  - Run test assuming environment is running"
	@echo ""
	@echo "Utility Commands:"
	@echo "  make mysql       - Connect to MySQL shell"
	@echo "  make logs        - Show container logs"
	@echo "  make status      - Show container status"
	@echo "  make info        - Show database and table info"
	@echo "  make clean       - Clean everything (containers, volumes, images)"
	@echo "  make help        - Show this help"