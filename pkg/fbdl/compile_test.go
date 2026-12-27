package fbdl

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestCompileWhileBusy(t *testing.T) {
	// Hold the lock to simulate an active compilation without relying on timing.
	compileMu.Lock()
	defer compileMu.Unlock()

	bus, pkgs, err := Compile("other.fbd", "other", false)
	if err != ErrCompileInProgress || bus != nil || pkgs != nil {
		t.Errorf("Compile() = (%v, %v, %v), want (nil, nil, %v)", bus, pkgs, err, ErrCompileInProgress)
	}
}

func TestCompileSubblockWidth(t *testing.T) {
	tests := []struct {
		bus   string
		width int64
	}{
		{"main bus", 32},
		{"main bus\n  width = 8", 8},
		{"type wide(w=16) bus\n  width = w\n\nmain wide", 16},
		{"type wide(w=16) bus\n  width = w\n\nmain wide(64)", 64},
	}

	for _, test := range tests {
		source := test.bus + `
  devices [2]block
    c config
    child block
      s status
`
		path := filepath.Join(t.TempDir(), "bus.fbd")
		if err := os.WriteFile(path, []byte(source), 0600); err != nil {
			t.Fatal(err)
		}
		bus, _, err := Compile(path, "main", false)
		if err != nil {
			t.Fatal(err)
		}

		devices := bus.Subblocks[0]
		child := devices.Subblocks[0]
		if devices.Width != test.width || child.Width != test.width {
			t.Errorf("block widths = %d and %d, want %d", devices.Width, child.Width, test.width)
		}
		if devices.Configs[0].Access.RegWidth != test.width || child.Statuses[0].Access.RegWidth != test.width {
			t.Errorf("expected %d-bit registers in both blocks", test.width)
		}
	}
}

func TestCompileMissingTypeArgument(t *testing.T) {
	const source = `type foo_t(%s) config
  width = width

main bus
  %s
`

	tests := []struct {
		params  string
		body    string
		wantErr string
	}{
		{"width", "c foo_t", ":5:3: missing argument for parameter 'width'"},
		{"n, width", "c foo_t(1)", ":5:3: missing argument for parameter 'width'"},
		{"n, width=8", "c foo_t(width=2)", ":5:3: missing argument for parameter 'n'"},
		{"width", "child block\n    s status\n  c foo_t", ":7:3: missing argument for parameter 'width'"},
	}

	for _, test := range tests {
		input := fmt.Sprintf(source, test.params, test.body)
		path := filepath.Join(t.TempDir(), "bus.fbd")
		if err := os.WriteFile(path, []byte(input), 0600); err != nil {
			t.Fatal(err)
		}

		_, _, err := Compile(path, "main", false)
		if want := path + test.wantErr; err == nil || err.Error() != want {
			t.Errorf("%q: got %v, want %q", test.body, err, want)
		}
	}
}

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
