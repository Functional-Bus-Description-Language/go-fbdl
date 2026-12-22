// Package viz renders interactive register maps from FBDL compiler JSON.
package viz

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"io"
	"strings"
)

//go:embed viewer.html
var page string

//go:embed viewer.css
var style string

//go:embed viewer.js
var script string

// WriteHTML writes a self-contained HTML register map to w. The input is
// the JSON for a registerified bus, as emitted by fbdl. The viewer reads
// the layout and preserves the source entries for inspection.
func WriteHTML(w io.Writer, data []byte) error {
	var view block
	if err := view.prepare(data); err != nil {
		return fmt.Errorf("viz: %w", err)
	}

	// Marshal escapes HTML metacharacters, including any </script> in docs.
	model, err := json.Marshal(view)
	if err != nil {
		return err
	}
	render := strings.NewReplacer("/* STYLE */", style, "/* SCRIPT */", script, "/* BUS */", string(model))
	_, err = render.WriteString(w, page)
	return err
}
