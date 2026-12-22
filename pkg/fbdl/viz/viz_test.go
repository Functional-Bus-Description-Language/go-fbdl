package viz

import (
	"bytes"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestLayout(t *testing.T) {
	tests := []struct {
		access           access
		items, registers int64
	}{
		{access{"SingleOneReg", 1, 32, 1, 10, 0, 0, 5, 14}, 1, 1},
		{access{"SingleNRegs", 3, 32, 1, 72, 0, 2, 14, 21}, 1, 3},
		{access{"ArrayOneReg", 1, 32, 3, 8, 0, 0, 6, 29}, 3, 1},
		{access{"ArrayNRegs", 3, 32, 4, 14, 0, 2, 12, 3}, 4, 3},
		{access{"ArrayOneInReg", 3, 32, 3, 12, 0, 2, 20, 31}, 1, 1},
		{access{"ArrayNInReg", 3, 32, 6, 15, 0, 2, 0, 29}, 2, 1},
		{access{"ArrayNInRegMInEndReg", 3, 32, 5, 15, 0, 2, 0, 14}, 2, 1},
		{access{"ArrayOneInNRegs", 4, 32, 2, 33, 0, 3, 0, 0}, 1, 2},
		{access{"ArrayOneInNRegs", 2000000, 32, 1000000, 64, 0, 1999999, 0, 31}, 1, 2},
	}

	for _, test := range tests {
		f := field{Access: test.access}
		if err := f.layout(32, test.access.RegCount); err != nil {
			t.Fatalf("%s: %v", f.Access.Type, err)
		}
		if f.ItemsPerGroup != test.items || f.RegsPerGroup != test.registers {
			t.Errorf("%s: got %d items in %d registers, want %d in %d",
				f.Access.Type, f.ItemsPerGroup, f.RegsPerGroup, test.items, test.registers)
		}
	}
}

func TestGenerate(t *testing.T) {
	const divider = `{
		"Name": "divider", "Count": 1, "Atomic": false,
		"Future": {"Key": [null, 9007199254740993, "</script>"]},
		"Access": {"Type": "SingleOneReg", "RegCount": 1, "RegWidth": 32,
			"ItemCount": 1, "ItemWidth": 12, "StartAddr": 0, "EndAddr": 0, "StartBit": 0, "EndBit": 11}
	}`
	const param = `{"Name":"count","Count":1,"Range":[{"Start":1,"End":20}],
		"Access":{"Type":"SingleOneReg","RegCount":1,"RegWidth":32,
			"ItemCount":1,"ItemWidth":16,"StartAddr":1,"EndAddr":1,"StartBit":0,"EndBit":15}}`
	const proc = `{"Name":"capture","CallAddr":1,"ExitAddr":1,"Params":[` + param + `]}`
	const result = `{"Name":"value","Count":1,"Access":{"Type":"SingleOneReg","RegCount":1,"RegWidth":32,
		"ItemCount":1,"ItemWidth":16,"StartAddr":2,"EndAddr":2,"StartBit":0,"EndBit":15}}`
	const stream = `{"Name":"samples","StbAddr":2,"Returns":[` + result + `]}`
	const irq = `{"Name":"ready","Count":1,"Clear":"On Read",
		"Access":{"Type":"SingleOneReg","RegCount":1,"RegWidth":32,
			"ItemCount":1,"ItemWidth":1,"StartAddr":0,"EndAddr":0,"StartBit":0,"EndBit":0},
		"EnableAccess":{"Type":"SingleOneReg","RegCount":1,"RegWidth":32,
			"ItemCount":1,"ItemWidth":1,"StartAddr":0,"EndAddr":0,"StartBit":1,"EndBit":1}}`
	const input = `{
		"Name":"main","Doc":"</script><script>alert(1)</script> & /* STYLE */",
		"Width":32,"Count":1,"Sizes":{"Own":3,"Aligned":8},
		"Consts":{"Wide":9007199254740993},"Configs":[` + divider + `],
		"Procs":[` + proc + `],"Streams":[` + stream + `],"Statuses":null,
		"Subblocks":[{"Name":"channel","Count":4,"IsArray":true,"Width":32,
			"Sizes":{"Own":1,"Aligned":1},"AddrSpace":{"Start":4,"End":7},
			"Extra":"preserved","Irqs":[` + irq + `]}]
	}`

	var out strings.Builder
	if err := WriteHTML(&out, []byte(input)); err != nil {
		t.Fatal(err)
	}
	html := out.String()
	if strings.Count(html, "</script>") != 2 || !strings.Contains(html, script) || !strings.Contains(html, style) {
		t.Fatal("expected safely embedded JSON, script and style")
	}
	if !strings.Contains(html, `href="https://github.com/Functional-Bus-Description-Language"`) {
		t.Error("missing FBDL GitHub link")
	}
	_, tail, ok := strings.Cut(html, `<script id="data" type="application/json">`)
	if !ok {
		t.Fatal("missing viewer data")
	}
	data, _, _ := strings.Cut(tail, "</script>")
	var view block
	if err := json.Unmarshal([]byte(data), &view); err != nil {
		t.Fatal(err)
	}
	if len(view.Fields) != 3 || len(view.Controls) != 3 || len(view.Subblocks) != 1 {
		t.Fatalf("unexpected layout for %s", view.Name)
	}
	child := view.Subblocks[0]
	if child.Count != 4 || child.AddrSpace.Start != 4 || len(child.Controls) != 1 || len(child.Fields) != 2 {
		t.Fatalf("unexpected layout for %s", child.Name)
	}
	for _, b := range []block{view, child} {
		var source map[string]json.RawMessage
		if err := json.Unmarshal([]byte(b.JSON), &source); err != nil {
			t.Fatal(err)
		}
		for key := range kinds {
			if _, ok := source[key]; ok {
				t.Errorf("%s includes child list %s", b.Name, key)
			}
		}
	}
	if !strings.Contains(view.JSON, "9007199254740993") || !strings.Contains(child.JSON, `"Extra": "preserved"`) {
		t.Error("lost block metadata")
	}
	tests := []struct {
		got, want string
	}{
		{view.Fields[0].JSON, divider},
		{view.Fields[1].JSON, param},
		{view.Fields[2].JSON, result},
		{view.Controls[0].JSON, proc},
		{view.Controls[1].JSON, proc},
		{view.Controls[2].JSON, stream},
		{child.Controls[0].JSON, irq},
		{child.Fields[0].JSON, irq},
		{child.Fields[1].JSON, irq},
	}
	for _, test := range tests {
		var want bytes.Buffer
		if err := json.Indent(&want, []byte(test.want), "", "  "); err != nil {
			t.Fatal(err)
		}
		if test.got != want.String() {
			t.Errorf("source JSON = %s, want %s", test.got, want.String())
		}
	}

	controls := []control{
		{Name: "capture.call", Op: "Write", Addr: 1},
		{Name: "capture.exit", Op: "Read", Addr: 1},
		{Name: "samples.strobe", Op: "Read", Addr: 2},
		{Name: "ready.clear", Op: "Read", Addr: 0},
	}
	for i, got := range append(view.Controls, child.Controls...) {
		got.JSON = ""
		if got != controls[i] {
			t.Errorf("control %d = %+v, want %+v", i, got, controls[i])
		}
	}
}

func TestUnmapped(t *testing.T) {
	const input = `{
		"Name": "main", "Count": 1, "Width": 32,
		"Blackboxes": [{"Name": "device"}],
		"Irqs": [{"Name": "signal", "Count": 1, "OutTrigger": "Edge"}],
		"Groups": [{"Name": "g", "Configs": [{"Name": "c", "Count": 1}]}]
	}`
	var view block
	if err := view.prepare([]byte(input)); err != nil {
		t.Fatal(err)
	}
	if len(view.Fields) != 0 || !slices.Equal(view.Unmapped, []string{"device", "signal", "g.c"}) {
		t.Errorf("unexpected register assignment: %+v", view)
	}
}

func TestGoldenMaps(t *testing.T) {
	paths, err := filepath.Glob("../../../tests/registerification/*/*/*/golden.json")
	if err != nil || len(paths) == 0 {
		t.Fatalf("find registerification fixtures: %v", err)
	}
	regressions, err := filepath.Glob("../../../tests/regression/*/golden.json")
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range append(paths, regressions...) {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if err := WriteHTML(io.Discard, data); err != nil {
			t.Errorf("%s: %v", path, err)
		}
	}
}

func TestInvalidInput(t *testing.T) {
	if err := WriteHTML(io.Discard, nil); err == nil {
		t.Error("accepted nil input")
	}
	for _, data := range []string{
		`{"Name":"bus","Count":1,"Width":32,"Subblocks":[null]}`,
		"not JSON", "null", "{}", "{}{}",
		`{"Name":"bus","Count":1,"Width":32,"Configs":[{"Name":"c","Count":1,"Access":"bad"}]}`,
		`{"Name":"bus","Count":1,"Width":32,"Sizes":{"Own":2,"Aligned":1}}`,
		`{"Name":"bus","Count":1,"Width":32,"Configs":[{"Name":"c"}]}`,
		`{"Name":"bus","Count":1,"Width":32,"Procs":[{"Name":"p","CallAddr":0}]}`,
	} {
		if WriteHTML(io.Discard, []byte(data)) == nil {
			t.Errorf("accepted invalid input %s", data)
		}
	}
}
