package reg

import (
	"github.com/Functional-Bus-Description-Language/go-fbdl/pkg/fbdl/fn"

	"github.com/Functional-Bus-Description-Language/go-fbdl/internal/gap"
)

func regConfig(cfg *fn.Config, addr int64, gp *gap.Pool) int64 {
	policy := gapPolicy{required: gap.ReadWrite, remaining: gap.ReadOnly}
	if cfg.ReadValue != "" {
		// An unrelated read consumes the first read and a write changes the config.
		policy = gapPolicy{}
	}

	if cfg.IsArray {
		cfg.Access, addr = policy.array(addr, cfg.Count, cfg.Width, gp)
	} else {
		cfg.Access, addr = policy.single(addr, cfg.Width, gp)
	}
	return addr
}
