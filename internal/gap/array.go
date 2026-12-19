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
