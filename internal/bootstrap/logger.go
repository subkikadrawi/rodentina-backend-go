package bootstrap

import "log"

// InitLogger initializes and returns a logger instance
func InitLogger() *log.Logger {
	l := log.Default()
	l.Println("logger initialized")
	return l
}
