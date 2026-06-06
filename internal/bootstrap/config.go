package bootstrap

// Config holds application configuration
type Config struct {
	AppName   string     `yaml:"app_name"`
	Databases []DBConfig `yaml:"databases"`
}

// DBConfig represents a named database connection configuration
type DBConfig struct {
	Name string `yaml:"name"`
	DSN  string `yaml:"dsn"`
}
