package textutil

// Chunk splits body into length-size pieces, copying each so callers can
// hand out slices without aliasing the original buffer. A non-positive
// size defaults to a 4 KiB page.
func Chunk(body []byte, size int) [][]byte {
	if size <= 0 {
		size = 4096
	}
	if len(body) == 0 {
		return nil
	}
	out := make([][]byte, 0, (len(body)+size-1)/size)
	for i := 0; i < len(body); i += size {
		j := i + size
		if j > len(body) {
			j = len(body)
		}
		part := make([]byte, j-i)
		copy(part, body[i:j])
		out = append(out, part)
	}
	return out
}

// Concat joins byte slices into a single buffer. It is the inverse of
// Chunk and allocates exactly once.
func Concat(parts [][]byte) []byte {
	n := 0
	for _, p := range parts {
		n += len(p)
	}
	out := make([]byte, 0, n)
	for _, p := range parts {
		out = append(out, p...)
	}
	return out
}

// Lines splits body on newlines, dropping a trailing empty line so a
// file ending in '\n' yields the expected count.
func Lines(body []byte) []string {
	if len(body) == 0 {
		return nil
	}
	var out []string
	start := 0
	for i := 0; i < len(body); i++ {
		if body[i] == '\n' {
			out = append(out, string(body[start:i]))
			start = i + 1
		}
	}
	if start < len(body) {
		out = append(out, string(body[start:]))
	}
	return out
}
