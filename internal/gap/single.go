package gap

type Single struct {
	Addr      int64
	StartBit  int64
	EndBit    int64
	WriteSafe bool
}

func (single Single) isGap()       {}
func (single Single) Width() int64 { return single.EndBit - single.StartBit + 1 }
