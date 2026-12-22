package viz

import (
	"cmp"
	"encoding/json"
	"fmt"
	"slices"
)

type block struct {
	blockInfo
	JSON      string
	Subblocks []block
	Fields    []field
	Controls  []control
	Unmapped  []string
}

// Each group is a contiguous run of items starting at StartBit. Groups
// repeat at a fixed register stride, with padding between runs. This keeps
// the viewer model proportional to declarations, even for large arrays.
type field struct {
	Name, Doc, Kind             string
	JSON                        string
	Access                      access
	ItemsPerGroup, RegsPerGroup int64
}

type control struct {
	Name, Doc, Op, JSON string
	Addr                int64
}

// JavaScript uses Number for register and bit offsets.
const maxExact = 1<<53 - 1

func (b *block) prepare(data []byte) error {
	if err := json.Unmarshal(data, &b.blockInfo); err != nil {
		return err
	}
	width := b.Width
	if b.Name == "" || width <= 0 || width > maxExact || b.Count < 1 || b.Count > maxExact ||
		b.Sizes.Own < 0 || b.Sizes.Aligned < b.Sizes.Own || b.Sizes.Aligned > maxExact ||
		b.AddrSpace.Start < 0 || b.AddrSpace.End > maxExact {
		return fmt.Errorf("invalid or out-of-range bus or block %q", b.Name)
	}

	b.Fields = []field{}
	b.Controls = []control{}
	if err := b.collect(data, ""); err != nil {
		return err
	}

	for i := range b.Fields {
		f := &b.Fields[i]
		if err := f.layout(width, b.Sizes.Own); err != nil {
			return fmt.Errorf("%s.%s: %w", b.Name, f.Name, err)
		}
	}
	for _, c := range b.Controls {
		if c.Addr < 0 || c.Addr >= b.Sizes.Own {
			return fmt.Errorf("%s.%s: invalid control address %d", b.Name, c.Name, c.Addr)
		}
	}

	slices.SortStableFunc(b.Fields, func(left, right field) int {
		return cmp.Or(
			cmp.Compare(left.Access.StartAddr, right.Access.StartAddr),
			cmp.Compare(left.Access.StartBit, right.Access.StartBit),
		)
	})

	slices.SortStableFunc(b.Controls, func(left, right control) int {
		return cmp.Compare(left.Addr, right.Addr)
	})

	for i := range b.Subblocks {
		child := &b.Subblocks[i]
		if child.Width != width || child.Sizes.Aligned > b.Sizes.Aligned/child.Count ||
			child.AddrSpace.Start < b.Sizes.Own || child.AddrSpace.End >= b.Sizes.Aligned ||
			child.AddrSpace.End-child.AddrSpace.Start+1 != child.Count*child.Sizes.Aligned {
			return fmt.Errorf("%s.%s: invalid address space", b.Name, child.Name)
		}
	}
	return nil
}

func (f *field) layout(width, size int64) error {
	a := f.Access
	if a.RegWidth != width || a.StartAddr < 0 || a.EndAddr < a.StartAddr || a.EndAddr >= size ||
		a.RegCount != a.EndAddr-a.StartAddr+1 || a.StartBit < 0 || a.StartBit >= width ||
		a.ItemCount <= 0 || a.ItemCount > maxExact || a.ItemWidth <= 0 || a.ItemWidth > maxExact/a.ItemCount {
		return fmt.Errorf("invalid access dimensions")
	}

	f.ItemsPerGroup, f.RegsPerGroup = a.ItemCount, a.RegCount
	switch a.Type {
	case "SingleOneReg", "SingleNRegs", "ArrayOneReg", "ArrayNRegs":
		// All items form a single contiguous bit string.
	case "ArrayOneInReg":
		f.ItemsPerGroup, f.RegsPerGroup = 1, 1
	case "ArrayNInReg", "ArrayNInRegMInEndReg":
		f.ItemsPerGroup, f.RegsPerGroup = width/a.ItemWidth, 1
	case "ArrayOneInNRegs":
		f.ItemsPerGroup, f.RegsPerGroup = 1, (a.ItemWidth-1)/width+1
	default:
		return fmt.Errorf("unknown access type %q", a.Type)
	}

	if f.ItemsPerGroup == 0 {
		return fmt.Errorf("no items fit in a register")
	}
	last := a.ItemCount - 1
	lastBit := a.StartBit + (last%f.ItemsPerGroup+1)*a.ItemWidth - 1
	lastReg := last/f.ItemsPerGroup*f.RegsPerGroup + lastBit/width
	if lastReg != a.RegCount-1 || lastBit%width != a.EndBit {
		return fmt.Errorf("inconsistent access end")
	}
	return nil
}
