package types

import "fmt"

// Access struct represents information required to access a given functionality.
//
// Please note that some information for a given access type is usually redundant.
// However, the redundant information is useful when writing generators, especially dynamic generators.
// The redundant information provides a common interface for different access type, even though
// the access type is a struct, not an interface.
// Having a simple struct with all fields required by different access types is the only
// way to provide a uniform access interface between different programming languages.
//
// The RegWidth is always equal to the bus width.
// However, it is kept as a field of the Access struct to ease writing dynamic generators.
// It prevents passing the bus width as generation functions argument everywhere.
type Access struct {
	Type string

	RegCount int64 // Number of occupied registers.
	RegWidth int64 // Width of bus register, equal to the bus width.

	ItemCount int64 // Number of stored items.
	ItemWidth int64 // Single item width.

	StartAddr int64 // Address of the first register
	EndAddr   int64 // Address of the last register.

	StartBit int64 // Start bit in the first register.
	EndBit   int64 // End bit in the last register.

	StartRegWidth int64 // Width occupied in the first register.
	EndRegWidth   int64 // Width occupied in the last register.
}

func (acs Access) AddrRange() SingleRange {
	return SingleRange{Start: acs.StartAddr, End: acs.EndAddr}
}

// SharesReg reports whether the accesses occupy a common register,
// even if they use disjoint bits. It is used mainly for testing.
func (acs Access) SharesReg(other Access) bool {
	return acs.RegCount > 0 && other.RegCount > 0 &&
		acs.ItemWidth > 0 && other.ItemWidth > 0 &&
		acs.AddrRange().Overlaps(other.AddrRange())
}

// Overlaps reports whether the accesses occupy a common bit in any register.
// It is used mainly for testing.
func (acs Access) Overlaps(other Access) bool {
	_, _, ok := acs.FirstOverlap(other)
	return ok
}

// FirstOverlap returns the first register and inclusive bit range occupied
// by both accesses, or ok == false if they have no bits in common.
func (acs Access) FirstOverlap(other Access) (addr int64, bits SingleRange, ok bool) {
	if !acs.SharesReg(other) {
		return 0, SingleRange{}, false
	}

	first := max(acs.StartAddr, other.StartAddr)
	last := min(acs.EndAddr, other.EndAddr)

	// Check both endpoints and at most two interior registers. Interior
	// bit ranges are constant except for ArrayOneInNRegs, which fills at
	// least one of every two consecutive registers.
	for addr = first; ; {
		a, b := acs.bitsAt(addr), other.bitsAt(addr)
		bits = SingleRange{Start: max(a.Start, b.Start), End: min(a.End, b.End)}
		if bits.Start <= bits.End {
			return addr, bits, true
		}
		if addr == last {
			return 0, SingleRange{}, false
		}
		if addr-first < 2 {
			addr++
		} else {
			addr = last
		}
	}
}

// bitsAt returns the inclusive range of bits occupied by the access in
// register addr, excluding padding. The caller must ensure that addr is
// between StartAddr and EndAddr, inclusive.
func (acs Access) bitsAt(addr int64) SingleRange {
	switch acs.Type {
	case "ArrayOneInReg", "ArrayNInReg":
		return SingleRange{Start: acs.StartBit, End: acs.EndBit}
	case "ArrayNInRegMInEndReg":
		if addr != acs.EndAddr {
			return SingleRange{End: acs.StartRegWidth - 1}
		}
	case "ArrayOneInNRegs":
		regsPerItem := acs.RegCount / acs.ItemCount
		if (addr-acs.StartAddr)%regsPerItem == regsPerItem-1 {
			return SingleRange{End: acs.EndBit}
		}
	}

	bits := SingleRange{End: acs.RegWidth - 1}
	if addr == acs.StartAddr {
		bits.Start = acs.StartBit
	}
	if addr == acs.EndAddr {
		bits.End = acs.EndBit
	}
	return bits
}

// SingleOneReg describes an access to a single functionality placed within single register.
//
//	Example:
//
//	s status; width = 23
//
//	       Reg N
//	--------------------
//	|| s | 9 bits gap ||
//	--------------------
func MakeSingleOneRegAccess(addr, startBit, width int64) Access {
	if startBit+width > busWidth {
		msg := `cannot make SingleOneReg, startBit + width > busWidth, (%d + %d > %d)`
		panic(fmt.Sprintf(msg, startBit, width, busWidth))
	}

	return Access{
		Type:          "SingleOneReg",
		RegCount:      1,
		RegWidth:      busWidth,
		ItemCount:     1,
		ItemWidth:     width,
		StartAddr:     addr,
		EndAddr:       addr,
		StartBit:      startBit,
		EndBit:        startBit + width - 1,
		StartRegWidth: width,
		EndRegWidth:   width,
	}
}

