package types

import (
	"cmp"
	"fmt"
	"math"
	"slices"
	"strings"
)

// The Range interface represents range type from the FBDL specification.
//
// Check SingleRange and ArrayRange structs documentation for more details.
type Range interface {
	isRange()
	fmt.Stringer
	BitWidth() int64           // Returns bit width required to represent the range.
	Overlaps(other Range) bool // True if both ranges contain a common value.
	IsWithin(outer Range) bool // True if outer contains every value of the range.
}

// The SingleRange struct represents possible single value range.
//
// This type is also used internally to represents address space.
// It also might be useful in generators implementation to represent,
// for example, address ranges.
type SingleRange struct {
	Start int64 // Left bound
	End   int64 // Right bound
}

func (sr SingleRange) Type() string { return "single range" }

func (sr SingleRange) isRange() {}

func (sr SingleRange) String() string {
	return fmt.Sprintf("%d:%d", sr.Start, sr.End)
}

func (sr SingleRange) BitWidth() int64 {
	return int64(math.Ceil(math.Log2(float64(sr.End + 1))))
}

func (sr SingleRange) Overlaps(other Range) bool {
	switch other := other.(type) {
	case SingleRange:
		return sr.Start <= other.End && other.Start <= sr.End
	case *SingleRange:
		return other != nil && sr.Overlaps(*other)
	case ArrayRange:
		return other.Overlaps(sr)
	case *ArrayRange:
		return other != nil && other.Overlaps(sr)
	default:
		return false
	}
}

func (sr SingleRange) IsWithin(outer Range) bool {
	return ArrayRange{sr}.IsWithin(outer)
}

func (sr SingleRange) isWithinSorted(outer ArrayRange) bool {
	// next is the first value in sr that still needs coverage.
	next := sr.Start
	for _, interval := range outer {
		if interval.Start > next {
			return false
		}
		if interval.End >= sr.End {
			return true
		}
		next = max(next, interval.End+1)
	}
	return false
}

func (sr SingleRange) Shift(offset int64) SingleRange {
	sr.Start += offset
	sr.End += offset
	return sr
}

// ArrayRange represents possible multiple value ranges.
// For example, [1:3, 8:10] means that the value can equal 1, 2, 3, 8, 9 or 10.
type ArrayRange []SingleRange

func (ar ArrayRange) Type() string { return "array range" }

func (ar ArrayRange) isRange() {}

func (ar ArrayRange) String() string {
	intervals := make([]string, len(ar))
	for i, sr := range ar {
		intervals[i] = sr.String()
	}
	return "[" + strings.Join(intervals, ", ") + "]"
}

// TODO: This function can potentially be removed.
func (ar ArrayRange) IsEmpty() bool {
	return len(ar) == 0
}

func (ar ArrayRange) BitWidth() int64 {
	max := int64(0)
	for _, sr := range ar {
		if sr.BitWidth() > max {
			max = sr.BitWidth()
		}
	}
	return max
}

func (ar ArrayRange) Overlaps(other Range) bool {
	for _, sr := range ar {
		if sr.Overlaps(other) {
			return true
		}
	}
	return false
}

func (ar ArrayRange) IsWithin(outer Range) bool {
	var intervals ArrayRange
	switch outer := outer.(type) {
	case SingleRange:
		intervals = ArrayRange{outer}
	case *SingleRange:
		return outer != nil && ar.IsWithin(*outer)
	case ArrayRange:
		intervals = outer
	case *ArrayRange:
		return outer != nil && ar.IsWithin(*outer)
	default:
		return false
	}

	if len(intervals) > 1 {
		intervals = slices.Clone(intervals)
		slices.SortFunc(intervals, func(a, b SingleRange) int {
			return cmp.Compare(a.Start, b.Start)
		})
	}

	for _, sr := range ar {
		if !sr.isWithinSorted(intervals) {
			return false
		}
	}
	return true
}
