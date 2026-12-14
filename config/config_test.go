package config

import (
	"bytes"
	"log"
	"strings"
	"testing"
)

func TestLoadCashPilotConfig_Defaults(t *testing.T) {
	t.Setenv("CASHPILOT_URL", "")
	t.Setenv("CASHPILOT_ADMIN_API_KEY", "")
	t.Setenv("CASHPILOT_READONLY_API_KEY", "")
	t.Setenv("CASHPILOT_API_KEY", "")
	t.Setenv("CASHPILOT_READ_ONLY", "")
	cfg := LoadCashPilotConfig()
	if cfg.BaseURL != "http://localhost:8080" {
		t.Errorf("BaseURL default: got %q, want %q", cfg.BaseURL, "http://localhost:8080")
	}
	if cfg.APIKey != "" {
		t.Errorf("APIKey default: got %q, want empty", cfg.APIKey)
	}
	if cfg.APIKeySource != "" {
		t.Errorf("APIKeySource default: got %q, want empty", cfg.APIKeySource)
	}
}

func TestLoadCashPilotConfig_EnvOverride(t *testing.T) {
	t.Setenv("CASHPILOT_URL", "http://dashboard:9090")
	t.Setenv("CASHPILOT_ADMIN_API_KEY", "")
	t.Setenv("CASHPILOT_READONLY_API_KEY", "")
	t.Setenv("CASHPILOT_API_KEY", "test-key-abc")
	t.Setenv("CASHPILOT_READ_ONLY", "")
	cfg := LoadCashPilotConfig()
	if cfg.BaseURL != "http://dashboard:9090" {
		t.Errorf("BaseURL: got %q, want %q", cfg.BaseURL, "http://dashboard:9090")
	}
	if cfg.APIKey != "test-key-abc" {
		t.Errorf("APIKey: got %q, want %q", cfg.APIKey, "test-key-abc")
	}
	if cfg.APIKeySource != "CASHPILOT_API_KEY" {
		t.Errorf("APIKeySource: got %q, want %q", cfg.APIKeySource, "CASHPILOT_API_KEY")
	}
}

