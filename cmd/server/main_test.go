package main

import (
	"bytes"
	"log"
	"strings"
	"testing"

	"github.com/geiserx/cashpilot-mcp/config"
)

func TestLogAPIKeySource_LogsVarNameNeverValue(t *testing.T) {
	var buf bytes.Buffer
	origOut := log.Writer()
	log.SetOutput(&buf)
	defer log.SetOutput(origOut)

	logAPIKeySource(config.CashPilotConfig{
		APIKey:       "super-secret-token-value",
		APIKeySource: "CASHPILOT_ADMIN_API_KEY",
	})

	logged := buf.String()
	if !strings.Contains(logged, "CASHPILOT_ADMIN_API_KEY") {
		t.Errorf("startup log %q must mention APIKeySource var name", logged)
	}
	if strings.Contains(logged, "super-secret-token-value") {
		t.Errorf("startup log %q leaked secret value", logged)
	}
}

func TestLogAPIKeySource_NoKeyConfigured(t *testing.T) {
	var buf bytes.Buffer
	origOut := log.Writer()
	log.SetOutput(&buf)
	defer log.SetOutput(origOut)

	logAPIKeySource(config.CashPilotConfig{})

	logged := buf.String()
	if !strings.Contains(logged, "no CashPilot API key") {
		t.Errorf("startup log %q should note no API key configured", logged)
	}
}
