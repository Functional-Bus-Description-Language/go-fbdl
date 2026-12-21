package fn

import (
	"encoding/json"
	"fmt"
	"hash/adler32"

	"github.com/Functional-Bus-Description-Language/go-fbdl/pkg/fbdl/cnst"
	"github.com/Functional-Bus-Description-Language/go-fbdl/pkg/fbdl/types"
)

type Block struct {
	Func

	Align   int64
	Masters int64
	Reset   string
	Width   int64

	Sizes types.Sizes

	// AddrSpace is the inclusive range of register offsets within one instance
	// of the immediate parent. It covers all elements of a block array.
	// The main bus starts at zero.
	AddrSpace types.SingleRange

	Consts cnst.Container

	Blackboxes []*Blackbox
	Configs    []*Config
	Groups     []*Group
	Irqs       []*Irq
	Masks      []*Mask
	Procs      []*Proc
	Statics    []*Static
	Statuses   []*Status
	Streams    []*Stream
	Subblocks  []*Block
}

func (blk Block) Type() string { return "block" }

// StartAddr returns the offset of the first instance within its parent.
func (blk *Block) StartAddr() int64 {
	return blk.AddrSpace.Start
}

// InstanceBaseAddr returns the global base address of the selected instance.
// Pass the parent instance's global base address, or zero for the main bus.
// It panics if index is outside [0, Count). Use index zero for a single block.
func (blk *Block) InstanceBaseAddr(parentBaseAddr, index int64) int64 {
	if index < 0 || index >= blk.Count {
		panic("block instance index out of range")
	}

	return parentBaseAddr + blk.StartAddr() + index*blk.Sizes.Aligned
}

// HasFunctionality reports whether a direct child of the block has the given name.
func (blk *Block) HasFunctionality(name string) bool {
	return hasName(blk.Blackboxes, name) ||
		hasName(blk.Configs, name) ||
		hasName(blk.Groups, name) ||
		hasName(blk.Irqs, name) ||
		hasName(blk.Masks, name) ||
		hasName(blk.Procs, name) ||
		hasName(blk.Statics, name) ||
		hasName(blk.Statuses, name) ||
		hasName(blk.Streams, name) ||
		hasName(blk.Subblocks, name)
}

func hasName[T Functionality](funcs []T, name string) bool {
	for _, f := range funcs {
		if f.GetName() == name {
			return true
		}
	}
	return false
}

func (blk *Block) ToJSON() []byte {
	bytes, err := json.MarshalIndent(blk, "", "  ")
	if err != nil {
		panic(fmt.Sprintf("'%s' block json marshalling failed: %v", blk.Name, err))
	}

	return bytes
}

func (blk *Block) Hash() uint32 {
	bytes := blk.ToJSON()

	return adler32.Checksum(bytes)
}
