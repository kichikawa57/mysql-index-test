package main

import (
	"database/sql"
	"fmt"
	"log"
	"math/rand"
	"os"
	"strings"
	"time"

	_ "github.com/go-sql-driver/mysql"
)

type BenchmarkResult struct {
	Query     string
	WithIndex bool
	Duration  time.Duration
}

func main() {
	db, err := connectDB()
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}
	defer db.Close()

	fmt.Println("MySQL Index Performance Test")
	fmt.Println("============================")

	// Wait for MySQL to be ready
	time.Sleep(10 * time.Second)

	// Insert test data
	fmt.Println("Inserting test data...")
	insertTestData(db)

	// Run benchmark tests
	results := runBenchmarkTests(db)

	// Display results
	displayResults(results)
}

func connectDB() (*sql.DB, error) {
	host := getEnv("DB_HOST", "localhost")
	port := getEnv("DB_PORT", "3306")
	dbname := getEnv("DB_NAME", "testdb")
	user := getEnv("DB_USER", "testuser")
	password := getEnv("DB_PASSWORD", "testpass")

	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?parseTime=true", user, password, host, port, dbname)
	return sql.Open("mysql", dsn)
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func insertTestData(db *sql.DB) {
	// Insert users
	fmt.Println("Inserting 100,000 users...")
	cities := []string{"Tokyo", "Osaka", "Nagoya", "Yokohama", "Kyoto", "Sapporo", "Fukuoka", "Sendai"}

	for i := 1; i <= 100000; i++ {
		name := fmt.Sprintf("User%d", i)
		email := fmt.Sprintf("user%d@example.com", i)
		age := rand.Intn(60) + 20
		city := cities[rand.Intn(len(cities))]

		_, err := db.Exec("INSERT INTO users (name, email, age, city) VALUES (?, ?, ?, ?)", name, email, age, city)
		if err != nil {
			log.Printf("Error inserting user %d: %v", i, err)
		}

		if i%10000 == 0 {
			fmt.Printf("Inserted %d users\n", i)
		}
	}

	// Insert orders
	fmt.Println("Inserting 500,000 orders...")
	products := []string{"Product A", "Product B", "Product C", "Product D", "Product E"}
	statuses := []string{"pending", "completed", "cancelled", "shipped"}

	for i := 1; i <= 500000; i++ {
		userID := rand.Intn(100000) + 1
		product := products[rand.Intn(len(products))]
		price := float64(rand.Intn(10000)) + 1.00
		orderDate := time.Now().AddDate(0, 0, -rand.Intn(365))
		status := statuses[rand.Intn(len(statuses))]

		_, err := db.Exec("INSERT INTO orders (user_id, product_name, price, order_date, status) VALUES (?, ?, ?, ?, ?)",
			userID, product, price, orderDate.Format("2006-01-02"), status)
		if err != nil {
			log.Printf("Error inserting order %d: %v", i, err)
		}

		if i%50000 == 0 {
			fmt.Printf("Inserted %d orders\n", i)
		}
	}
}

func runBenchmarkTests(db *sql.DB) []BenchmarkResult {
	var results []BenchmarkResult

	queries := []struct {
		name        string
		query       string
		indexQuery  string
		description string
	}{
		{
			name:        "SELECT by email",
			query:       "SELECT * FROM users WHERE email = 'user50000@example.com'",
			indexQuery:  "CREATE INDEX idx_email ON users(email)",
			description: "Single row lookup by email",
		},
		{
			name:        "SELECT by age range",
			query:       "SELECT * FROM users WHERE age BETWEEN 25 AND 35",
			indexQuery:  "CREATE INDEX idx_age ON users(age)",
			description: "Range query on age field",
		},
		{
			name:        "SELECT by city",
			query:       "SELECT * FROM users WHERE city = 'Tokyo'",
			indexQuery:  "CREATE INDEX idx_city ON users(city)",
			description: "Filter by city",
		},
		{
			name:        "JOIN query",
			query:       "SELECT u.name, COUNT(o.id) FROM users u LEFT JOIN orders o ON u.id = o.user_id WHERE u.city = 'Osaka' GROUP BY u.id",
			indexQuery:  "CREATE INDEX idx_user_city ON users(city); CREATE INDEX idx_order_user_id ON orders(user_id)",
			description: "JOIN with GROUP BY",
		},
		{
			name:        "ORDER BY query",
			query:       "SELECT * FROM orders WHERE status = 'completed' ORDER BY order_date DESC LIMIT 100",
			indexQuery:  "CREATE INDEX idx_status_date ON orders(status, order_date)",
			description: "Filtered ORDER BY with LIMIT",
		},
	}

	for _, q := range queries {
		fmt.Printf("\nTesting: %s\n", q.description)
		fmt.Printf("Query: %s\n", q.query)

		// Test without index
		fmt.Println("Running without index...")
		duration1 := measureQueryTime(db, q.query)
		results = append(results, BenchmarkResult{
			Query:     q.name,
			WithIndex: false,
			Duration:  duration1,
		})

		// Create index
		fmt.Println("Creating index...")
		_, err := db.Exec(q.indexQuery)
		if err != nil {
			log.Printf("Error creating index: %v", err)
			continue
		}

		// Test with index
		fmt.Println("Running with index...")
		duration2 := measureQueryTime(db, q.query)
		results = append(results, BenchmarkResult{
			Query:     q.name,
			WithIndex: true,
			Duration:  duration2,
		})

		// Drop index for next test
		dropIndexes(db)

		fmt.Printf("Without index: %v\n", duration1)
		fmt.Printf("With index: %v\n", duration2)
		if duration1 > duration2 {
			improvement := float64(duration1-duration2) / float64(duration1) * 100
			fmt.Printf("Improvement: %.2f%%\n", improvement)
		} else {
			fmt.Println("No improvement with index")
		}
	}

	return results
}

func measureQueryTime(db *sql.DB, query string) time.Duration {
	start := time.Now()

	rows, err := db.Query(query)
	if err != nil {
		log.Printf("Query error: %v", err)
		return 0
	}
	defer rows.Close()

	// Process all rows
	for rows.Next() {
		// Just iterate through results
	}

	return time.Since(start)
}

func dropIndexes(db *sql.DB) {
	indexes := []string{
		"DROP INDEX IF EXISTS idx_email ON users",
		"DROP INDEX IF EXISTS idx_age ON users",
		"DROP INDEX IF EXISTS idx_city ON users",
		"DROP INDEX IF EXISTS idx_user_city ON users",
		"DROP INDEX IF EXISTS idx_order_user_id ON orders",
		"DROP INDEX IF EXISTS idx_status_date ON orders",
	}

	for _, dropSQL := range indexes {
		db.Exec(dropSQL)
	}
}

func displayResults(results []BenchmarkResult) {
	fmt.Println("\n" + strings.Repeat("=", 80))
	fmt.Println("BENCHMARK RESULTS SUMMARY")
	fmt.Println(strings.Repeat("=", 80))

	// Group results by query
	queryResults := make(map[string][]BenchmarkResult)
	for _, result := range results {
		queryResults[result.Query] = append(queryResults[result.Query], result)
	}

	fmt.Printf("%-30s %-15s %-15s %-15s\n", "Query", "Without Index", "With Index", "Improvement")
	fmt.Println(strings.Repeat("-", 80))

	for query, results := range queryResults {
		if len(results) == 2 {
			withoutIndex := results[0].Duration
			withIndex := results[1].Duration

			var improvement string
			if withoutIndex > withIndex {
				imp := float64(withoutIndex-withIndex) / float64(withoutIndex) * 100
				improvement = fmt.Sprintf("%.1f%%", imp)
			} else {
				improvement = "No improvement"
			}

			fmt.Printf("%-30s %-15s %-15s %-15s\n",
				query,
				formatDuration(withoutIndex),
				formatDuration(withIndex),
				improvement)
		}
	}
}

func formatDuration(d time.Duration) string {
	if d >= time.Second {
		return fmt.Sprintf("%.2fs", d.Seconds())
	} else if d >= time.Millisecond {
		return fmt.Sprintf("%.0fms", float64(d.Nanoseconds())/1e6)
	} else {
		return fmt.Sprintf("%.0fμs", float64(d.Nanoseconds())/1e3)
	}
}
