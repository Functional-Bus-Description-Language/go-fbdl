package check

import (
	"fmt"

	"github.com/Functional-Bus-Description-Language/go-fbdl/pkg/fbdl/fn"
)

// Checks whether blocks address spaces are within parent block address space and makes sure they do not overlap.
func checkBlockAddrSpaces(bus *fn.Block) error {
	return checkSubblockAddrSpaces(bus, bus.Name)
}

func checkSubblockAddrSpaces(blk *fn.Block, path string) error {
	for i, subblk := range blk.Subblocks {
		subpath := path + "." + subblk.Name
		if subblk.AddrSpace.Start <= subblk.AddrSpace.End {
			if !subblk.AddrSpace.IsWithin(blk.AddrSpace) {
				return fmt.Errorf(
					"'%s' address space (%s) is outside parent block '%s' (%s)",
					subpath, subblk.AddrSpace, path, blk.AddrSpace,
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
