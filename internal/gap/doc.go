// Package gap implements types for handling gaps created in register during registerification process.
//
// Gap is a free space in a register that already contains some functionality.
// Gaps are implemented to minimize the size of required address space to registerify functionalities.
//
// The following text describes what type of gaps can be created during functionality registerification.
// Moreover, it describes what type of gaps can be used during functionality registerification.
// The text is organized by functionality and access types.
//
// # Config
//
// A config is readable and writable, so it can use only a ReadWrite gap.
// Both operations must be safe for the other functionalities in the
// register. For example, reading a config must not acknowledge a procedure
// return, and writing it must not trigger a procedure call.
//
// If read-value is unset, unused bits in a register occupied by a config
// form a ReadOnly gap. This also applies when the config uses only part
// of a ReadWrite gap. For example, a 20-bit config in a 32-bit register leaves
// 12 bits for a status. Placing a second independent config there would require
// a read-modify-write operation to preserve one config when writing the other.
// Configs may share a register only if they belong to the same group.
// Setting atomic to false does not remove that requirement.
//
// If read-value is set, the first read returns the stored config value.
// Subsequent reads return read-value. Reading the register leaves the
// stored config value unchanged. A config with read-value set may share
// a register with another functionality only if both belong to the same
// group.
//
// Reading another field in the same register could consume the config's
// first read. An independent write could overwrite the config. The allocator
// must therefore keep any unused bits out of the block's gap pool.
//
// The following rules apply when read-value is unset. An exact fit leaves
// no gap.
//
//   - SingleOneReg can use a [Single] wide enough for the config. Any
//     unused high bits form a Single.
//   - SingleNRegs can start in a Single at the high end of the last
//     allocated register if doing so does not increase the number of
//     registers the config spans. Unused high bits in the final register
//     form a Single.
//   - ArrayOneReg can use a Single wide enough for all items together.
//     Any unused high bits form a Single.
//   - ArrayOneInReg can use an [Array] with room for one item per register.
//     Unused bits above the items form a ReadOnly Array. Registers outside
//     the config retain the original gap width and type.
//   - ArrayNInReg packs whole items from bit zero of each new register.
//     Any unused high bits form an Array.
//   - ArrayNInRegMInEndReg leaves a wider Single in the final register.
//     Any unused high bits in the preceding registers form an Array, or
//     a Single if there is only one preceding register.
//   - ArrayOneInNRegs starts each item in a new register. Unused high bits
//     in the last register of each item form separate Singles.
//
// # Mask
//
// Masks follow the same gap rules as configs for every single and array
// access type. The requester can update individual mask bits, but a write
// still affects the whole register. An independent writable field must
// therefore occupy a different register, even when atomic is false.
//
// With read-value unset, a mask can use a ReadWrite gap. Any unused bits
// in the registers it occupies form ReadOnly gaps. For example, a 12-bit
// mask can share a 32-bit register with a 16-bit static, leaving four bits
// for a status. Registers outside the mask retain their original gaps.
//
// With read-value set, reading another field could consume the mask's
// first read. The mask can neither use nor create gaps in the block's
// pool. Only members of the same group may share its registers.
//
// # Status
//
// A status is read-only. It can use a ReadOnly or ReadWrite gap, but never a
// WriteOnly gap. Reading the register must be safe for all its occupants.
// For example, a status read must not acknowledge a procedure or stream return.
//
// For a status with no read side effects, unused bits in a new register
// form a ReadWrite gap. If the status uses part of an existing gap, the
// remainder should retain the original gap type. For example, a ReadOnly
// gap next to a config stays ReadOnly because writing the register would
// also affect the config.
//
// If the read-value property is set, only the first read returns the actual
// status value. Subsequent reads return the configured read-value. Reading
// another functionality in the same register would count as that first
// read, so the status can leave only a WriteOnly gap.
//
// The access type determines the shape of the gap. A [Single] covers bits
// in one register. An [Array] covers the same bits in consecutive registers.
// If no Single fits, the allocator can take one register from an Array.
// An exact fit leaves no gap.
//
// Status arrays never use ArrayNRegs. That access type is intended only
// for proc and stream parameters and returns, and for IRQ enable bits.
//
//   - SingleOneReg can use a Single wide enough for the status. Any unused
//     bits above the status form a Single.
//   - SingleNRegs needs consecutive registers. It can start in a Single at
//     the end of the last allocated register and continue in new registers.
//     Using the gap shall not increase the number of registers the status
//     spans compared with starting at bit zero of a new register.
//     Unused bits in the final register form a Single.
//   - ArrayOneReg can use a Single wide enough for all items together.
//     Any unused bits above the array form a Single.
//   - ArrayOneInReg can use an Array with room for one item per register.
//     This also applies when several items would fit in a new register.
//     Unused bits above each item form an Array. Any remaining registers
//     retain the full width of the original gap.
//   - ArrayNInReg packs as many whole items as possible into each register,
//     starting at bit zero in new registers. Any unused high bits form
//     an Array.
//   - ArrayNInRegMInEndReg packs fewer items into the last register.
//     Unused high bits in the preceding registers form an Array, or a
//     Single if there is only one preceding register. The last register
//     leaves a separate, wider Single. For example, five 15-bit items
//     in 32-bit registers leave two bits in each of the first two
//     registers and 17 bits in the third.
//   - ArrayOneInNRegs starts each item at bit zero of a new register.
//     Unused bits in the last register of each item form separate Singles
//     because those registers are not consecutive.
package gap
