package postgre

import (
	"fmt"
	"time"

	"micro_profile/common/handler/log"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	"gorm.io/gorm/schema"
)

type Postgre struct{}

var ClientPostgre *gorm.DB

func (app Postgre) Connect(dbUrl string) {
	log.Logrus("info", "🚀 starting load connection postgres")

	db, err := gorm.Open(postgres.Open(dbUrl), &gorm.Config{
		NamingStrategy: schema.NamingStrategy{
			SingularTable: true,
		},
		Logger: logger.Default.LogMode(logger.Info),
	})

	if err != nil {
		log.Logrus("error", "   ❌ error postgres connection")
		panic(fmt.Errorf("postgres [%s] connection failed: %w", dbUrl, err))
	}

	sqlDB, err := db.DB()
	if err != nil {
		log.Logrus("error", "   ❌ error postgres connection")
		panic(err)
	}

	sqlDB.SetConnMaxIdleTime(time.Hour)
	sqlDB.SetConnMaxLifetime(time.Minute * 5)
	sqlDB.SetMaxIdleConns(10)
	sqlDB.SetMaxOpenConns(100)

	ClientPostgre = db

	db.Debug()

	log.Logrus("info", fmt.Sprintf("   ✅ postgres [%s] connected", dbUrl))

	log.Logrus("info", "✅ finish load connection postgres")
}

func (app Postgre) Close() error {
	log.Logrus("info", "🚀 close postgres connection")
	db, err := ClientPostgre.DB()
	if err != nil {
		log.Logrus("info", fmt.Sprintf("   🛑 postgres disconnected error : %v", err))
		return err
	}
	db.Close()

	log.Logrus("info", "✅ finish close postgres connection")

	return nil
}
