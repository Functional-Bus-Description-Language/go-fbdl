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

func regStatusSingle(st *fn.Status, addr int64, gp *gap.Pool) int64 {
	gapType := gap.ReadWrite
	if st.ReadValue != "" {
		// Reading another field in this register would consume the first read.
		gapType = gap.WriteOnly
	} else if g, ok := gp.GetSingle(st.Width, gap.ReadOnly); ok {
		st.Access = types.MakeSingleAccess(g.Addr, g.StartBit, st.Width)
		g.StartBit = st.Access.EndBit + 1
		if g.StartBit <= g.EndBit {
			gp.Add(g)
		}
		return addr
	}

	st.Access = types.MakeSingleAccess(addr, 0, st.Width)
	if st.Access.EndBit < busWidth-1 {
		gp.Add(gap.Single{
			Addr:     st.Access.EndAddr,
			StartBit: st.Access.EndBit + 1,
			EndBit:   busWidth - 1,
			Type:     gapType,
		})
	}

	return addr + st.Access.RegCount
}

func regStatusArray(st *fn.Status, addr int64, gp *gap.Pool) int64 {
	var acs types.Access

	// TODO: In all below branches a potential gap can be added.
	if st.Count*st.Width <= busWidth {
		acs = types.MakeArrayOneRegAccess(st.Count, addr, 0, st.Width)
	} else if busWidth/2 < st.Width && st.Width <= busWidth {
		acs = types.MakeArrayOneInRegAccess(st.Count, addr, 0, st.Width)
	} else if st.Width <= busWidth/2 && st.Count%(busWidth/st.Width) == 0 {
		acs = types.MakeArrayNInRegAccess(st.Count, addr, st.Width)
	} else if st.Width <= busWidth/2 {
		acs = types.MakeArrayNInRegMInEndRegAccess(st.Count, addr, st.Width)
	} else if st.Width > busWidth {
		acs = types.MakeArrayOneInNRegsAccess(st.Count, addr, st.Width)
	} else {
		panic("unimplemented")
	}

	addr += acs.RegCount

	st.Access = acs

	return addr
}

// regNonAtomicStatus registerifies a Non-Atomic Status functionality.
func regNonAtomicStatus(st *fn.Status, addr int64, gp *gap.Pool) int64 {
	if st.IsArray {
		return regStatusArray(st, addr, gp)
	}
	return regStatusSingle(st, addr, gp)
}
