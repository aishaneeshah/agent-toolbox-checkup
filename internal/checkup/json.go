package checkup

import (
	"encoding/json"
	"io"
)

// WriteJSON writes r to w as indented JSON.
func WriteJSON(w io.Writer, r Report) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(r)
}
