package reg

import (
	"github.com/Functional-Bus-Description-Language/go-fbdl/internal/gap"
	"github.com/Functional-Bus-Description-Language/go-fbdl/pkg/fbdl/fn"
	"github.com/Functional-Bus-Description-Language/go-fbdl/pkg/fbdl/types"
)

// A gapPolicy specifies which accesses a field needs and which it leaves
// available to other fields.
type gapPolicy struct {
	required  gap.Type
	remaining gap.Type
}

// Statics and statuses have the same register access requirements.
func regReadOnly(field fn.Func, width, addr int64, gp *gap.Pool) (types.Access, int64) {
	policy := gapPolicy{required: gap.ReadOnly, remaining: gap.ReadWrite}
	return policy.place(field, width, addr, gp)
}

// Configs and masks have the same register access requirements.
func regWritable(field fn.Func, width, addr int64, gp *gap.Pool) (types.Access, int64) {
	policy := gapPolicy{required: gap.ReadWrite, remaining: gap.ReadOnly}
	return policy.place(field, width, addr, gp)
}

func (p gapPolicy) place(field fn.Func, width, addr int64, gp *gap.Pool) (types.Access, int64) {
	if field.IsArray {
		return p.array(addr, field.Count, width, gp)
	}
	return p.single(addr, width, gp)
}

// takeBits reserves the low bits of a gap. Only accesses allowed by both
// the previous occupants and the new field remain safe.
func (p gapPolicy) takeBits(gp *gap.Pool, width int64) (gap.Single, bool) {
	g, ok := gp.GetSingle(width, p.required)
	if ok && g.Width() > width {
		rest := g
		rest.StartBit += width
		rest.Type &= p.remaining
		gp.Add(rest)
	}
	return g, ok
}

func (p gapPolicy) single(addr, width int64, gp *gap.Pool) (types.Access, int64) {
	startAddr, startBit := addr, int64(0)
	if width <= busWidth {
		if g, ok := p.takeBits(gp, width); ok {
			return types.MakeSingleOneRegAccess(g.Addr, g.StartBit, width), addr
		}
	} else {
		// The first register must hold at least what the last register would
		// hold at bit-zero alignment, or the access would span an extra register.
		minWidth := (width-1)%busWidth + 1
		if g, ok := gp.GetTrailingSingle(addr-1, busWidth-1, minWidth, p.required); ok {
			startAddr, startBit = g.Addr, g.StartBit
		}
	}

	acs := types.MakeSingleAccess(startAddr, startBit, width)
	p.addGap(gp, acs.EndAddr, acs.EndAddr, acs.EndBit+1)
	return acs, acs.EndAddr + 1
}

func (p gapPolicy) array(addr, count, width int64, gp *gap.Pool) (types.Access, int64) {
	itemsPerReg := busWidth / width
	if count <= itemsPerReg {
		if g, ok := p.takeBits(gp, count*width); ok {
			return types.MakeArrayOneRegAccess(count, g.Addr, g.StartBit, width), addr
		}
	}
	// A repeated gap can fit one item per register even when a fresh
	// allocation would pack several items together.
	if g, ok := gp.GetArray(count, width, p.required); ok {
		acs := types.MakeArrayOneInRegAccess(count, g.StartAddr, g.StartBit, width)
		g.StartBit += width
		g.Type &= p.remaining
		if g.StartBit <= g.EndBit {
			gp.Add(g)
		}
		return acs, addr
	}

	var acs types.Access
	switch {
	case count <= itemsPerReg:
		acs = types.MakeArrayOneRegAccess(count, addr, 0, width)
		p.addGap(gp, addr, addr, acs.EndBit+1)
	case itemsPerReg == 0:
		acs = types.MakeArrayOneInNRegsAccess(count, addr, width)
		if acs.EndBit < busWidth-1 {
			stride := acs.RegCount / count
			gp.AddSingles(gap.Single{
				Addr:     addr + stride - 1,
				StartBit: acs.EndBit + 1,
				EndBit:   busWidth - 1,
				Type:     p.remaining,
			}, count, stride)
		}
	case itemsPerReg == 1:
		acs = types.MakeArrayOneInRegAccess(count, addr, 0, width)
		p.addGap(gp, addr, acs.EndAddr, acs.EndBit+1)
	case count%itemsPerReg == 0:
		acs = types.MakeArrayNInRegAccess(count, addr, width)
		p.addGap(gp, addr, acs.EndAddr, acs.EndBit+1)
	default:
		acs = types.MakeArrayNInRegMInEndRegAccess(count, addr, width)
		p.addGap(gp, addr, acs.EndAddr-1, acs.StartRegWidth)
		p.addGap(gp, acs.EndAddr, acs.EndAddr, acs.EndBit+1)
	}
	return acs, acs.EndAddr + 1
}

// addGap records the unused high bits of freshly allocated registers.
func (p gapPolicy) addGap(gp *gap.Pool, first, last, startBit int64) {
	if startBit < busWidth {
		gp.Add(gap.Array{
			StartAddr: first,
			EndAddr:   last,
			StartBit:  startBit,
			EndBit:    busWidth - 1,
			Type:      p.remaining,
		})
	}
}
