// Package check checks the register map produced by registerification.
// The compiler calls [Bus] after registerification and rejects the map
// if any check fails.
//
// Checks run concurrently and treat the map as read-only. The block address
// space check requires sibling blocks to occupy disjoint address ranges.
package check
