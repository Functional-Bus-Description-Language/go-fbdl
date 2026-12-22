# FBDL register maps

The `viz` package renders a registerified bus as a self-contained HTML file.
The CSS and JavaScript are embedded in the Go binary. Open the generated
file in a browser with JavaScript enabled. The viewer runs offline.

## Using fbdl

Use `-html [path]` during compilation to write an HTML map alongside the
usual JSON output. The default HTML path is `reg.html`. You can combine
`-html` with `-const` to save package constants in the same run.

```sh
fbdl -html bus.fbd > bus.json
fbdl -const const.json -html registers.html bus.fbd > bus.json
```

For a saved `.json` input, `fbdl` reads the existing register assignments
and writes HTML to stdout.

```sh
fbdl bus.json > registers.html
```

To try the [example bus](example/bus.fbd) from the repository root, run

```sh
make build
(cd pkg/fbdl/viz/example && ../../../../fbdl -html registers.html bus.fbd) > bus.json
```

## Using viz in a Go generator

Pass the JSON bytes to `viz.WriteHTML` together with an output writer.
The package uses only the Go standard library.

```go
package generator

import (
    "io"

    "github.com/Functional-Bus-Description-Language/go-fbdl/pkg/fbdl/viz"
)

func WriteRegisterMap(w io.Writer, data []byte) error {
    return viz.WriteHTML(w, data)
}
```

If your generator already has a compiled bus, use `viz.WriteHTML(w, bus.ToJSON())`.

## Reading the map

- Addresses are global **register indices** in hexadecimal. Bit zero is on
  the right. Use the block list or the address space table to navigate.
  Array indices start at zero. Each instance uses its block's aligned stride.
- Select a field or control to see its **Source JSON**. Parameters and
  returns show their own entries. Calls, exits, strobes and IRQ controls
  show the declaration that defines them. Nested objects and arrays start
  collapsed. Click a line marked `{…}` or `[…]` to expand it.
  **Clear selection** shows the current bus or block's JSON, including
  constants and omitting child functionality lists.
- Drag the top of the inspector to adjust its height or the right edge
  of the sidebar to adjust its width. On narrow screens the pane spans the
  page and its bottom edge adjusts the height. You can also focus a divider
  and use the arrow keys. Double-click a divider to reset it.
- Selecting a field highlights its visible pieces. Hover over a piece to see
  its global register address and bit range. For example,
  `samples.value[2][13:4]` is bits 13 through 4 of item 2.
- Read and write annotations show the address that triggers an operation.
  Control-only registers have no data bits. Unused bits show gaps in the
  final layout. Whether the allocator could reuse a gap depends on access
  semantics. The address space table separately lists declarations with
  no assigned register, such as group members and blackboxes.
- **Register bit utilization** is the percentage of local register bits
  occupied by fields. Control-only registers contribute to capacity but
  contain no field bits. The calculation excludes alignment padding and
  subblocks. The **Data fields** count treats an array as one declaration.
- Each page shows up to 32 local registers. Zoom to read narrow fields.
  **Export SVG** saves the entire current page at the selected zoom,
  including its legend and any content outside the scroll area.

The viewer uses JavaScript integers up to `2^53 - 1` for addresses and
field sizes. If a single register contains more than 1,024 items of one
array, their contiguous span is labeled with the item range.
