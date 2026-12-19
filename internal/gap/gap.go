package gap

// Type describes the accesses that are safe for a functionality placed in a gap.
// The zero value permits no access.
type Type uint8

const (
	ReadOnly Type = 1 << iota
	WriteOnly
	ReadWrite = ReadOnly | WriteOnly
)

// Supports reports whether the gap allows all accesses required by a functionality.
func (t Type) Supports(required Type) bool {
	return required != 0 && t&required == required
}

// Gap represents unused bits in one or more occupied registers.
type Gap interface {
	isGap()
	Width() int64
}
