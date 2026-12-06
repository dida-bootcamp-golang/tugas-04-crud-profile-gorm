package config

import (
	"micro_profile/common/config/postgre"
	"micro_profile/common/handler/log"

	"github.com/spf13/viper"
)

func Environment() {
	log.Logrus("info", "🚀 starting load environment")

	viper.SetConfigName("config")
	viper.SetConfigType("json")
	viper.AddConfigPath("environment")

	if err := viper.ReadInConfig(); err != nil {
		log.Logrus("error", "   ❌ error load config")
		panic(err)
	}

	log.Logrus("info", "✅ finish load environment")
}

func SetupOpen(connection []string) {
	for _, ls := range connection {
		switch ls {
		case "postgres":
			postgre.Postgre{}.Connect(viper.GetString("database.postgre.url"))
		case "mongoDB":
			// buat koneksi ke mongoDb
		}
	}
}

func SetupClose(connection []string) {
	for _, ls := range connection {
		switch ls {
		case "postgres":
			postgre.Postgre{}.Close()
		}
	}
}
