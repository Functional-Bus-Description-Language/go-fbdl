package check

import "fmt"

func checkStandaloneConfigOrMask(block string, left, right *namedAccess) error {
	// Keep reporting the config first when a config and a mask collide.
	switch {
	case left.kind == standaloneConfig:
		return checkWritableNeighbor(block, "config", left, right)
	case right.kind == standaloneConfig:
		return checkWritableNeighbor(block, "config", right, left)
	case left.kind == standaloneMask:
		return checkWritableNeighbor(block, "mask", left, right)
	case right.kind == standaloneMask:
		return checkWritableNeighbor(block, "mask", right, left)
	default:
		return nil
	}
}

// Writing another field in the same register would also overwrite the config or mask.
func checkWritableNeighbor(block, kind string, field, other *namedAccess) error {
	addr := max(field.access.StartAddr, other.access.StartAddr)
	name := other.name
	if other.kind == readOnly {
		control := other.writeControl
		if control == nil || control.addr < field.access.StartAddr || control.addr > field.access.EndAddr {
			return nil
		}
		addr = control.addr
		name = control.name
	}

	return fmt.Errorf(
		"%s '%s.%s' cannot share register %d with '%s.%s' because both are writable",
		kind, block, field.name, addr, block, name,
	)
}
