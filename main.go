package main

import (
	"fmt"
	"micro_profile/app/route"
	"micro_profile/common/config"
	"micro_profile/common/config/postgre"
	"micro_profile/common/handler/log"
	"micro_profile/internal/model/postgres"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/gin-gonic/gin"
	"github.com/spf13/viper"
)

func init() {
	// configurasi environment nya dulu
	config.Environment()

	// setup open connection
	config.SetupOpen([]string{"postgres"})

	// buat / update tabel profile sesuai model
	if err := postgre.ClientPostgre.AutoMigrate(&postgres.Profile{}); err != nil {
		log.Logrus("error", fmt.Sprintf("auto migrate failed: %v", err))
		panic(err)
	}
}

func main() {
	// implemen gin framework
	ginEngine := gin.Default()

	// api healt check
	ginEngine.GET("/healt", func(ctx *gin.Context) {
		ctx.JSON(http.StatusOK, "berhasil terkoneksi")
	})

	// mapping route
	route.DomainProfile(ginEngine)

	go func() {
		if err := ginEngine.Run(viper.GetString("server.port")); err != nil {
			log.Logrus("info", fmt.Sprintf("Server stopped: %v", err))
		}
	}()

	// Tunggu sinyal OS shutdown (Ctrl+C / SIGTERM)
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)
	<-quit

	// Tutup koneksi database
	config.SetupClose([]string{"postgres"})

	log.Logrus("info", "Database connection closed")
}
