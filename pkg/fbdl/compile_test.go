package fbdl

import (
	"os"
	"path/filepath"
	"testing"
)

func TestCompileReservedNames(t *testing.T) {
	const idErr = "'ID' is reserved functionality name in main bus"
	const timestampErr = "'TIMESTAMP' is reserved functionality name in main bus"

	tests := []struct {
		declaration  string
		addTimestamp bool
		wantErr      string
	}{
		{"ID irq", false, idErr},
		{"TIMESTAMP irq", true, timestampErr},
		{"ID blackbox; size = 1", false, idErr},
		{"TIMESTAMP group\n    s status", true, timestampErr},
		{"ID config", true, idErr},
		{"TIMESTAMP irq", false, ""},
		{"child block\n    ID irq\n    TIMESTAMP irq", true, ""},
	}

	for _, test := range tests {
		path := filepath.Join(t.TempDir(), "bus.fbd")
		if err := os.WriteFile(path, []byte("main bus\n  "+test.declaration+"\n"), 0600); err != nil {
			t.Fatal(err)
		}

		_, _, err := Compile(path, "main", test.addTimestamp)
		if test.wantErr == "" {
			if err != nil {
				t.Errorf("%q: unexpected error: %v", test.declaration, err)
			}
		} else if err == nil || err.Error() != test.wantErr {
			t.Errorf("%q: got %v, want %q", test.declaration, err, test.wantErr)
		}
	}
}
