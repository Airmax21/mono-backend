package database

import (
	"log"
	"mono-backend/internal/infrastructure/repository/model"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func createDbEnums(db *gorm.DB) {
	enums := map[string]string{
		"transaction_type":   "CREATE TYPE transaction_type AS ENUM ('INCOME', 'EXPENSE');",
		"transaction_source": "CREATE TYPE transaction_source AS ENUM ('MANUAL', 'ESTATEMENT');",
		"transaction_status": "CREATE TYPE transaction_status AS ENUM ('PENDING', 'RECONCILED');",
	}

	for enumName, createQuery := range enums {
		var exists bool
		// Query mendalam ke katalog pg_catalog untuk akurasi pengecekan
		checkQuery := `SELECT EXISTS (SELECT 1 FROM pg_catalog.pg_type t JOIN pg_catalog.pg_namespace n ON n.oid = t.typnamespace WHERE t.typname = ? AND n.nspname = 'public');`

		if err := db.Raw(checkQuery, enumName).Scan(&exists).Error; err != nil {
			log.Fatalf("Failed to check ENUM %s: %v", enumName, err)
		}

		if !exists {
			log.Printf("ENUM type'%s' is not found . Creating new ENUM type...", enumName)
			// Menggunakan db.Exec langsung untuk eksekusi DDL instan
			if err := db.Exec(createQuery).Error; err != nil {
				log.Fatalf("Failed to create ENUM %s: %v", enumName, err)
			}
		}
	}
	log.Println("Verifikasi & pembuatan tipe ENUM PostgreSQL sukses dilakukan.")
}

func NewGormDb(connString string) *gorm.DB {
	gormConfig := &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	}

	db, err := gorm.Open(postgres.Open(connString), gormConfig)
	if err != nil {
		log.Fatalf("Failed to open connection database: %v", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		log.Fatalf("Failed to get instance sqlDB: %v", err)
	}

	sqlDB.SetMaxOpenConns(20)
	sqlDB.SetMaxIdleConns(5)
	sqlDB.SetConnMaxIdleTime(15 * time.Minute)
	sqlDB.SetConnMaxLifetime(1 * time.Hour)

	if err := sqlDB.Ping(); err != nil {
		log.Fatalf("Database is not responding: %v", err)
	}

	createDbEnums(db)

	log.Println("Running auto-migration database...")
	if err := db.AutoMigrate(&model.UserModel{}, &model.UserSessionModel{}, &model.WalletModel{}, &model.TransactionModel{}, &model.ChatSessionModel{}, &model.ChatMessageModel{}, &model.BudgetModel{}); err != nil {
		log.Fatalf("Critical: Failed to synchronize table schema: %v", err)
	}

	log.Println("Success to connect database")
	return db
}
