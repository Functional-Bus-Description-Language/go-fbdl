package fbdl

import (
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

func TestCompileResetValue(t *testing.T) {
	tests := []struct {
		source  string
		wantErr string
	}{
		{
			"main bus\n  c config; reset-value = 0",
			"'reset-value' on config 'main.c' requires 'reset' on 'main'",
		},
		{
			"type flags mask\n  reset-value = 1\n\nmain bus\n  m flags",
			"'reset-value' on mask 'main.m' requires 'reset' on 'main'",
		},
		{
			"main bus\n  g group\n    c config; reset-value = 1",
			"'reset-value' on config 'main.g.c' requires 'reset' on 'main'",
		},
		{
			`main bus
  reset = "Sync"
  child block
    g group
      m mask; reset-value = b"0"`,
			"'reset-value' on mask 'child.g.m' requires 'reset' on 'child'",
		},
		{"main bus\n  c config; init-value = 0\n  m mask", ""},
		{
			`type base bus
  c config; reset-value = 0

main base
  reset = "Sync"`,
			"",
		},
		{
			`type device block
  reset = "Async"

main bus
  child device
    g group
      m mask; reset-value = 1`,
			"",
		},
	}

	for _, test := range tests {
		path := filepath.Join(t.TempDir(), "bus.fbd")
		if err := os.WriteFile(path, []byte(test.source+"\n"), 0600); err != nil {
			t.Fatal(err)
		}

		_, _, err := Compile(path, "main", false)
		var gotErr string
		if err != nil {
			gotErr = err.Error()
		}
		if gotErr != test.wantErr {
			t.Errorf("%q: got %q, want %q", test.source, gotErr, test.wantErr)
		}
	}
}
