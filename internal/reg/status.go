package reg

import (
	"github.com/Functional-Bus-Description-Language/go-fbdl/pkg/fbdl/fn"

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

func statusGapPolicy(st *fn.Status) gapPolicy {
	if st.ReadValue != "" {
		// Reading another field in this register would consume the first read.
		return gapPolicy{remaining: gap.WriteOnly}
	}
	return gapPolicy{required: gap.ReadOnly, remaining: gap.ReadWrite}
}

func regStatusSingle(st *fn.Status, addr int64, gp *gap.Pool) int64 {
	st.Access, addr = statusGapPolicy(st).single(addr, st.Width, gp)
	return addr
}

func regStatusArray(st *fn.Status, addr int64, gp *gap.Pool) int64 {
	st.Access, addr = statusGapPolicy(st).array(addr, st.Count, st.Width, gp)
	return addr
}