func TestGetEnv(t *testing.T) {
	tests := []struct {
		name     string
		key      string
		envVal   string
		fallback string
		want     string
	}{
		{
			name:     "returns env value when set",
			key:      "TEST_CASHPILOT_VAR",
			envVal:   "custom",
			fallback: "default",
			want:     "custom",
		},
		{
			name:     "returns default when env empty",
			key:      "TEST_CASHPILOT_EMPTY",
			envVal:   "",
			fallback: "fallback",
			want:     "fallback",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv(tc.key, tc.envVal)
			got := getEnv(tc.key, tc.fallback)
			if got != tc.want {
				t.Errorf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestLoadCashPilotConfig_ReadOnly(t *testing.T) {
	t.Setenv("CASHPILOT_ADMIN_API_KEY", "")
	t.Setenv("CASHPILOT_READONLY_API_KEY", "")
	t.Setenv("CASHPILOT_API_KEY", "")
	for v, want := range map[string]bool{"": false, "0": false, "false": false, "no": false, "1": true, "true": true, "TRUE": true, "yes": true, " on ": true} {
		t.Setenv("CASHPILOT_READ_ONLY", v)
		if got := LoadCashPilotConfig().ReadOnly; got != want {
			t.Errorf("CASHPILOT_READ_ONLY=%q: ReadOnly = %v, want %v", v, got, want)
		}
	}
}

func TestLoadCashPilotConfig_KeyPrecedenceTable(t *testing.T) {
	tests := []struct {
		name            string
		admin           string
		readonly        string
		legacy          string
		readOnlyEnv     string
		wantKey         string
		wantSource      string
		wantReadOnly    bool
		wantLogMentions string
	}{
		{
			name:         "none set",
			wantKey:      "",
			wantSource:   "",
			wantReadOnly: false,
		},
		{
			name:         "legacy only",
			legacy:       "legacy-val",
			wantKey:      "legacy-val",
			wantSource:   "CASHPILOT_API_KEY",
			wantReadOnly: false,
		},
		{
			name:         "legacy with READ_ONLY=true",
			legacy:       "legacy-val",
			readOnlyEnv:  "true",
			wantKey:      "legacy-val",
			wantSource:   "CASHPILOT_API_KEY",
			wantReadOnly: true,
		},
		{
			name:         "admin only",
			admin:        "admin-val",
			wantKey:      "admin-val",
			wantSource:   "CASHPILOT_ADMIN_API_KEY",
			wantReadOnly: false,
		},
		{
			name:         "admin with READ_ONLY=true",
			admin:        "admin-val",
			readOnlyEnv:  "true",
			wantKey:      "admin-val",
			wantSource:   "CASHPILOT_ADMIN_API_KEY",
			wantReadOnly: true,
		},
		{
			name:         "readonly only forces ReadOnly=true when env unset",
			readonly:     "ro-val",
			wantKey:      "ro-val",
			wantSource:   "CASHPILOT_READONLY_API_KEY",
			wantReadOnly: true,
		},
		{
			name:         "readonly only forces ReadOnly=true even when READ_ONLY=false",
			readonly:     "ro-val",
			readOnlyEnv:  "false",
			wantKey:      "ro-val",
			wantSource:   "CASHPILOT_READONLY_API_KEY",
			wantReadOnly: true,
		},
		{
			name:         "admin beats legacy",
			admin:        "admin-val",
			legacy:       "legacy-val",
			wantKey:      "admin-val",
			wantSource:   "CASHPILOT_ADMIN_API_KEY",
			wantReadOnly: false,
		},
		{
			name:         "readonly beats legacy and forces ReadOnly=true",
			readonly:     "ro-val",
			legacy:       "legacy-val",
			wantKey:      "ro-val",
			wantSource:   "CASHPILOT_READONLY_API_KEY",
			wantReadOnly: true,
		},
		{
			name:            "admin and readonly with READ_ONLY unset picks admin and logs name only",
			admin:           "secret-admin-sentinel",
			readonly:        "secret-ro-sentinel",
			legacy:          "secret-legacy-sentinel",
			wantKey:         "secret-admin-sentinel",
			wantSource:      "CASHPILOT_ADMIN_API_KEY",
			wantReadOnly:    false,
			wantLogMentions: "CASHPILOT_ADMIN_API_KEY",
		},
		{
			name:            "admin and readonly with READ_ONLY=true picks readonly",
			admin:           "secret-admin-sentinel",
			readonly:        "secret-ro-sentinel",
			legacy:          "secret-legacy-sentinel",
			readOnlyEnv:     "true",
			wantKey:         "secret-ro-sentinel",
			wantSource:      "CASHPILOT_READONLY_API_KEY",
			wantReadOnly:    true,
			wantLogMentions: "CASHPILOT_READONLY_API_KEY",
		},
		{
			name:         "whitespace-only admin key falls through to trimmed readonly key",
			admin:        "   \t\n  ",
			readonly:     "  ro-trimmed-val  ",
			wantKey:      "ro-trimmed-val",
			wantSource:   "CASHPILOT_READONLY_API_KEY",
			wantReadOnly: true,
		},
		{
			name:         "legacy key is trimmed",
			legacy:       "  legacy-trimmed-val  ",
			wantKey:      "legacy-trimmed-val",
			wantSource:   "CASHPILOT_API_KEY",
			wantReadOnly: false,
		},
		{
			name:         "whitespace-only legacy key is treated as unset",
			legacy:       "  \t\n ",
			wantKey:      "",
			wantSource:   "",
			wantReadOnly: false,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("CASHPILOT_ADMIN_API_KEY", tc.admin)
			t.Setenv("CASHPILOT_READONLY_API_KEY", tc.readonly)
			t.Setenv("CASHPILOT_API_KEY", tc.legacy)
			t.Setenv("CASHPILOT_READ_ONLY", tc.readOnlyEnv)

			var buf bytes.Buffer
			origOut := log.Writer()
			log.SetOutput(&buf)
			defer log.SetOutput(origOut)

			cfg := LoadCashPilotConfig()
			if cfg.APIKey != tc.wantKey {
				t.Errorf("APIKey = %q, want %q", cfg.APIKey, tc.wantKey)
			}
			if cfg.APIKeySource != tc.wantSource {
				t.Errorf("APIKeySource = %q, want %q", cfg.APIKeySource, tc.wantSource)
			}
			if cfg.ReadOnly != tc.wantReadOnly {
				t.Errorf("ReadOnly = %v, want %v", cfg.ReadOnly, tc.wantReadOnly)
			}
			logged := buf.String()
			if tc.wantLogMentions != "" && !strings.Contains(logged, tc.wantLogMentions) {
				t.Errorf("log %q does not mention %q", logged, tc.wantLogMentions)
			}
			for _, secret := range []string{tc.admin, tc.readonly, tc.legacy} {
				if secret != "" && strings.Contains(logged, secret) {
					t.Errorf("log leaked secret value %q", secret)
				}
			}
		})
	}
}
