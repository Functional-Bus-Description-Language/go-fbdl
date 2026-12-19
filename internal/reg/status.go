package reg

import (
	"github.com/Functional-Bus-Description-Language/go-fbdl/pkg/fbdl/fn"
	"github.com/Functional-Bus-Description-Language/go-fbdl/pkg/fbdl/types"

	"github.com/Functional-Bus-Description-Language/go-fbdl/internal/gap"
)

// regAtomicStatus registerifies an atomic Status functionality.
func regAtomicStatus(st *fn.Status, addr int64, gp *gap.Pool) int64 {
	if st.IsArray {
		return regStatusArray(st, addr, gp)
	}
	return regStatusSingle(st, addr, gp)
}

// regNonAtomicStatus registerifies a non-atomic Status functionality.
func regNonAtomicStatus(st *fn.Status, addr int64, gp *gap.Pool) int64 {
	if st.IsArray {
		return regStatusArray(st, addr, gp)
	}
	return regStatusSingle(st, addr, gp)
}

// takeStatusBits reserves the low width bits of a readable gap and leaves
// the remainder with its original access restrictions.
func takeStatusBits(gp *gap.Pool, width int64) (gap.Single, bool) {
	g, ok := gp.GetSingle(width, gap.ReadOnly)
	if ok && g.Width() > width {
		rest := g
		rest.StartBit += width
		gp.Add(rest)
	}
	return g, ok
}

func regStatusSingle(st *fn.Status, addr int64, gp *gap.Pool) int64 {
	gapType := gap.ReadWrite
	startAddr, startBit := addr, int64(0)
	if st.ReadValue != "" {
		// Reading another field in this register would consume the first read.
		gapType = gap.WriteOnly
	} else if st.Width <= busWidth {
		if g, ok := takeStatusBits(gp, st.Width); ok {
			st.Access = types.MakeSingleOneRegAccess(g.Addr, g.StartBit, st.Width)
			return addr
		}
	} else {
		// The first register must hold at least what the last register would
		// hold at bit-zero alignment, or the access would span an extra register.
		minWidth := (st.Width-1)%busWidth + 1
		if g, ok := gp.GetTrailingSingle(addr-1, busWidth-1, minWidth, gap.ReadOnly); ok {
			startAddr, startBit = g.Addr, g.StartBit
		}
	}

	st.Access = types.MakeSingleAccess(startAddr, startBit, st.Width)
	addStatusGap(gp, st.Access.EndAddr, st.Access.EndAddr, st.Access.EndBit+1, gapType)
	return st.Access.EndAddr + 1
}

func regStatusArray(st *fn.Status, addr int64, gp *gap.Pool) int64 {
	count, width := st.Count, st.Width
	itemsPerReg := busWidth / width
	gapType := gap.ReadWrite
	if st.ReadValue != "" {
		gapType = gap.WriteOnly
	} else {
		if count <= itemsPerReg {
			if g, ok := takeStatusBits(gp, count*width); ok {
				st.Access = types.MakeArrayOneRegAccess(count, g.Addr, g.StartBit, width)
				return addr
			}
		}
		// A repeated gap can fit one item per register even when a fresh
		// allocation would pack several items together.
		if g, ok := gp.GetArray(count, width, gap.ReadOnly); ok {
			st.Access = types.MakeArrayOneInRegAccess(count, g.StartAddr, g.StartBit, width)
			g.StartBit += width
			if g.StartBit <= g.EndBit {
				gp.Add(g)
			}
			return addr
		}
	}

	var acs types.Access
	switch {
	case count <= itemsPerReg:
		acs = types.MakeArrayOneRegAccess(count, addr, 0, width)
		addStatusGap(gp, addr, addr, acs.EndBit+1, gapType)
	case itemsPerReg == 0:
		acs = types.MakeArrayOneInNRegsAccess(count, addr, width)
		if acs.EndBit < busWidth-1 {
			stride := acs.RegCount / count
			gp.AddSingles(gap.Single{
				Addr:     addr + stride - 1,
				StartBit: acs.EndBit + 1,
				EndBit:   busWidth - 1,
				Type:     gapType,
			}, count, stride)
		}
	case itemsPerReg == 1:
		acs = types.MakeArrayOneInRegAccess(count, addr, 0, width)
		addStatusGap(gp, addr, acs.EndAddr, acs.EndBit+1, gapType)
	case count%itemsPerReg == 0:
		acs = types.MakeArrayNInRegAccess(count, addr, width)
		addStatusGap(gp, addr, acs.EndAddr, acs.EndBit+1, gapType)
	default:
		acs = types.MakeArrayNInRegMInEndRegAccess(count, addr, width)
		addStatusGap(gp, addr, acs.EndAddr-1, acs.StartRegWidth, gapType)
		addStatusGap(gp, acs.EndAddr, acs.EndAddr, acs.EndBit+1, gapType)
	}

	st.Access = acs
	return acs.EndAddr + 1
}

// addStatusGap records the unused high bits of freshly allocated registers.
func addStatusGap(gp *gap.Pool, first, last, startBit int64, gapType gap.Type) {
	if startBit < busWidth {
		gp.Add(gap.Array{
			StartAddr: first,
			EndAddr:   last,
			StartBit:  startBit,
			EndBit:    busWidth - 1,
			Type:      gapType,
		})
	}
}
