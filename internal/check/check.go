package check

import (
	"errors"
	"sync"

	"github.com/Functional-Bus-Description-Language/go-fbdl/pkg/fbdl/fn"
)

// Bus runs checks on a registerified bus concurrently and returns their errors.
// Each check must treat the register map as read-only.
func Bus(bus *fn.Block) error {
	checks := [...]func(*fn.Block) error{
		checkBlockAddrSpaces,
	}
	results := make([]error, len(checks))

	var wg sync.WaitGroup
	wg.Add(len(checks))
	for i, check := range checks {
		go func() {
			defer wg.Done()
			results[i] = check(bus)
		}()
	}
	wg.Wait()

	return errors.Join(results...)
}
