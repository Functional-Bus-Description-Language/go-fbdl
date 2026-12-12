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

// GetSingle returns Single gap from the Pool if gap with desired parameters is found in the pool.
// In such a case second return is true, otherwise second return is false.
//
// writeSafe parameter indicates whether gap has to be write safe.
// If writeSafe = true, then gap must be write safe.
// if writeSafe = false, then gap can be write safe, but does not have to.
func (pool *Pool) GetSingle(width int64, writeSafe bool) (Single, bool) {
	for i, s := range pool.singles {
		if (s.Width() >= width) && (!writeSafe || (writeSafe && s.WriteSafe)) {
			pool.singles = append(pool.singles[:i], pool.singles[i+1:]...)
			return s, true
		}
	}
	return Single{}, false
}
