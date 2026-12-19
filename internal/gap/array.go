package gap

type Array struct {
	StartAddr int64
	EndAddr   int64
	StartBit  int64
	EndBit    int64
	Type      Type
}

func (array Array) isGap()       {}
func (array Array) Width() int64 { return array.EndBit - array.StartBit + 1 }

// single returns the gap at addr with the array's bit range and access type.
// The caller must ensure that StartAddr <= addr <= EndAddr.
func (array Array) single(addr int64) Single {
	return Single{
		Addr:     addr,
		StartBit: array.StartBit,
		EndBit:   array.EndBit,
		Type:     array.Type,
	}
}
