package gap

import (
	"slices"
	"sort"
)

// A run stores the separate gaps at the ends of wide array items without
// allocating one pool entry per item. Single is the first remaining gap.
type singleRun struct {
	Single
	lastAddr int64
	stride   int64
}

type Pool struct {
	singles []singleRun
	arrays  []Array
}

// Keep equally wide gaps in insertion order.
func insertByWidth[T Gap](gaps []T, g T) []T {
	i := sort.Search(len(gaps), func(i int) bool { return gaps[i].Width() > g.Width() })
	return slices.Insert(gaps, i, g)
}

func (pool *Pool) Add(gap Gap) {
	switch gap := gap.(type) {
	case Single:
		pool.AddSingles(gap, 1, 1)
	case Array:
		if gap.StartAddr == gap.EndAddr {
			pool.Add(gap.single(gap.StartAddr))
			return
		}
		pool.arrays = insertByWidth(pool.arrays, gap)
	}
}

// AddSingles adds count identical Single gaps spaced stride registers apart.
func (pool *Pool) AddSingles(first Single, count, stride int64) {
	if count < 1 {
		return
	}
	run := singleRun{Single: first, lastAddr: first.Addr + (count-1)*stride, stride: stride}
	pool.singles = insertByWidth(pool.singles, run)
}

// GetSingle takes the narrowest suitable Single. If none fits, it takes
// one register from a suitable Array.
func (pool *Pool) GetSingle(width int64, required Type) (Single, bool) {
	for i, s := range pool.singles {
		if s.Width() >= width && s.Type.Supports(required) {
			if s.Addr == s.lastAddr {
				pool.singles = slices.Delete(pool.singles, i, i+1)
			} else {
				pool.singles[i].Addr += s.stride
			}
			return s.Single, true
		}
	}
	a, ok := pool.GetArray(1, width, required)
	if !ok {
		return Single{}, false
	}
	return a.single(a.StartAddr), true
}

// GetTrailingSingle takes a gap at the high end of the last allocated
// register so that an access can continue into new registers.
func (pool *Pool) GetTrailingSingle(addr, bit, width int64, required Type) (Single, bool) {
	for i, s := range pool.singles {
		if s.lastAddr == addr && s.EndBit == bit && s.Width() >= width && s.Type.Supports(required) {
			if s.Addr == s.lastAddr {
				pool.singles = slices.Delete(pool.singles, i, i+1)
			} else {
				pool.singles[i].lastAddr -= s.stride
			}
			s.Addr = addr
			return s.Single, true
		}
	}
	for i, a := range pool.arrays {
		if a.EndAddr == addr && a.EndBit == bit && a.Width() >= width && a.Type.Supports(required) {
			pool.arrays = slices.Delete(pool.arrays, i, i+1)
			last := a.single(addr)
			a.EndAddr--
			pool.Add(a)
			return last, true
		}
	}
	return Single{}, false
}

// GetArray takes count consecutive registers from the narrowest suitable
// Array. It returns their full gap width and keeps any unused registers.
func (pool *Pool) GetArray(count, width int64, required Type) (Array, bool) {
	if count < 1 {
		return Array{}, false
	}
	for i, a := range pool.arrays {
		if a.EndAddr-a.StartAddr+1 < count || a.Width() < width || !a.Type.Supports(required) {
			continue
		}
		pool.arrays = slices.Delete(pool.arrays, i, i+1)
		if a.EndAddr-a.StartAddr+1 > count {
			rest := a
			rest.StartAddr += count
			pool.Add(rest)
			a.EndAddr = rest.StartAddr - 1
		}
		return a, true
	}
	return Array{}, false
}
