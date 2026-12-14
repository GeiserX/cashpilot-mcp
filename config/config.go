package config

import (
	"log"
	"os"
	"strings"

	"github.com/joho/godotenv"
)

func init() {
	if strings.ToLower(os.Getenv("TRANSPORT")) != "stdio" {
		_ = godotenv.Load()
	}
}

type CashPilotConfig struct {
	BaseURL      string
	APIKey       string
	APIKeySource string
	// ReadOnly registers only what the read-only key may read (CASHPILOT_READ_ONLY
	// or automatically when CASHPILOT_READONLY_API_KEY is selected).
	ReadOnly bool
}

func LoadCashPilotConfig() CashPilotConfig {
	readOnlyFlag := isTrue(os.Getenv("CASHPILOT_READ_ONLY"))
	adminKey := strings.TrimSpace(os.Getenv("CASHPILOT_ADMIN_API_KEY"))
	readonlyKey := strings.TrimSpace(os.Getenv("CASHPILOT_READONLY_API_KEY"))
	legacyKey := strings.TrimSpace(os.Getenv("CASHPILOT_API_KEY"))

	var apiKey, source string
	if readOnlyFlag {
		switch {
		case readonlyKey != "":
			apiKey, source = readonlyKey, "CASHPILOT_READONLY_API_KEY"
		case adminKey != "":
			apiKey, source = adminKey, "CASHPILOT_ADMIN_API_KEY"
		case legacyKey != "":
			apiKey, source = legacyKey, "CASHPILOT_API_KEY"
		}
	} else {
		switch {
		case adminKey != "":
			apiKey, source = adminKey, "CASHPILOT_ADMIN_API_KEY"
		case readonlyKey != "":
			apiKey, source = readonlyKey, "CASHPILOT_READONLY_API_KEY"
		case legacyKey != "":
			apiKey, source = legacyKey, "CASHPILOT_API_KEY"
		}
	}

	if adminKey != "" && readonlyKey != "" {
		// Log the variable name only, never any key value.
		log.Printf("both CASHPILOT_ADMIN_API_KEY and CASHPILOT_READONLY_API_KEY are set; using %s", source)
	}

	readOnly := readOnlyFlag || source == "CASHPILOT_READONLY_API_KEY"

	return CashPilotConfig{
		// The MCP HTTP listener uses :8081, so it never collides with CashPilot's :8080.
		BaseURL:      getEnv("CASHPILOT_URL", "http://localhost:8080"),
		APIKey:       apiKey,
		APIKeySource: source,
		ReadOnly:     readOnly,
	}
}

func isTrue(v string) bool {
	switch strings.ToLower(strings.TrimSpace(v)) {
	case "1", "true", "yes", "on":
		return true
	}
	return false
}

func getEnv(k, d string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return d
}
