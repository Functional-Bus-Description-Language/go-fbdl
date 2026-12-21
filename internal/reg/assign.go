package reg

import (
	"sort"
	"strings"

	"github.com/Functional-Bus-Description-Language/go-fbdl/pkg/fbdl/fn"
	"github.com/Functional-Bus-Description-Language/go-fbdl/pkg/fbdl/types"
)

// assignBlockAddrSpaces places blk at offset within one instance of its parent.
func assignBlockAddrSpaces(blk *fn.Block, offset int64) {
	size := blk.Sizes.Aligned
	if blk.IsArray {
		size *= blk.Count
	}
	blk.AddrSpace = types.SingleRange{Start: offset, End: offset + size - 1}

	if len(blk.Subblocks) == 0 {
		return
	}

	sortFunc := func(i, j int) bool {
		sizei := blk.Subblocks[i].Sizes.Aligned
		sizej := blk.Subblocks[j].Sizes.Aligned

		namei := blk.Subblocks[i].Name
		namej := blk.Subblocks[j].Name

		if sizei < sizej {
			return true
		} else if sizei > sizej {
			return false
		} else {
			if strings.Compare(namei, namej) < 0 {
				return true
			} else {
				return false
			}
		}
	}
	sort.Slice(blk.Subblocks, sortFunc)

	// Pack subblocks from the end of one instance, largest first.
	subblockOffset := blk.Sizes.Aligned
	for i := len(blk.Subblocks) - 1; i >= 0; i-- {
		sb := blk.Subblocks[i]
		subblockOffset -= sb.Count * sb.Sizes.Aligned
		assignBlockAddrSpaces(sb, subblockOffset)
	}
}
