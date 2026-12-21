package check

import "fmt"

// Writing another field in the same register would also overwrite the config.
func checkStandaloneConfig(block string, cfg, other *namedAccess) error {
	if cfg.kind != standaloneConfig && other.kind != standaloneConfig {
		return nil
	}
	if cfg.kind != standaloneConfig {
		cfg, other = other, cfg
	}

	addr := max(cfg.access.StartAddr, other.access.StartAddr)
	name := other.name
	if other.kind == readOnly {
		control := other.writeControl
		if control == nil || control.addr < cfg.access.StartAddr || control.addr > cfg.access.EndAddr {
			return nil
		}
		addr = control.addr
		name = control.name
	}

	return fmt.Errorf(
		"config '%s.%s' cannot share register %d with '%s.%s' because both are writable",
		block, cfg.name, addr, block, name,
	)
}
