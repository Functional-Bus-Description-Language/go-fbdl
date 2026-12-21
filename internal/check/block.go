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
