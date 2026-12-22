package viz

import (
	"bytes"
	"encoding/json"
	"fmt"
)

// Decode only what the register diagram needs. Keep source values as JSON
// text so new keys and integers wider than JavaScript's mantissa survive.
type blockInfo struct {
	Name, Doc    string
	IsArray      bool
	Count, Width int64
	AddrSpace    struct{ Start, End int64 }
	Sizes        struct{ Own, Aligned int64 }
}

type access struct {
	Type                 string
	RegCount, RegWidth   int64
	ItemCount, ItemWidth int64
	StartAddr, EndAddr   int64
	StartBit, EndBit     int64
}

type declaration struct {
	Name, Doc                     string
	Count                         int64
	Access, EnableAccess          access
	Clear                         string
	ClearAddr, CallAddr, ExitAddr *int64
	StbAddr                       int64
	Params, Returns               []json.RawMessage
}

var kinds = map[string]string{
	"Blackboxes": "Blackbox", "Configs": "Config", "Groups": "Group",
	"Irqs": "IRQ", "Masks": "Mask", "Procs": "Proc", "Statics": "Static",
	"Statuses": "Status", "Streams": "Stream", "Subblocks": "Block",
	"Params": "Parameter", "Returns": "Return",
}

func formatted(data []byte) (string, error) {
	var buf bytes.Buffer
	if err := json.Indent(&buf, data, "", "  "); err != nil {
		return "", err
	}
	return buf.String(), nil
}

// Split a block into its own source entry and its child declarations.
// Read keys in source order and leave all other values untouched.
func (b *block) collect(data []byte, prefix string) error {
	dec := json.NewDecoder(bytes.NewReader(data))
	if _, err := dec.Token(); err != nil {
		return err
	}
	var own bytes.Buffer
	own.WriteByte('{')
	for dec.More() {
		token, err := dec.Token()
		if err != nil {
			return err
		}
		key := token.(string)
		kind, ok := kinds[key]
		if !ok {
			var value json.RawMessage
			if err := dec.Decode(&value); err != nil {
				return err
			}
			if prefix == "" {
				if own.Len() > 1 {
					own.WriteByte(',')
				}
				name, _ := json.Marshal(key)
				own.Write(name)
				own.WriteByte(':')
				own.Write(value)
			}
			continue
		}

		var children []json.RawMessage
		if err := dec.Decode(&children); err != nil {
			return fmt.Errorf("%s: %w", key, err)
		}
		for i, child := range children {
			if err := b.add(kind, prefix, child); err != nil {
				return fmt.Errorf("%s[%d]: %w", key, i, err)
			}
		}
	}
	if prefix == "" {
		own.WriteByte('}')
		var err error
		b.JSON, err = formatted(own.Bytes())
		return err
	}
	return nil
}

func (b *block) add(kind, prefix string, data []byte) error {
	if kind == "Block" {
		var child block
		if err := child.prepare(data); err != nil {
			return err
		}
		b.Subblocks = append(b.Subblocks, child)
		return nil
	}

	var d declaration
	if err := json.Unmarshal(data, &d); err != nil {
		return err
	}
	if d.Name == "" {
		return fmt.Errorf("missing name")
	}
	name := prefix + d.Name
	if kind == "Group" {
		return b.collect(data, name+".")
	}
	if kind == "Blackbox" {
		b.Unmapped = append(b.Unmapped, name)
		return nil
	}

	source, err := formatted(data)
	if err != nil {
		return err
	}

	addField := func(label string, a access) {
		if d.Count > 0 && a == (access{}) {
			b.Unmapped = append(b.Unmapped, label)
			return
		}
		b.Fields = append(b.Fields, field{Name: label, Doc: d.Doc, Kind: kind, Access: a, JSON: source})
	}

	addControl := func(suffix, op string, addr *int64) {
		if addr != nil {
			b.Controls = append(b.Controls, control{Name: name + suffix, Doc: d.Doc, Op: op, Addr: *addr, JSON: source})
		}
	}

	switch kind {
	case "IRQ":
		if d.EnableAccess.RegCount != 0 {
			addField(name+".enable", d.EnableAccess)
		}
		if d.Access.RegCount != 0 || d.EnableAccess.RegCount == 0 {
			addField(name, d.Access)
		}
		if d.Clear == "On Read" && d.Access.RegCount != 0 {
			addControl(".clear", "Read", &d.Access.StartAddr)
		} else {
			addControl(".clear", "Write", d.ClearAddr)
		}
	case "Proc", "Stream":
		if kind == "Proc" {
			addControl(".call", "Write", d.CallAddr)
			addControl(".exit", "Read", d.ExitAddr)
		} else {
			op := "Write"
			if len(d.Params) == 0 && len(d.Returns) != 0 {
				op = "Read"
			}
			addControl(".strobe", op, &d.StbAddr)
		}
		for _, param := range d.Params {
			if err := b.add("Parameter", name+".", param); err != nil {
				return err
			}
		}
		for _, ret := range d.Returns {
			if err := b.add("Return", name+".", ret); err != nil {
				return err
			}
		}
	default:
		addField(name, d.Access)
	}
	return nil
}
