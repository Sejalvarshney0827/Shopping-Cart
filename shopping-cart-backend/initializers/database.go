package initializers

import (
	"fmt"
	"log"
	"os"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

var DB *gorm.DB

// ConnectDB establishes a connection to the MySQL database using environment variables.
func ConnectDB() {
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		getEnv("DB_USER"),
		getEnv("DB_PASSWORD"),
		getEnv("DB_HOST"),
		getEnv("DB_PORT"),
		getEnv("DB_NAME"),
	)

	var err error
	DB, err = gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Panicln("❌ Failed to connect to database:", err)
	} else {
		log.Println("✅ Connected to database successfully")
	}
}

// getEnv fetches an environment variable and logs an error if not set
func getEnv(key string) string {
	val := os.Getenv(key)
	if val == "" {
		log.Panicf("Missing required environment variable: %s", key)
	}
	return val
}