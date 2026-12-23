package database

import (
	"context"
	"fmt"
	"log"
	"os"
	"time"

	"ambanistrasi/src/config"
	"ambanistrasi/src/models"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"
)

func InitPostgres(cfg config.DB) (*gorm.DB, error) {
	newLogger := gormlogger.New(
		log.New(os.Stdout, "\r\n", log.LstdFlags),
		gormlogger.Config{
			SlowThreshold:             200 * time.Millisecond,
			LogLevel:                  gormlogger.Warn,
			IgnoreRecordNotFoundError: true,
			Colorful:                  true,
		},
	)

	db, err := gorm.Open(postgres.New(postgres.Config{
		DSN:                  cfg.DSN(),
		PreferSimpleProtocol: true,
	}), &gorm.Config{
		TranslateError: true,
		Logger:         newLogger,
	})
	if err != nil {
		return nil, fmt.Errorf("gagal terhubung ke postgres: %w", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("gagal mengambil koneksi sql.DB: %w", err)
	}

	sqlDB.SetMaxOpenConns(cfg.MaxOpenConns)
	sqlDB.SetMaxIdleConns(cfg.MaxIdleConns)
	sqlDB.SetConnMaxLifetime(cfg.ConnMaxLifetime)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := sqlDB.PingContext(ctx); err != nil {
		return nil, fmt.Errorf("postgres tidak merespon: %w", err)
	}

	return db, nil
}

// Migrate menyiapkan data lama, menjalankan AutoMigrate, lalu index yang tidak bisa ditulis lewat tag GORM.
func Migrate(db *gorm.DB) error {
	if err := prepareAdministrationsTable(db); err != nil {
		return err
	}

	if err := db.AutoMigrate(models.All()...); err != nil {
		return err
	}

	return migrateAdministrationScopeIndexes(db)
}
