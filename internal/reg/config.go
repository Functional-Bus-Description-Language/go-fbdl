package reg

import (
	"github.com/Functional-Bus-Description-Language/go-fbdl/pkg/fbdl/fn"

	"github.com/Functional-Bus-Description-Language/go-fbdl/internal/gap"
)

func regConfig(cfg *fn.Config, addr int64, gp *gap.Pool) int64 {
	cfg.Access, addr = regWritable(cfg.Func, cfg.Width, cfg.ReadValue, addr, gp)
	return addr
}
