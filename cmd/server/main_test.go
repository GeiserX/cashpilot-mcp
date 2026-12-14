package main

import (
	"bytes"
	"log"
	"strings"
	"testing"

	"github.com/geiserx/cashpilot-mcp/config"
)

func TestLogAPIKeyKind_FixedLiterals(t *testing.T) {
	tests := []struct {
		name string
		kind config.KeyKind
		want string
	}{
		{name: "admin", kind: config.KeyKindAdmin, want: "admin key"},
		{name: "read-only", kind: config.KeyKindReadOnly, want: "read-only key"},
		{name: "legacy", kind: config.KeyKindLegacy, want: "legacy key"},
		{name: "none", kind: config.KeyKindNone, want: "no key"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var buf bytes.Buffer
			origOut := log.Writer()
			log.SetOutput(&buf)
			defer log.SetOutput(origOut)

			logAPIKeyKind(tc.kind)

			logged := buf.String()
			if !strings.Contains(logged, tc.want) {
				t.Errorf("startup log %q does not contain %q", logged, tc.want)
			}
		})
	}
}
