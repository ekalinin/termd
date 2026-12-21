package render

import (
	"bytes"

	"github.com/ekalinin/termd/internal/text"
)

// cleanSource returns a copy of a document in which control characters
// cannot reach the terminal. It runs before anything is parsed or measured.
// CRLF and a lone CR are line endings, as in CommonMark, and become LF.
func cleanSource(src []byte) []byte {
	src = bytes.ReplaceAll(src, []byte("\r\n"), []byte("\n"))
	src = bytes.ReplaceAll(src, []byte("\r"), []byte("\n"))
	return bytes.Map(text.ControlPicture, src)
}
