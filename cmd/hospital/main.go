// Hospital demo HTTP entrypoint: SQLite by default (or memory), default listen :8080 (override with ADDR).
package main

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"hospital/internal/config"
	"hospital/internal/handlers"
	"hospital/internal/logging"
	"hospital/internal/router"
	"hospital/internal/store"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	cfg.ApplyOSEnv()

	logging.Init()
	config.LogEffective(logging.L, cfg)

	addr := cfg.Addr

	st, cleanup := openStore()
	defer cleanup()

	h := handlers.New(st)
	srv := router.New(h)

	logging.L.Info().Msg("HTTP server starting")
	if err := http.ListenAndServe(addr, srv); err != nil {
		logging.L.Fatal().Err(err).Msg("HTTP server exited")
	}
}

func openStore() (store.Store, func()) {
	mode := strings.ToLower(strings.TrimSpace(os.Getenv("HOSPITAL_STORE")))
	if mode == "memory" {
		m := store.NewMemory()
		logging.L.Info().Str("backend", "memory").Msg("store initialized")
		return m, func() { _ = m.Close() }
	}
	path := strings.TrimSpace(os.Getenv("HOSPITAL_DB"))
	if path == "" {
		path = filepath.Join("data", "hospital.db")
	}
	sqls, err := store.NewSQLite(path)
	if err != nil {
		logging.L.Fatal().Err(err).Str("path", path).Msg("sqlite store failed")
	}
	logging.L.Info().Str("backend", "sqlite").Str("path", path).Msg("store initialized")
	return sqls, func() { _ = sqls.Close() }
}