// SingleNRegs describes an access to a single functionality placed within multiple continuous registers.
//
//	Example:
//
//	c config; width = 72
//
//	  Reg N     Reg N+1           Reg N+2
//	---------- ---------- ------------------------
//	|| c(0) || || c(1) || || c(2) | 24 bits gap ||
//	---------- ---------- ------------------------
func MakeSingleNRegsAccess(addr, startBit, width int64) Access {
	if startBit < 0 || startBit >= busWidth {
		panic(fmt.Sprintf("invalid startBit %d for busWidth %d", startBit, busWidth))
	}

	firstRegWidth := busWidth - startBit
	if width <= firstRegWidth {
		panic("item fits in one register, use SingleOneReg")
	}

	// Index the last bit relative to the start of the second register.
	lastBit := width - firstRegWidth - 1
	regCount := 2 + lastBit/busWidth
	endBit := lastBit % busWidth

	return Access{
		Type:          "SingleNRegs",
		RegCount:      regCount,
		RegWidth:      busWidth,
		ItemCount:     1,
		ItemWidth:     width,
		StartAddr:     addr,
		EndAddr:       addr + regCount - 1,
		StartBit:      startBit,
		EndBit:        endBit,
		StartRegWidth: firstRegWidth,
		EndRegWidth:   endBit + 1,
	}
}

// MakeSingleAccess makes SingleOneReg or SingleNRegs access depending on the argument values.
func MakeSingleAccess(addr, startBit, width int64) Access {
	firstRegRemainder := busWidth - startBit

	if width <= firstRegRemainder {
		return MakeSingleOneRegAccess(addr, startBit, width)
	} else {
		return MakeSingleNRegsAccess(addr, startBit, width)
	}
}

// ArrayOneReg describes an access to an array of functionalities
// with all items placed in one register.
//
//	Example:
//
//	s [4]status; width = 7
//
//	                   Reg N
//	--------------------------------------------
//	|| s[0] | s[1] | s[2] | s[3] | 4 bits gap ||
//	--------------------------------------------
func MakeArrayOneRegAccess(itemCount, addr, startBit, width int64) Access {
	if startBit+(width*itemCount) > busWidth {
		panic(
			fmt.Sprintf(
				"cannot make ArrayOneReg, startBit + (width * itemCount) > busWidth, (%d + (%d * %d) > %d)",
				startBit, width, itemCount, busWidth,
			),
		)
	}

	return Access{
		Type:          "ArrayOneReg",
		RegCount:      1,
		RegWidth:      busWidth,
		ItemCount:     itemCount,
		ItemWidth:     width,
		StartAddr:     addr,
		EndAddr:       addr,
		StartBit:      startBit,
		EndBit:        startBit + itemCount*width - 1,
		StartRegWidth: itemCount * width,
		EndRegWidth:   itemCount * width,
	}
}

// ArrayOneInReg describes an access to an array of functionalities
// with single item placed within single register.
//
//	Example:
//
//	c [3]config; width = 25
//
//	         Reg N                  Reg N+1                Reg N+2
//	----------------------- ----------------------- -----------------------
//	|| c[0] | 7 bits gap || || c[1] | 7 bits gap || || c[2] | 7 bits gap ||
//	----------------------- ----------------------- -----------------------
func MakeArrayOneInRegAccess(itemCount, addr, startBit, width int64) Access {
	if startBit+width > busWidth {
		msg := `cannot make ArrayOneInReg, startBit + width > busWidth, (%d + %d > %d)`
		panic(fmt.Sprintf(msg, startBit, width, busWidth))
	}

	return Access{
		Type:          "ArrayOneInReg",
		RegCount:      itemCount,
		RegWidth:      busWidth,
		ItemCount:     itemCount,
		ItemWidth:     width,
		StartAddr:     addr,
		EndAddr:       addr + itemCount - 1,
		StartBit:      startBit,
		EndBit:        startBit + width - 1,
		StartRegWidth: width,
		EndRegWidth:   width,
	}
}

// ArrayNRegs packs array items continuously across consecutive registers.
// An item can span a register boundary. This access type is intended only
// for proc and stream parameters and returns, and for IRQ enable bits.
//
//	Example:
//
//	p [4]param; width = 14
//
//	           Reg N                        Reg N+1
//	--------------------------- ---------------------------------
//	|| p[0] | p[1] | p[2](0) || || p[2](1) | p[3] | 8 bits gap ||
//	--------------------------- ---------------------------------
func MakeArrayNRegsAccess(itemCount, startAddr, startBit, width int64) Access {
	totalWidth := itemCount * width
	firstRegWidth := busWidth - startBit

	regCount := int64(1)
	var endBit int64
	if totalWidth <= firstRegWidth {
		endBit = startBit + totalWidth - 1
	} else {
		// Count from the second register to avoid overflowing startBit + totalWidth.
		lastBit := totalWidth - firstRegWidth - 1
		regCount = 2 + lastBit/busWidth
		endBit = lastBit % busWidth
	}

	return Access{
		Type:          "ArrayNRegs",
		RegCount:      regCount,
		RegWidth:      busWidth,
		ItemCount:     itemCount,
		ItemWidth:     width,
		StartAddr:     startAddr,
		EndAddr:       startAddr + regCount - 1,
		StartBit:      startBit,
		EndBit:        endBit,
		StartRegWidth: min(totalWidth, firstRegWidth),
		EndRegWidth:   min(totalWidth, endBit+1),
	}
}

