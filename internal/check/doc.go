// Package check checks the register map produced by registerification.
// The compiler calls [Bus] after registerification and rejects the map
// if any check fails.
//
// The block address space check runs first and requires sibling blocks to
// occupy disjoint address ranges. The remaining checks run concurrently for
// each block and treat the map as read-only.
package check
