// Package x6 overwrites a byte range of one file with the full contents of
// another, as FitGirl's x6.exe does to stitch .fgpack chunks back together.
//
// `x6.exe file1 file2 <offset>` writes file2 into file1 at offset, growing
// file1 if needed; the literal offset "len" appends. file2 is left untouched.
// Found by black-box testing the real binary.
package x6

import "fmt"

// Apply returns file1 with file2's bytes written starting at offset,
// growing the result if the write extends past file1's current length.
// Callers resolve the installer's literal "len" offset argument to
// len(file1) themselves before calling Apply.
func Apply(file1 []byte, offset int, file2 []byte) ([]byte, error) {
	if offset < 0 {
		return nil, fmt.Errorf("x6: negative offset")
	}
	end := offset + len(file2)
	var out []byte
	if end > len(file1) {
		out = make([]byte, end)
		copy(out, file1)
	} else {
		out = append([]byte(nil), file1...)
	}
	copy(out[offset:end], file2)
	return out, nil
}