// ArrayNInReg describes an access to an array of functionalities
// with multiple functionalities placed within single register.
//
//	Example:
//
//	c [6]config; width = 15
//
//	            Reg N                         Reg N+1                        Reg N+2
//	------------------------------ ------------------------------ ------------------------------
//	|| c[0] | c[1] | 2 bits gap || || c[2] | c[3] | 2 bits gap || || c[4] | c[5] | 2 bits gap ||
//	------------------------------ ------------------------------ ------------------------------
//
// MakeArrayNInRegAccess makes ArrayNInReg starting from bit 0,
// and placing as many items within single register as possible.
func MakeArrayNInRegAccess(itemCount, startAddr, width int64) Access {
	itemsInReg := busWidth / width

	if itemCount%itemsInReg != 0 {
		panic(
			fmt.Sprintf(
				"cannot make ArrayNInReg, itemCount %% itemsInReg != 0, %d %% %d != 0",
				itemCount, itemsInReg,
			),
		)
	}

	regCount := itemCount / itemsInReg

	return Access{
		Type:          "ArrayNInReg",
		RegCount:      regCount,
		RegWidth:      busWidth,
		ItemCount:     itemCount,
		ItemWidth:     width,
		StartAddr:     startAddr,
		EndAddr:       startAddr + regCount - 1,
		StartBit:      0,
		EndBit:        itemsInReg*width - 1,
		StartRegWidth: width * itemsInReg,
		EndRegWidth:   width * itemsInReg,
	}
}

// ArrayNInRegMInEndReg describes an access to an array of functionalities
// with multiple functionalities placed within single register.
//
//	Example:
//
//	c [5]config; width = 15
//
//	            Reg N                         Reg N+1                     Reg N+2
//	------------------------------ ------------------------------ ------------------------
//	|| c[0] | c[1] | 2 bits gap || || c[2] | c[3] | 2 bits gap || || c[4] | 17 bits gap ||
//	------------------------------ ------------------------------ ------------------------
//
// MakeArrayNInRegMInEndRegAccess makes ArrayNInRegMInEndReg starting from bit 0,
// and placing as many items within single register as possible.
func MakeArrayNInRegMInEndRegAccess(itemCount, startAddr, width int64) Access {
	itemsInReg := busWidth / width
	itemsInEndReg := itemCount % itemsInReg

	if itemsInEndReg == 0 {
		panic("itemsInEndReg = 0, use ArrayNInReg")
	}

	regCount := itemCount/itemsInReg + 1

	return Access{
		Type:          "ArrayNInRegMInEndReg",
		RegCount:      regCount,
		RegWidth:      busWidth,
		ItemCount:     itemCount,
		ItemWidth:     width,
		StartAddr:     startAddr,
		EndAddr:       startAddr + regCount - 1,
		StartBit:      0,
		EndBit:        itemsInEndReg*width - 1,
		StartRegWidth: width * min(itemCount, itemsInReg),
		EndRegWidth:   width * itemsInEndReg,
	}
}

// ArrayOneInNRegs describes an access to an array of functionalities
// with one functionality placed in N registers.
// Start bit is always 0.
//
//	Example:
//
//	c [2]config; width = 33
//
//	    Reg N               Reg N+1              Reg N+2              Reg N+3
//	------------- --------------------------- ------------- ---------------------------
//	|| c[0](0) || || c[0](1) | 31 bits gap || || c[1](0) || || c[1](1) | 31 bits gap ||
//	------------- --------------------------- ------------- ---------------------------
//
// MakeArrayOneInNRegsAccess makes ArrayOneInNRegs starting from bit 0,
// and placing as many items within single register as possible.
func MakeArrayOneInNRegsAccess(itemCount, startAddr, width int64) Access {
	if width <= busWidth {
		panic(fmt.Sprintf("width <= busWidth, %d <= %d", width, busWidth))
	}

	regsPerItem := width / busWidth
	if width%busWidth != 0 {
		regsPerItem++
	}
	regCount := itemCount * regsPerItem

	endBit := width - (width/busWidth)*busWidth - 1
	if width%busWidth == 0 {
		endBit = busWidth - 1
	}

	return Access{
		Type:          "ArrayOneInNRegs",
		RegCount:      regCount,
		RegWidth:      busWidth,
		ItemCount:     itemCount,
		ItemWidth:     width,
		StartAddr:     startAddr,
		EndAddr:       startAddr + regCount - 1,
		StartBit:      0,
		EndBit:        endBit,
		StartRegWidth: busWidth,
		EndRegWidth:   endBit + 1,
	}
}
