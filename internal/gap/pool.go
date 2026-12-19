package gap

type Pool struct {
	singles []Single
	arrays  []Array
}

func (pool *Pool) Add(gap Gap) {
	switch gap := gap.(type) {
	case Single:
		for i, s := range pool.singles {
			if gap.Width() < s.Width() {
				pool.singles = append(pool.singles[:i+1], pool.singles[i:]...)
				pool.singles[i] = gap
				return
			}
		}
		pool.singles = append(pool.singles, gap)
	case Array:
		if len(pool.arrays) == 0 {
			pool.arrays = append(pool.arrays, gap)
			return
		}
		for i, a := range pool.arrays {
			if gap.Width() < a.Width() {
				pool.arrays = append(pool.arrays[:i+1], pool.arrays[i:]...)
				pool.arrays[i] = gap

				return
			}
		}
	}
}

// GetSingle removes and returns the narrowest gap that fits width bits and
// supports the required access. It returns false if no such gap exists.
func (pool *Pool) GetSingle(width int64, required Type) (Single, bool) {
	for i, s := range pool.singles {
		if s.Width() >= width && s.Type.Supports(required) {
			pool.singles = append(pool.singles[:i], pool.singles[i+1:]...)
			return s, true
		}
	}
	return Single{}, false
}
