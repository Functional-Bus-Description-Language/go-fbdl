package reg

import (
	"github.com/Functional-Bus-Description-Language/go-fbdl/pkg/fbdl/fn"

	"github.com/Functional-Bus-Description-Language/go-fbdl/internal/gap"
)

func regStatus(st *fn.Status, addr int64, gp *gap.Pool) int64 {
	policy := gapPolicy{required: gap.ReadOnly, remaining: gap.ReadWrite}
	st.Access, addr = policy.place(st.Func, st.Width, addr, gp)
	return addr
}
