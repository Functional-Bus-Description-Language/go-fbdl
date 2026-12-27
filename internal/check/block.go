package check

import (
	"fmt"

	"github.com/Functional-Bus-Description-Language/go-fbdl/pkg/fbdl/fn"
	"github.com/Functional-Bus-Description-Language/go-fbdl/pkg/fbdl/types"
)

// Each subblock must fit within one parent instance and be disjoint from its siblings.
func checkBlockAddrSpaces(bus *fn.Block) error {
	return checkSubblockAddrSpaces(bus, bus.Name)
}

func checkSubblockAddrSpaces(blk *fn.Block, path string) error {
	localSpace := types.SingleRange{Start: 0, End: blk.Sizes.Aligned - 1}
	for i, subblk := range blk.Subblocks {
		subpath := path + "." + subblk.Name
		if subblk.AddrSpace.Start <= subblk.AddrSpace.End {
			if !subblk.AddrSpace.IsWithin(localSpace) {
				return fmt.Errorf(
					"'%s' address space (%s) is outside parent block '%s' (%s)",
					subpath, subblk.AddrSpace, path, localSpace,
				)
			}

			for _, sibling := range blk.Subblocks[:i] {
				if !subblk.AddrSpace.Overlaps(sibling.AddrSpace) {
					continue
				}
				return fmt.Errorf(
					"address spaces of '%s' (%s) and '%s' (%s) overlap",
					subpath, subblk.AddrSpace, path+"."+sibling.Name, sibling.AddrSpace,
				)
			}
		}

		if err := checkSubblockAddrSpaces(subblk, subpath); err != nil {
			return err
		}
	}

	return nil
}

// Groups use the enclosing block's reset. Subblocks are checked independently.
func checkBlockReset(block *fn.Block) error {
	if block.Reset != "" {
		return nil
	}

	const msg = "'reset-value' on %s '%s.%s' requires 'reset' on '%s'"
	check := func(prefix string, configs []*fn.Config, masks []*fn.Mask) error {
		for _, cfg := range configs {
			if cfg.ResetValue != "" {
				return fmt.Errorf(msg, "config", prefix, cfg.Name, block.Name)
			}
		}
		for _, mask := range masks {
			if mask.ResetValue != "" {
				return fmt.Errorf(msg, "mask", prefix, mask.Name, block.Name)
			}
		}
		return nil
	}

	if err := check(block.Name, block.Configs, block.Masks); err != nil {
		return err
	}
	for _, group := range block.Groups {
		if err := check(block.Name+"."+group.Name, group.Configs, group.Masks); err != nil {
			return err
		}
	}
	return nil
}
