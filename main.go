package main

import (
	"context"
	"log"
	"net/http"

	"github.com/robfig/cron/v3"
	"github.com/stock-ahora/api-stock/internal/config"
	httpserver "github.com/stock-ahora/api-stock/internal/http"
	"gorm.io/gorm"
)

func main() {

	ctx := context.Background()

	cfg := getSecrets(ctx)

	dbTransactional := getDbTransactionalConfig(cfg)
	dbStart := getDbStartConfig(cfg)

	_ = dbTransactional
	_ = dbStart

	r := httpserver.NewRouter(dbTransactional, dbStart, nil, nil, "")

	c := cron.New()

	// Cada 10 segundos
	c.AddFunc("@every 10s", func() {
		log.Println("cron cada 10 segundos")

	})

	// Expresión cron estándar: minuto hora día_mes mes día_semana
	c.AddFunc("* * * * *", func() {
		log.Println("cron cada minuto")
	})

	c.Start()

	addr := ":8081"
	log.Printf("API listening on %s", addr)
	if err := http.ListenAndServe(addr, r); err != nil {
		log.Fatal(err)
	}
}

func getSecrets(ctx context.Context) *config.SecretApp {
	cfg, err := config.LoadSecretManager(ctx)
	if err != nil {
		log.Fatalf("config error: %v", err)
	}
	return cfg
}

func getDbTransactionalConfig(cfg *config.SecretApp) *gorm.DB {
	db, err := config.NewPostgresDB(cfg.ToDBTransactionalConfig())
	if err != nil {
		log.Fatalf("DB transactional error: %v", err)
	}
	log.Println("DB Connection Established")
	return db
}

func getDbStartConfig(cfg *config.SecretApp) *gorm.DB {
	db, err := config.NewPostgresDB(cfg.ToDBStartConfig())
	if err != nil {
		log.Fatalf("DB start error: %v", err)
	}
	log.Println("DB Connection Established")
	return db
}
