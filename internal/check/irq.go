package check

import (
	"fmt"

	"github.com/Functional-Bus-Description-Language/go-fbdl/pkg/fbdl/fn"
	"github.com/Functional-Bus-Description-Language/go-fbdl/pkg/fbdl/types"
)

func checkOutEdgeIRQAccesses(block *fn.Block) error {
	check := func(prefix string, irqs []*fn.Irq) error {
		for _, irq := range irqs {
			if irq.OutTrigger == "Edge" && irq.Access != (types.Access{}) {
				return fmt.Errorf(
					`irq '%s.%s' must not have Access set when 'out-trigger' is "Edge", such irq does not require register`,
					prefix, irq.Name,
				)
			}
		}
		return nil
	}

	if err := check(block.Name, block.Irqs); err != nil {
		return err
	}
	for _, group := range block.Groups {
		if err := check(block.Name+"."+group.Name, group.Irqs); err != nil {
			return err
		}
	}

	return nil
}
