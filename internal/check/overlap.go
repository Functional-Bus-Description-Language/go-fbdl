package check

import (
	"cmp"
	"fmt"
	"math"
	"slices"

	"github.com/Functional-Bus-Description-Language/go-fbdl/pkg/fbdl/fn"
	"github.com/Functional-Bus-Description-Language/go-fbdl/pkg/fbdl/types"
)

type namedAccess struct {
	name            string
	access          types.Access
	group           *fn.Group
	statusReadValue bool
	param           bool
	proc            *fn.Proc
}

func checkBlockAccesses(block *fn.Block) error {
	accesses := blockAccesses(block)
	slices.SortStableFunc(accesses, func(a, b namedAccess) int {
		return cmp.Compare(a.access.StartAddr, b.access.StartAddr)
	})

	for i, left := range accesses {
		for _, right := range accesses[i+1:] {
			if right.access.StartAddr > left.access.EndAddr {
				break
			}
			addr, bits, overlaps := accessOverlap(left.access, right.access)
			if overlaps {
				location := fmt.Sprintf("register %d", addr)
				if bits.End != math.MaxInt64 {
					location += fmt.Sprintf(", bits %s", bits)
				}
				return fmt.Errorf(
					"accesses of '%s.%s' and '%s.%s' overlap at %s",
					block.Name, left.name, block.Name, right.name, location,
				)
			}
			if err := checkStatusReadValue(block.Name, &left, &right); err != nil {
				return err
			}
		}
	}

	return nil
}

func blockAccesses(block *fn.Block) []namedAccess {
	var accesses []namedAccess
	add := func(name string, access types.Access) *namedAccess {
		if access.RegCount <= 0 || access.ItemWidth <= 0 {
			return nil
		}
		accesses = append(accesses, namedAccess{name: name, access: access})
		return &accesses[len(accesses)-1]
	}

	addStatus := func(prefix string, status *fn.Status) {
		if a := add(prefix+status.Name, status.Access); a != nil {
			a.statusReadValue = status.ReadValue != ""
		}
	}

	addControl := func(name string, addr *int64, firstAccess int) {
		if addr == nil {
			return
		}

		// A control can share a register with its own data. A standalone
		// control occupies the address regardless of the register width.
		for _, own := range accesses[firstAccess:] {
			if own.access.StartAddr <= *addr && *addr <= own.access.EndAddr {
				return
			}
		}
		accesses = append(accesses, namedAccess{name: name, access: types.Access{
			StartAddr: *addr,
			EndAddr:   *addr,
			EndBit:    math.MaxInt64,
		}})
	}

	addIRQ := func(prefix string, irq *fn.Irq) {
		firstAccess := len(accesses)
		add(prefix+irq.Name, irq.Access)
		add(prefix+irq.Name+".enable", irq.EnableAccess)
		addControl(prefix+irq.Name+".clear", irq.ClearAddr, firstAccess)
	}

	addParamsAndReturns := func(name string, params []*fn.Param, returns []*fn.Return, proc *fn.Proc) {
		for _, param := range params {
			if a := add(name+"."+param.Name, param.Access); a != nil {
				a.param = true
				a.proc = proc
			}
		}
		for _, ret := range returns {
			add(name+"."+ret.Name, ret.Access)
		}
	}

	for _, cfg := range block.Configs {
		add(cfg.Name, cfg.Access)
	}
	for _, irq := range block.Irqs {
		addIRQ("", irq)
	}
	for _, mask := range block.Masks {
		add(mask.Name, mask.Access)
	}
	for _, proc := range block.Procs {
		firstAccess := len(accesses)
		addParamsAndReturns(proc.Name, proc.Params, proc.Returns, proc)
		addControl(proc.Name+".call", proc.CallAddr, firstAccess)
		addControl(proc.Name+".exit", proc.ExitAddr, firstAccess)
	}
	for _, static := range block.Statics {
		add(static.Name, static.Access)
	}
	for _, status := range block.Statuses {
		addStatus("", status)
	}
	for _, stream := range block.Streams {
		firstAccess := len(accesses)
		addParamsAndReturns(stream.Name, stream.Params, stream.Returns, nil)
		addControl(stream.Name+".strobe", &stream.StbAddr, firstAccess)
	}
	for _, group := range block.Groups {
		firstAccess := len(accesses)
		prefix := group.Name + "."
		for _, cfg := range group.Configs {
			add(prefix+cfg.Name, cfg.Access)
		}
		for _, irq := range group.Irqs {
			addIRQ(prefix, irq)
		}
		for _, mask := range group.Masks {
			add(prefix+mask.Name, mask.Access)
		}
		for _, static := range group.Statics {
			add(prefix+static.Name, static.Access)
		}
		for _, status := range group.Statuses {
			addStatus(prefix, status)
		}
		addParamsAndReturns(group.Name, group.Params, group.Returns, nil)
		for i := firstAccess; i < len(accesses); i++ {
			accesses[i].group = group
		}
	}

	return accesses
}

func accessOverlap(a, b types.Access) (int64, types.SingleRange, bool) {
	first := max(a.StartAddr, b.StartAddr)
	last := min(a.EndAddr, b.EndAddr)

	// Between the shared address range's endpoints, each access occupies
	// the same bits in every register or starts at bit zero in every
	// register. The latter can vary for ArrayOneInNRegs, which has at
	// least one full register out of any two consecutive registers.
	for addr := first; addr <= last; {
		aBits := accessBits(a, addr)
		bBits := accessBits(b, addr)
		bits := types.SingleRange{Start: max(aBits.Start, bBits.Start), End: min(aBits.End, bBits.End)}
		if bits.Start <= bits.End {
			return addr, bits, true
		}
		if addr == last {
			break
		}
		if addr-first < 2 {
			addr++
		} else {
			addr = last
		}
	}

	return 0, types.SingleRange{}, false
}

func accessBits(access types.Access, addr int64) types.SingleRange {
	if access.Type == "ArrayOneInReg" {
		return types.SingleRange{Start: access.StartBit, End: access.EndBit}
	}

	bits := types.SingleRange{End: access.RegWidth - 1}
	if addr == access.StartAddr {
		bits.Start = access.StartBit
	}
	if addr == access.EndAddr {
		bits.End = access.EndBit
		return bits
	}

	switch access.Type {
	case "ArrayNInReg", "ArrayNInRegMInEndReg":
		bits.End = access.StartRegWidth - 1
	case "ArrayOneInNRegs":
		regsPerItem := 1 + (access.ItemWidth-1)/access.RegWidth
		if (addr-access.StartAddr)%regsPerItem == regsPerItem-1 {
			bits.End = access.EndBit
		}
	}

	return bits
}
