// Package reg assigns register addresses and bit ranges to FBDL functionalities.
//
// # Registerification order
//
// [Registerify] processes each block in a fixed order. The order determines
// which functionalities get first choice of space. A later functionality
// can still occupy a lower address by using a gap in an earlier register.
// The allocator uses one gap pool per block and never retries a block in
// another order to reduce its size.
//
// The registerification algorithm applies the following functionality order:
//
//  1. Procedures
//  2. Streams
//  3. Multi-register array groups
//  4. Single-register array groups
//  5. Mixed groups of arrays and singles
//  6. Static arrays
//  7. Config arrays
//  8. Mask arrays
//  9. Status arrays
//  10. Multi-register groups of singles
//  11. Single-register groups of singles
//  12. Static singles
//  13. Config singles
//  14. Mask singles
//  15. Status singles
//  16. IRQ groups
//  17. IRQ arrays
//  18. IRQ singles
//
// Group and mask array registerification are not yet implemented. IRQ
// arrays currently support only edge-triggered outputs, which may have
// enable bits. The order reserves positions for the unsupported cases.
//
// # Placement priorities
//
// Procedures and streams go first. Their control signals depend on accesses
// to specific registers, so unrelated fields cannot reuse those registers.
// Parameter and return groups belong within their procedure or stream.
//
// Data arrays precede singles because arrays may need consecutive registers
// with the same bits free in each. Singles can use the gaps left by arrays.
// Within each of these two passes, statics come first because they can leave
// gaps safe for both reads and writes. Configs and masks need writable space.
// Statuses come last because they can also use read-only gaps.
//
// Within each data category, atomic functionalities precede non-atomic ones
// where applicable. Wider items come first within each priority because
// fewer gaps can accommodate them. Ties retain declaration order.
//
// IRQs come last so that a single explicitly cleared IRQ without an enable
// register can use a remaining read-write bit. Procedures, streams and IRQs
// retain declaration order within each category.
//
// # Group placement
//
// The planned order places groups before individual functionalities of
// the same shape. Multi-register groups go first to give them room for
// larger layouts. A member that fits in one register must stay intact.
// A single-register group keeps all its members in one register. For array
// groups, members at the same index occupy one register or a consecutive
// run of registers. Consecutive indices follow each other in memory.
//
// Subgroups are placed before their parent. A mixed group places its arrays
// first, then fits its singles into the group's own gaps before allocating
// more registers. Only gaps safe for unrelated accesses can enter the block
// pool. Virtual groups follow the same placement rules.
//
// Within each data group category, read-only groups precede groups with
// both read-only and writable members, followed by wholly writable groups.
// This lets later groups use gaps created by read-only groups. Wider groups
// come first within each priority, with declaration order breaking ties.
// IRQ groups have their own position because their flags share a consumer.
package reg
