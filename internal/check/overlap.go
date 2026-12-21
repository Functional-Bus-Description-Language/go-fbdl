package check

import (
	"cmp"
	"fmt"
	"math"
	"slices"

	"github.com/Functional-Bus-Description-Language/go-fbdl/pkg/fbdl/fn"
	"github.com/Functional-Bus-Description-Language/go-fbdl/pkg/fbdl/types"
)

// Standalone controls reserve every bit, regardless of the bus width.
const controlWidth = math.MaxInt64

type accessKind int

const (
	readOnly accessKind = iota
	writable
	standaloneConfig
	standaloneMask
)

type writeControl struct {
	name string
	addr int64
}

type namedAccess struct {
	name            string
	access          types.Access
	kind            accessKind
	writeControl    *writeControl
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
			if !left.access.SharesReg(right.access) {
				break
			}
			if left.access.Overlaps(right.access) {
				addr, bits, _ := left.access.FirstOverlap(right.access)
				location := fmt.Sprintf("register %d", addr)
				if bits.End != controlWidth-1 {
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
			if err := checkStandaloneConfigOrMask(block.Name, &left, &right); err != nil {
				return err
			}
		}
	}

	return nil
}

func blockAccesses(block *fn.Block) []namedAccess {
	var accesses []namedAccess
	add := func(name string, access types.Access, kind accessKind) *namedAccess {
		if access.RegCount <= 0 || access.ItemWidth <= 0 {
			return nil
		}
		accesses = append(accesses, namedAccess{name: name, access: access, kind: kind})
		return &accesses[len(accesses)-1]
	}

	addStatus := func(prefix string, status *fn.Status) {
		if a := add(prefix+status.Name, status.Access, readOnly); a != nil {
			a.statusReadValue = status.ReadValue != ""
		}
	}

	addControl := func(name string, addr *int64, firstAccess int, kind accessKind) {
		if addr == nil {
			return
		}

		control := types.Access{
			RegCount:  1,
			ItemWidth: controlWidth,
			StartAddr: *addr,
			EndAddr:   *addr,
			EndBit:    controlWidth - 1,
		}
		// A control can share a register with its own data or another
		// control of the same functionality.
		for i := firstAccess; i < len(accesses); i++ {
			own := &accesses[i]
			if own.access.SharesReg(control) {
				// A write can clear an IRQ or call a procedure even when
				// the data at this address is read-only.
				if kind == writable && own.kind == readOnly {
					own.writeControl = &writeControl{name: name, addr: *addr}
				}
				return
			}
		}
		add(name, control, kind)
	}

	addIRQ := func(prefix string, irq *fn.Irq) {
		firstAccess := len(accesses)
		add(prefix+irq.Name, irq.Access, readOnly)
		add(prefix+irq.Name+".enable", irq.EnableAccess, writable)
		addControl(prefix+irq.Name+".clear", irq.ClearAddr, firstAccess, writable)
	}

	addParamsAndReturns := func(name string, params []*fn.Param, returns []*fn.Return, proc *fn.Proc) {
		for _, param := range params {
			if a := add(name+"."+param.Name, param.Access, writable); a != nil {
				a.param = true
				a.proc = proc
			}
		}
		for _, ret := range returns {
			add(name+"."+ret.Name, ret.Access, readOnly)
		}
	}

	for _, cfg := range block.Configs {
		add(cfg.Name, cfg.Access, standaloneConfig)
	}
	for _, irq := range block.Irqs {
		addIRQ("", irq)
	}
	for _, mask := range block.Masks {
		add(mask.Name, mask.Access, standaloneMask)
	}
	for _, proc := range block.Procs {
		firstAccess := len(accesses)
		addParamsAndReturns(proc.Name, proc.Params, proc.Returns, proc)
		addControl(proc.Name+".call", proc.CallAddr, firstAccess, writable)
		addControl(proc.Name+".exit", proc.ExitAddr, firstAccess, readOnly)
	}
	for _, static := range block.Statics {
		add(static.Name, static.Access, readOnly)
	}
	for _, status := range block.Statuses {
		addStatus("", status)
	}
	for _, stream := range block.Streams {
		firstAccess := len(accesses)
		addParamsAndReturns(stream.Name, stream.Params, stream.Returns, nil)
		kind := readOnly
		if stream.IsDownstream() {
			kind = writable
		}
		addControl(stream.Name+".strobe", &stream.StbAddr, firstAccess, kind)
	}
	for _, group := range block.Groups {
		firstAccess := len(accesses)
		prefix := group.Name + "."
		for _, cfg := range group.Configs {
			add(prefix+cfg.Name, cfg.Access, writable)
		}
		for _, irq := range group.Irqs {
			addIRQ(prefix, irq)
		}
		for _, mask := range group.Masks {
			add(prefix+mask.Name, mask.Access, writable)
		}
		for _, static := range group.Statics {
			add(prefix+static.Name, static.Access, readOnly)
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
