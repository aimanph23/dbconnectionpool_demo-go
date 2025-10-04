package database

import (
	"database/sql"
	"fmt"
	"log"

	"github.com/example/dbconnectionpool-demo/config"
	"github.com/example/dbconnectionpool-demo/models"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var (
	DB    *gorm.DB
	SqlDB *sql.DB
)

func InitDB(cfg *config.Config) error {
	dsn := cfg.GetDSN()

	log.Printf("Connecting to database: %s:%s/%s", cfg.Database.Host, cfg.Database.Port, cfg.Database.Name)

	// Configure GORM logger
	gormConfig := &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	}

	var err error
	DB, err = gorm.Open(postgres.Open(dsn), gormConfig)
	if err != nil {
		return fmt.Errorf("failed to connect to database: %w", err)
	}

	// Get underlying sql.DB to configure connection pool
	SqlDB, err = DB.DB()
	if err != nil {
		return fmt.Errorf("failed to get database instance: %w", err)
	}

	// Configure connection pool
	SqlDB.SetMaxOpenConns(cfg.Database.MaxOpenConns)
	SqlDB.SetMaxIdleConns(cfg.Database.MaxIdleConns)
	SqlDB.SetConnMaxLifetime(cfg.Database.ConnMaxLifetime)
	SqlDB.SetConnMaxIdleTime(cfg.Database.ConnMaxIdleTime)

	log.Printf("Connection pool configured:")
	log.Printf("  - Max Open Connections: %d", cfg.Database.MaxOpenConns)
	log.Printf("  - Max Idle Connections: %d", cfg.Database.MaxIdleConns)
	log.Printf("  - Connection Max Lifetime: %s", cfg.Database.ConnMaxLifetime)
	log.Printf("  - Connection Max Idle Time: %s", cfg.Database.ConnMaxIdleTime)

	// Test the connection
	if err := SqlDB.Ping(); err != nil {
		return fmt.Errorf("failed to ping database: %w", err)
	}

	log.Println("Successfully connected to database")

	// Auto-migrate the schema
	if err := DB.AutoMigrate(&models.Product{}); err != nil {
		return fmt.Errorf("failed to migrate database: %w", err)
	}

	log.Println("Database migration completed")

	return nil
}

func CloseDB() error {
	if SqlDB != nil {
		log.Println("Closing database connection")
		return SqlDB.Close()
	}
	return nil
}

func GetDB() *gorm.DB {
	return DB
}

func GetSqlDB() *sql.DB {
	return SqlDB
}
