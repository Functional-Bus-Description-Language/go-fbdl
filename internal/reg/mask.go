package reg

import (
	"github.com/Functional-Bus-Description-Language/go-fbdl/pkg/fbdl/fn"

	"github.com/Functional-Bus-Description-Language/go-fbdl/internal/gap"
)

func regMask(mask *fn.Mask, addr int64, gp *gap.Pool) int64 {
	mask.Access, addr = regWritable(mask.Func, mask.Width, mask.ReadValue, addr, gp)
	return addr
}
