package database

import (
	"context"
	"errors"
	"fmt"
	"os"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

type Database struct {
	Primary *gorm.DB
	Replica *gorm.DB
}

type PostgresConfig struct {
	Host     string
	User     string
	Password string
	DbName   string
	Port     string
	SSLMode  string
}

func ConnectDatabase() (*Database, error) {
	primaryDB := &PostgresConfig{
		Host:     os.Getenv("DB_HOST_PRIMARY"),
		User:     os.Getenv("DB_USER_PRIMARY"),
		Password: os.Getenv("DB_PASSWORD_PRIMARY"),
		DbName:   os.Getenv("DB_PRIMARY"),
		Port:     os.Getenv("DB_PORT_PRIMARY"),
		SSLMode:  os.Getenv("DB_SSLMODE_PRIMARY"),
	}

	replicaDB := &PostgresConfig{
		Host:     os.Getenv("DB_HOST_REPLICA"),
		User:     os.Getenv("DB_USER_REPLICA"),
		Password: os.Getenv("DB_PASSWORD_REPLICA"),
		DbName:   os.Getenv("DB_REPLICA"),
		Port:     os.Getenv("DB_PORT_REPLICA"),
		SSLMode:  os.Getenv("DB_SSLMODE_REPLICA"),
	}

	primary, errPrimary := connectPostgres(primaryDB)

	if errPrimary != nil {
		return nil, fmt.Errorf("connection to primary database is failed: %w", errPrimary)
	}

	errPoolPrimary := configureConnectionPool(primary)

	if errPoolPrimary != nil {
		cleanUpPrimary := closeConnection(primary)
		return nil, errors.Join(
			fmt.Errorf("set pooling for primary is failed: %w", errPoolPrimary),
			cleanUpPrimary,
		)
	}

	replica, errReplica := connectPostgres(replicaDB)

	if errReplica != nil {
		cleanupErr := closeConnection(primary)
		return nil, errors.Join(
			fmt.Errorf("connection to replica database is failed: %w", errReplica),
			cleanupErr,
		)
	}

	errPoolReplica := configureConnectionPool(replica)

	if errPoolReplica != nil {
		cleanupErrPrimary := closeConnection(primary)
		cleanupErrReplica := closeConnection(replica)
		return nil, errors.Join(
			fmt.Errorf("set pooling for replica is failed: %w", errPoolReplica),
			cleanupErrPrimary,
			cleanupErrReplica,
		)
	}

	ctxPrimary, cancel := context.WithTimeout(
		context.Background(),
		5*time.Second,
	)
	defer cancel()

	errPingPrimary := pingDatabase(ctxPrimary, primary)

	if errPingPrimary != nil {
		cleanupErrPrimary := closeConnection(primary)
		cleanupErrReplica := closeConnection(replica)
		return nil, errors.Join(
			errPingPrimary,
			cleanupErrPrimary,
			cleanupErrReplica,
		)
	}

	ctxReplica, cancel := context.WithTimeout(
		context.Background(),
		5*time.Second,
	)
	defer cancel()

	errPingReplica := pingDatabase(ctxReplica, replica)

	if errPingReplica != nil {
		cleanupErrPrimary := closeConnection(primary)
		cleanupErrReplica := closeConnection(replica)
		return nil, errors.Join(
			errPingReplica,
			cleanupErrPrimary,
			cleanupErrReplica,
		)
	}

	return &Database{
		Primary: primary,
		Replica: replica,
	}, nil
}

func connectPostgres(c *PostgresConfig) (*gorm.DB, error) {

	if c == nil {
		return nil, errors.New("postgres config is nil")
	}

	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=%s TimeZone=Asia/Jakarta",
		c.Host, c.User, c.Password, c.DbName, c.Port, c.SSLMode)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})

	if err != nil {
		return nil, err
	}

	return db, nil
}

func closeConnection(db *gorm.DB) error {

	if db == nil {
		return errors.New("database connection is nil")
	}

	sqlDB, err := db.DB()

	if err != nil {
		return fmt.Errorf("close database connection is failed: %w", err)
	}

	if err := sqlDB.Close(); err != nil {
		return fmt.Errorf("close database connection failed: %w", err)
	}

	return nil
}

func configureConnectionPool(db *gorm.DB) error {
	if db == nil {
		return errors.New("database connection is nil")
	}

	sqlDB, err := db.DB()

	if err != nil {
		return err
	}

	sqlDB.SetMaxOpenConns(25)
	sqlDB.SetMaxIdleConns(5)
	sqlDB.SetConnMaxLifetime(30 * time.Minute)
	sqlDB.SetConnMaxIdleTime(5 * time.Minute)

	return nil
}

func pingDatabase(ctx context.Context, db *gorm.DB) error {
	if db == nil {
		return errors.New("database connection is nil")
	}

	sqlDB, err := db.DB()

	if err != nil {
		return fmt.Errorf("failder to get underlying sql.DB: %w", err)
	}

	if err := sqlDB.PingContext(ctx); err != nil {
		return fmt.Errorf("failed to ping database: %w", err)
	}

	return nil
}
