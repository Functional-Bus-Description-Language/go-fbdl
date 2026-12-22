package reg

import (
	"github.com/Functional-Bus-Description-Language/go-fbdl/pkg/fbdl/fn"

	"github.com/Functional-Bus-Description-Language/go-fbdl/internal/gap"
)

func regStatus(st *fn.Status, addr int64, gp *gap.Pool) int64 {
	st.Access, addr = regReadOnly(st.Func, st.Width, addr, gp)
	return addr
}
