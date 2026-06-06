package bootstrap

import (
	"log"
	"os"

	"github.com/spf13/viper"
	db "github.com/subkikadrawi/rodentina-backend-go.git/internal/platform/database"
	gotenv "github.com/subosito/gotenv"
)

// LoadConfig loads configuration from YAML and overrides with env vars (env wins)
func LoadConfig() *Config {
	// Start with YAML config
	v := viper.New()
	v.SetConfigFile("configs/app.yaml")
	_ = v.ReadInConfig()

	cfg := &Config{}
	_ = v.Unmarshal(cfg)

	// Load .env to populate env vars
	_ = gotenv.Load()

	// Helper to set or replace DB entry
	setOrReplace := func(name, dsn string) {
		if dsn == "" {
			return
		}
		for i := range cfg.Databases {
			if cfg.Databases[i].Name == name {
				cfg.Databases[i].DSN = dsn
				return
			}
		}
		cfg.Databases = append(cfg.Databases, DBConfig{Name: name, DSN: dsn})
	}

	// Core: prefer explicit DSN env, else build from components
	coreDSN := os.Getenv("DB_CORE_DSN")
	if coreDSN == "" {
		host := os.Getenv("DB_CORE_HOST")
		port := os.Getenv("DB_CORE_PORT")
		name := os.Getenv("DB_CORE_NAME")
		user := os.Getenv("DB_CORE_USER")
		password := os.Getenv("DB_CORE_PASSWORD")
		if host != "" && port != "" && name != "" && user != "" {
			auth := user
			if password != "" {
				auth = user + ":" + password
			}
			coreDSN = "postgres://" + auth + "@" + host + ":" + port + "/" + name + "?sslmode=disable"
		}
	}
	setOrReplace("core", coreDSN)

	// Reporting: override if env present
	repDSN := os.Getenv("DB_REPORTING_DSN")
	setOrReplace("reporting", repDSN)

	return cfg
}

// InitDatabases initializes database connections based on cfg and returns a registry
func InitDatabases(cfg *Config) *db.Registry {
	registry := db.NewRegistry()
	for _, d := range cfg.Databases {
		pool, err := db.Connect(d.DSN)
		if err != nil {
			log.Printf("failed to connect to %s: %v", d.Name, err)
			continue
		}
		registry.Add(d.Name, pool)
	}
	return registry
}

// FiberApp is a minimal placeholder for an HTTP app with a Listen method
type FiberApp struct{}

// NewFiber creates a new FiberApp placeholder
func NewFiber() *FiberApp { return &FiberApp{} }

// Listen starts the app (placeholder)
func (a *FiberApp) Listen(addr string) error {
	log.Printf("listening on %s (placeholder)", addr)
	return nil
}

// RegisterRoutes registers HTTP routes (placeholder)
func RegisterRoutes(app *FiberApp, dbRegistry *db.Registry, jwt interface{}) {
	// register module routes here, dbRegistry.Get("core") etc
}
