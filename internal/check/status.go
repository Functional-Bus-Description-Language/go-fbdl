package check

import "fmt"

// checkStatusReadValue checks two accesses that share at least one register.
// Reading any field consumes the status's first read, even across disjoint bits.
// Members of the same group can intentionally be read together.
func checkStatusReadValue(block string, status, other *namedAccess) error {
	if !status.statusReadValue && !other.statusReadValue {
		return nil
	}
	if !status.statusReadValue {
		status, other = other, status
	}
	if status.group != nil && status.group == other.group {
		return nil
	}

	addr := max(status.access.StartAddr, other.access.StartAddr)
	name := other.name
	if other.param {
		// Parameters are write-only, but a delayed procedure without returns
		// uses its final parameter register for the exit read.
		if other.proc == nil || other.proc.ExitAddr == nil {
			return nil
		}
		exit := *other.proc.ExitAddr
		if exit < addr || exit > min(status.access.EndAddr, other.access.EndAddr) {
			return nil
		}
		addr = exit
		name = other.proc.Name + ".exit"
	}

	return fmt.Errorf(
		"status '%s.%s' cannot share register %d with '%s.%s' because it has 'read-value' set",
		block, status.name, addr, block, name,
	)
}
