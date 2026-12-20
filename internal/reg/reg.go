package reg

import (
	"log"
	"sort"

	"github.com/Functional-Bus-Description-Language/go-fbdl/pkg/fbdl/fn"
	"github.com/Functional-Bus-Description-Language/go-fbdl/pkg/fbdl/types"

	"github.com/Functional-Bus-Description-Language/go-fbdl/internal/gap"
	"github.com/Functional-Bus-Description-Language/go-fbdl/internal/util"
)

var busAlign int64
var busWidth int64

func Registerify(bus *fn.Block, addTimestamp bool) {
	busAlign = bus.Align
	busWidth = bus.Width
	types.Init(busWidth)

	// addr is currently block internal access address, not global address.
	// 0 is reserved for ID, even if ID is not generated.
	addr := int64(1)

	addr = regFunctionalities(bus, addr)

	timestampAddr := addr
	if addTimestamp {
		addr += 1
	}

	sizes := types.Sizes{}

	sizes.Own = addr
	sizes.Cumulated = addr

	for _, sb := range bus.Subblocks {
		sbSizes := regBlock(sb)
		sizes.Cumulated += sb.Count * sbSizes.Cumulated
		sizes.Aligned += sb.Count * sbSizes.Aligned
	}

	bus.Sizes = alignBlockSizes(sizes, bus.Align)

	// Base address property is not yet supported, so it starts from 0.
	assignGlobalAccessAddresses(bus, 0)

	if bus.HasFunctionality("ID") {
		log.Fatalf("'ID' is reserved functionality name in main bus")
	}
	id := id()
	id.Access = types.MakeSingleAccess(0, 0, id.Width)
	hash := int64(bus.Hash())
	if busWidth < 32 {
		hash = hash & ((1 << busWidth) - 1)
	}
	// Ignore error, the value has been trimmed to the proper width.
	id.InitValue, _ = types.BitStrFromInt(types.Int(hash), busWidth)
	bus.Statics = append(bus.Statics, id)

	if addTimestamp {
		if bus.HasFunctionality("TIMESTAMP") {
			log.Fatalf("'TIMESTAMP' is reserved functionality name in main bus")
		}
		ts := timestamp()
		ts.Access = types.MakeSingleAccess(timestampAddr, 0, busWidth)
		bus.Statics = append(bus.Statics, ts)
	}
}

func regFunctionalities(blk *fn.Block, addr int64) int64 {
	for _, proc := range blk.Procs {
		addr = regProc(proc, addr)
	}
	for _, stream := range blk.Streams {
		addr = regStream(stream, addr)
	}

	// Data arrays precede data singles. Keep one gap pool for the whole block.
	var gp gap.Pool
	for _, arrays := range []bool{true, false} {
		addr = regStatics(blk, addr, &gp, arrays)
		addr = regConfigs(blk, addr, &gp, arrays)
		addr = regMasks(blk, addr, arrays)
		addr = regStatuses(blk, addr, &gp, arrays)
	}

	for _, arrays := range []bool{true, false} {
		for _, irq := range blk.Irqs {
			if irq.IsArray == arrays {
				addr = regIrq(irq, addr, &gp)
			}
		}
	}
	return addr
}

func regStatics(blk *fn.Block, addr int64, gp *gap.Pool, arrays bool) int64 {
	var statics []*fn.Static
	for _, st := range blk.Statics {
		if st.IsArray == arrays {
			statics = append(statics, st)
		}
	}
	sort.SliceStable(statics, func(i, j int) bool {
		return statics[i].Width > statics[j].Width
	})
	for _, st := range statics {
		addr = regStatic(st, addr, gp)
	}
	return addr
}

func regConfigs(blk *fn.Block, addr int64, gp *gap.Pool, arrays bool) int64 {
	var configs []*fn.Config
	for _, cfg := range blk.Configs {
		if cfg.IsArray == arrays {
			configs = append(configs, cfg)
		}
	}
	sort.SliceStable(configs, func(i, j int) bool {
		if configs[i].Atomic != configs[j].Atomic {
			return configs[i].Atomic
		}
		return configs[i].Width > configs[j].Width
	})
	for _, cfg := range configs {
		addr = regConfig(cfg, addr, gp)
	}
	return addr
}

func regMasks(blk *fn.Block, addr int64, arrays bool) int64 {
	var masks []*fn.Mask
	for _, mask := range blk.Masks {
		if mask.IsArray == arrays {
			masks = append(masks, mask)
		}
	}
	sort.SliceStable(masks, func(i, j int) bool {
		if masks[i].Atomic != masks[j].Atomic {
			return masks[i].Atomic
		}
		return masks[i].Width > masks[j].Width
	})
	for _, mask := range masks {
		addr = regMask(mask, addr)
	}
	return addr
}

func regStatuses(blk *fn.Block, addr int64, gp *gap.Pool, arrays bool) int64 {
	var statuses []*fn.Status
	for _, st := range blk.Statuses {
		if st.IsArray == arrays {
			statuses = append(statuses, st)
		}
	}
	sort.SliceStable(statuses, func(i, j int) bool {
		if statuses[i].Atomic != statuses[j].Atomic {
			return statuses[i].Atomic
		}
		return statuses[i].Width > statuses[j].Width
	})
	for _, st := range statuses {
		if st.Atomic {
			addr = regAtomicStatus(st, addr, gp)
		} else {
			addr = regNonAtomicStatus(st, addr, gp)
		}
	}
	return addr
}

func regBlock(blk *fn.Block) types.Sizes {
	addr := int64(0)

	addr = regFunctionalities(blk, addr)
	sizes := types.Sizes{Own: addr, Cumulated: addr, Aligned: 0}

	for _, sb := range blk.Subblocks {
		b := regBlock(sb)
		sizes.Cumulated += sb.Count * b.Cumulated
		sizes.Aligned += sb.Count * b.Aligned
	}

	align := blk.Align
	if align == 0 {
		align = busAlign
	}

	blk.Sizes = alignBlockSizes(sizes, align)

	return blk.Sizes
}

func alignBlockSizes(sizes types.Sizes, align int64) types.Sizes {
	if align == 0 {
		sizes.OwnAligned = util.AlignToPowerOf2(sizes.Own)
		sizes.Aligned = util.AlignToPowerOf2(sizes.OwnAligned + sizes.Aligned)
	} else {
		sizes.OwnAligned = util.AlignToMultipleOf(sizes.Own, align)
		sizes.Aligned = util.AlignToMultipleOf(sizes.OwnAligned+sizes.Aligned, align)
	}

	return sizes
}
