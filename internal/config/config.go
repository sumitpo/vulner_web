package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/pflag"
	"github.com/spf13/viper"
)

// Config holds merged settings (defaults < file < env < flags).
type Config struct {
	Addr              string `mapstructure:"addr"`
	BootstrapUser     string `mapstructure:"bootstrap_user"`
	BootstrapPassword string `mapstructure:"bootstrap_password"`
	SeedKey           string `mapstructure:"seed_key"`
	DB                string `mapstructure:"db"`
	Store             string `mapstructure:"store"`
	LogLevel          string `mapstructure:"log_level"`
	LogFile           string `mapstructure:"log_file"`
	LogColor          string `mapstructure:"log_color"`
}

// globalViper is used for ConfigFileUsed after Load.
var globalViper *viper.Viper

// Load reads defaults, optional file, environment, then command-line flags.
// Precedence: flag > env > file > default.
func Load() (*Config, error) {
	v := viper.New()
	globalViper = v
	setDefaults(v)

	if err := readInitialConfig(v); err != nil {
		return nil, err
	}

	bindEnv(v)

	fs := pflag.NewFlagSet(filepath.Base(os.Args[0]), pflag.ContinueOnError)
	fs.SetInterspersed(false)

	showVer := fs.Bool("version", false, "print version and exit")
	help := fs.BoolP("help", "h", false, "show help and exit")
	_ = fs.StringP("config", "c", "", "config file path (works with early -c scan)")

	fs.String("addr", "", "HTTP listen address (overrides ADDR)")
	fs.String("bootstrap-user", "", "bootstrap admin username (HOSPITAL_BOOTSTRAP_USER)")
	fs.String("bootstrap-password", "", "bootstrap admin password (HOSPITAL_BOOTSTRAP_PASSWORD)")
	fs.String("seed-key", "", "seed API key (HOSPITAL_SEED_KEY)")
	fs.String("db", "", "SQLite file path (HOSPITAL_DB)")
	fs.String("store", "", "memory or sqlite (HOSPITAL_STORE)")
	fs.String("log-level", "", "zerolog level (LOG_LEVEL)")
	fs.String("log-file", "", "log file path (LOG_FILE)")
	fs.String("log-color", "", "set 0 to disable stderr color (LOG_COLOR)")

	fs.Usage = func() {
		fmt.Fprintf(fs.Output(), "Usage:\n  %s [flags]\n\nFlags:\n", filepath.Base(os.Args[0]))
		fs.PrintDefaults()
		fmt.Fprintln(fs.Output(), "\nConfig file: -c path or HOSPITAL_CONFIG; else search ./hospital.{yaml,yml,json,toml} and ./config/hospital.*")
		fmt.Fprintln(fs.Output(), "If none found, fallback: ./hospital.example.yaml, ./config/hospital.example.yaml (and .yml)")
		fmt.Fprintln(fs.Output(), "YAML keys: addr, bootstrap_user, bootstrap_password, seed_key, db, store, log_level, log_file, log_color")
		fmt.Fprintln(fs.Output(), "Environment: ADDR, HOSPITAL_*, LOG_*")
	}

	_ = v.BindPFlag("addr", fs.Lookup("addr"))
	_ = v.BindPFlag("bootstrap_user", fs.Lookup("bootstrap-user"))
	_ = v.BindPFlag("bootstrap_password", fs.Lookup("bootstrap-password"))
	_ = v.BindPFlag("seed_key", fs.Lookup("seed-key"))
	_ = v.BindPFlag("db", fs.Lookup("db"))
	_ = v.BindPFlag("store", fs.Lookup("store"))
	_ = v.BindPFlag("log_level", fs.Lookup("log-level"))
	_ = v.BindPFlag("log_file", fs.Lookup("log-file"))
	_ = v.BindPFlag("log_color", fs.Lookup("log-color"))

	if err := fs.Parse(os.Args[1:]); err != nil {
		if errors.Is(err, pflag.ErrHelp) {
			os.Exit(0)
		}
		return nil, err
	}
	if *help {
		fs.Usage()
		os.Exit(0)
	}
	if *showVer {
		fmt.Println("hospital demo (module hospital)")
		os.Exit(0)
	}

	var c Config
	if err := v.Unmarshal(&c); err != nil {
		return nil, err
	}
	if c.Addr == "" {
		c.Addr = ":8080"
	}
	if c.DB == "" {
		c.DB = filepath.Join("data", "hospital.db")
	}
	snapshotCLIArgs()
	return &c, nil
}

