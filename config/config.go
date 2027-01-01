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

// KeyKind identifies which API key tier was selected without carrying any
// environment variable name or value into logs.
type KeyKind int

const (
	KeyKindNone KeyKind = iota
	KeyKindAdmin
	KeyKindReadOnly
	KeyKindLegacy
)

type CashPilotConfig struct {
	BaseURL      string
	APIKey       string
	APIKeySource string
	APIKeyKind   KeyKind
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
	kind := KeyKindNone
	if readOnlyFlag {
		switch {
		case readonlyKey != "":
			apiKey, source, kind = readonlyKey, "CASHPILOT_READONLY_API_KEY", KeyKindReadOnly
		case adminKey != "":
			apiKey, source, kind = adminKey, "CASHPILOT_ADMIN_API_KEY", KeyKindAdmin
		case legacyKey != "":
			apiKey, source, kind = legacyKey, "CASHPILOT_API_KEY", KeyKindLegacy
		}
	} else {
		switch {
		case adminKey != "":
			apiKey, source, kind = adminKey, "CASHPILOT_ADMIN_API_KEY", KeyKindAdmin
		case readonlyKey != "":
			apiKey, source, kind = readonlyKey, "CASHPILOT_READONLY_API_KEY", KeyKindReadOnly
		case legacyKey != "":
			apiKey, source, kind = legacyKey, "CASHPILOT_API_KEY", KeyKindLegacy
		}
	}

	if adminKey != "" && readonlyKey != "" {
		switch kind {
		case KeyKindAdmin:
			log.Println("both admin and read-only keys are set; using admin key")
		case KeyKindReadOnly:
			log.Println("both admin and read-only keys are set; using read-only key")
		}
	}

	readOnly := readOnlyFlag || kind == KeyKindReadOnly

	return CashPilotConfig{
		// The MCP HTTP listener uses :8081, so it never collides with CashPilotClub's :8080.
		BaseURL:      getEnv("CASHPILOT_URL", "http://localhost:8080"),
		APIKey:       apiKey,
		APIKeySource: source,
		APIKeyKind:   kind,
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
