package args

import (
	"os"
	"testing"
)

func TestParseDumpPaths(t *testing.T) {
	argv, file, bus := os.Args, MainFile, MainBus
	html, constants := DumpHTML, DumpConsts
	t.Cleanup(func() {
		os.Args, MainFile, MainBus = argv, file, bus
		DumpHTML, DumpConsts = html, constants
	})

	tests := []struct {
		options         []string
		html, constants string
	}{
		{nil, "", ""},
		{[]string{"-const"}, "", "const.json"},
		{[]string{"-const", "values.json"}, "", "values.json"},
		{[]string{"-html"}, "reg.html", ""},
		{[]string{"-html", "map.html"}, "map.html", ""},
		{[]string{"-html", "-const", "values.json"}, "reg.html", "values.json"},
		{[]string{"-const", "-html", "map.html"}, "map.html", "const.json"},
	}

	for _, test := range tests {
		DumpHTML, DumpConsts = "", ""
		os.Args = append([]string{"fbdl"}, test.options...)
		os.Args = append(os.Args, "bus.fbd")
		Parse()
		if MainFile != "bus.fbd" || DumpHTML != test.html || DumpConsts != test.constants {
			t.Errorf("%v: got input %q, HTML %q, constants %q", os.Args, MainFile, DumpHTML, DumpConsts)
		}
	}
}