var cliArgs []string

func snapshotCLIArgs() {
	cliArgs = append([]string(nil), os.Args[1:]...)
}

func peekConfigPath() string {
	for i := 1; i < len(os.Args); i++ {
		a := os.Args[i]
		switch a {
		case "-c", "--config":
			if i+1 < len(os.Args) {
				return os.Args[i+1]
			}
		default:
			if strings.HasPrefix(a, "--config=") {
				return strings.TrimPrefix(a, "--config=")
			}
		}
	}
	return strings.TrimSpace(os.Getenv("HOSPITAL_CONFIG"))
}

// readInitialConfig loads the first available file: explicit -c, then hospital.*, then hospital.example.* as demo fallback.
func readInitialConfig(v *viper.Viper) error {
	if p := peekConfigPath(); p != "" {
		v.SetConfigFile(p)
		return v.ReadInConfig()
	}

	v.SetConfigName("hospital")
	v.AddConfigPath(".")
	v.AddConfigPath("./config")
	v.SetConfigType("yaml")

	if err := v.ReadInConfig(); err == nil {
		return nil
	} else if !isConfigNotFound(err) {
		return err
	}

	for _, name := range []string{
		"hospital.example.yaml",
		"hospital.example.yml",
		filepath.Join("config", "hospital.example.yaml"),
		filepath.Join("config", "hospital.example.yml"),
	} {
		if _, err := os.Stat(name); err != nil {
			continue
		}
		v.SetConfigFile(name)
		if err := v.ReadInConfig(); err != nil {
			return err
		}
		return nil
	}
	return nil
}

func isConfigNotFound(err error) bool {
	var nf viper.ConfigFileNotFoundError
	return errors.As(err, &nf)
}

func setDefaults(v *viper.Viper) {
	v.SetDefault("addr", ":8080")
	v.SetDefault("db", filepath.Join("data", "hospital.db"))
}

func bindEnv(v *viper.Viper) {
	pairs := [][2]string{
		{"addr", "ADDR"},
		{"bootstrap_user", "HOSPITAL_BOOTSTRAP_USER"},
		{"bootstrap_password", "HOSPITAL_BOOTSTRAP_PASSWORD"},
		{"seed_key", "HOSPITAL_SEED_KEY"},
		{"db", "HOSPITAL_DB"},
		{"store", "HOSPITAL_STORE"},
		{"log_level", "LOG_LEVEL"},
		{"log_file", "LOG_FILE"},
		{"log_color", "LOG_COLOR"},
	}
	for _, p := range pairs {
		_ = v.BindEnv(p[0], p[1])
	}
}

// ApplyOSEnv mirrors the merged config into process environment so existing
// os.Getenv call sites (logging, store bootstrap, seed) keep working.
func (c *Config) ApplyOSEnv() {
	_ = os.Setenv("ADDR", c.Addr)
	_ = os.Setenv("HOSPITAL_BOOTSTRAP_USER", c.BootstrapUser)
	_ = os.Setenv("HOSPITAL_BOOTSTRAP_PASSWORD", c.BootstrapPassword)
	_ = os.Setenv("HOSPITAL_SEED_KEY", c.SeedKey)
	_ = os.Setenv("HOSPITAL_DB", c.DB)
	_ = os.Setenv("HOSPITAL_STORE", c.Store)
	if c.LogLevel != "" {
		_ = os.Setenv("LOG_LEVEL", c.LogLevel)
	}
	if c.LogFile != "" {
		_ = os.Setenv("LOG_FILE", c.LogFile)
	}
	if c.LogColor != "" {
		_ = os.Setenv("LOG_COLOR", c.LogColor)
	}
}

// ConfigFileUsed returns the config file path viper loaded, if any.
func ConfigFileUsed() string {
	if globalViper == nil {
		return ""
	}
	return globalViper.ConfigFileUsed()
}
