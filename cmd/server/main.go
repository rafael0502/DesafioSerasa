package main

import (
	"database/sql"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/rafael0502/DesafioSerasa/internal/config"
	"github.com/rafael0502/DesafioSerasa/internal/handler"
	"github.com/rafael0502/DesafioSerasa/internal/middleware"
	"github.com/rafael0502/DesafioSerasa/internal/repository"
	"github.com/rafael0502/DesafioSerasa/internal/stabilization"

	_ "github.com/go-sql-driver/mysql"
)

func main() {
	cfg := config.Load()

	adminDB, err := sql.Open("mysql", cfg.MySQLAdminDSN)
	if err != nil {
		log.Fatalf("failed to open admin database: %v", err)
	}
	defer adminDB.Close()

	if err := adminDB.Ping(); err != nil {
		log.Fatalf("failed to connect to admin database: %v", err)
	}

	if _, err := adminDB.Exec("CREATE DATABASE IF NOT EXISTS DESAFIOSERASA CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci"); err != nil {
		log.Fatalf("failed to create database: %v", err)
	}

	db, err := sql.Open("mysql", cfg.MySQLDSN)
	if err != nil {
		log.Fatalf("failed to open database: %v", err)
	}
	defer db.Close()

	db.SetConnMaxLifetime(3 * time.Minute)
	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(5)

	if err := db.Ping(); err != nil {
		log.Fatalf("failed to connect to database: %v", err)
	}

	repo := repository.NewMySQLRepository(db)
	if err := repo.EnsureSchema(); err != nil {
		log.Fatalf("failed to ensure schema: %v", err)
	}

	detector := stabilization.NewDetector()
	h := handler.NewHandler(repo, detector)
	auth := middleware.NewScaleAuth(repo)

	mux := http.NewServeMux()
	mux.HandleFunc("/cadastros/truck", h.CreateTruck)
	mux.HandleFunc("/cadastros/grain", h.CreateGrainType)
	mux.HandleFunc("/cadastros/branch", h.CreateBranch)
	mux.HandleFunc("/cadastros/scale", h.CreateScale)
	mux.HandleFunc("/cadastros/transaction", h.CreateTransaction)
	mux.HandleFunc("/reports/summary", h.ReportSummary)
	mux.Handle("/measurements", auth.Middleware(http.HandlerFunc(h.HandleMeasurement)))

	addr := fmt.Sprintf(":%s", cfg.HTTPPort)
	log.Printf("server listening on %s", addr)
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatalf("server failed: %v", err)
	}
}
