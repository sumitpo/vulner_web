package config

import (
	"strings"

	"github.com/rs/zerolog"
)

// CLIArgs returns a copy of os.Args[1:] seen at the end of Load (after successful parse).
func CLIArgs() []string {
	if len(cliArgs) == 0 {
		return nil
	}
	out := make([]string, len(cliArgs))
	copy(out, cliArgs)
	return out
}

// LogEffective prints merged settings (secrets redacted). Call after logging.Init().
func LogEffective(log zerolog.Logger, cfg *Config) {
	file := ConfigFileUsed()
	ev := log.Info().Strs("argv", CLIArgs())
	if file != "" {
		ev = ev.Str("config_file", file)
	} else {
		ev = ev.Str("config_file", "")
	}
	ev.Str("addr", cfg.Addr).
		Str("store", effectiveStoreLabel(cfg)).
		Str("db", cfg.DB).
		Str("bootstrap_user", cfg.BootstrapUser).
		Str("bootstrap_password", redactSecret(cfg.BootstrapPassword)).
		Str("seed_key", redactSecret(cfg.SeedKey)).
		Str("log_level", emptyAsDefault(cfg.LogLevel)).
		Str("log_file", emptyAsDefault(cfg.LogFile)).
		Str("log_color", emptyAsDefault(cfg.LogColor)).
		Msg("effective configuration (secrets redacted)")
}

func redactSecret(s string) string {
	if strings.TrimSpace(s) == "" {
		return "(empty)"
	}
	return "***"
}

func emptyAsDefault(s string) string {
	if strings.TrimSpace(s) == "" {
		return "(env default / unset in config)"
	}
	return s
}

func effectiveStoreLabel(cfg *Config) string {
	s := strings.ToLower(strings.TrimSpace(cfg.Store))
	switch s {
	case "memory":
		return "memory"
	case "":
		return "sqlite (default)"
	default:
		return cfg.Store
	}
}
