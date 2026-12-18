package check

import (
	"errors"
	"sync"

	"github.com/Functional-Bus-Description-Language/go-fbdl/pkg/fbdl/fn"
)

// Bus validates block address spaces before running the remaining checks
// concurrently for each block. Checks must treat the register map as read-only.
func Bus(bus *fn.Block) error {
	if err := checkBlockAddrSpaces(bus); err != nil {
		return err
	}

	checks := []func(*fn.Block) error{
		checkBlockAccesses,
		checkOutEdgeIRQAccesses,
		checkStaticReadValues,
	}

	blocks := []*fn.Block{bus}
	for i := 0; i < len(blocks); i++ {
		blocks = append(blocks, blocks[i].Subblocks...)
	}
	results := make([]error, len(blocks)*len(checks))

	var wg sync.WaitGroup
	wg.Add(len(results))
	for i, block := range blocks {
		for j, check := range checks {
			go func() {
				defer wg.Done()
				results[i*len(checks)+j] = check(block)
			}()
		}
	}
	wg.Wait()

	return errors.Join(results...)
}
