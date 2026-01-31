package db

import (
	"fmt"
	"sync"
	"time"

	"itk-task/internal/config"
	"itk-task/internal/logger"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"
)

type Database = *gorm.DB

var (
	database Database
	once     sync.Once
)

func GetDB() Database {
	return database
}

func Connect(cfg *config.Config) (connErr error) {
	once.Do(func() {
		dsn := fmt.Sprintf(`host=%s user=%s password=%s dbname=%s port=%s sslmode=disable`,
			cfg.DB.Host,
			cfg.DB.User,
			cfg.DB.Pass,
			cfg.DB.Db,
			cfg.DB.Port,
		)

		gormLogLevel := gormlogger.Silent
		if cfg.LogLevel == config.LogLevelInfo {
			gormLogLevel = gormlogger.Info
		}

		db, err := gorm.Open(
			postgres.Open(dsn),
			&gorm.Config{
				Logger: gormlogger.Default.LogMode(gormLogLevel),
				NowFunc: func() time.Time {
					return time.Now().UTC()
				},
			},
		)
		if err != nil {
			connErr = fmt.Errorf("failed to connect to database: %w", err)
			return
		}

		sqlDB, err := db.DB()
		if err != nil {
			connErr = fmt.Errorf("failed to get database instance: %w", err)
			return
		}

		sqlDB.SetMaxIdleConns(50)
		sqlDB.SetMaxOpenConns(50)
		sqlDB.SetConnMaxLifetime(5 * time.Minute)
		// sqlDB.SetConnMaxIdleTime(time.Minute * 10)

		database = db

		logger.Info("Database connected successfully",
			"host", cfg.DB.Host,
			"database", cfg.DB.Db,
		)
	})

	return connErr
}

func Close() error {
	sqlDB, err := database.DB()
	if err != nil {
		return err
	}

	return sqlDB.Close()
}
