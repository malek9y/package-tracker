package main

import (
	"log"
	"os"
	"strings"
)

// jwtSecret is the key used to sign and verify login tokens.
// It is loaded once at startup by loadJWTSecret.
var jwtSecret []byte

// readSecret returns the value of a secret.
// It first checks for a file path in <variableName>_FILE (how Podman secrets are mounted),
// and falls back to the plain environment variable <variableName> (used locally with .env).
func readSecret(variableName string) string {
	secretFilePath := os.Getenv(variableName + "_FILE")
	if secretFilePath != "" {
		fileContents, readError := os.ReadFile(secretFilePath)
		if readError != nil {
			log.Fatalf("cannot read secret file %s: %v", secretFilePath, readError)
		}
		return strings.TrimSpace(string(fileContents))
	}
	return os.Getenv(variableName)
}

// loadJWTSecret reads JWT_SECRET once and stops the app if it is missing.
func loadJWTSecret() {
	jwtSecretValue := readSecret("JWT_SECRET")
	if jwtSecretValue == "" {
		log.Fatal("JWT_SECRET is not set")
	}
	jwtSecret = []byte(jwtSecretValue)
}