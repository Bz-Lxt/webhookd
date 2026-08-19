package web

import (
	"embed"
	"io/fs"
)

//go:embed *.html
var content embed.FS

// FS returns the embedded web assets as a filesystem rooted at the
// package directory. Serving from an embed.FS means the ops page is
// baked into the binary and never depends on a runtime working
// directory or a mounted volume.
func FS() fs.FS {
	sub, err := fs.Sub(content, ".")
	if err != nil {
		// fs.Sub on an embed.FS with a valid prefix cannot fail; if it
		// ever does, fall back to the raw FS so the page still renders.
		return content
	}
	return sub
}

// Index returns the raw ops-page HTML. Callers that only need the
// landing page can skip the filesystem abstraction and serve these
// bytes directly.
func Index() ([]byte, error) {
	return content.ReadFile("index.html")
}

// AssetNames lists the embedded asset names for the ops page's asset
// manifest.
func AssetNames() ([]string, error) {
	entries, err := content.ReadDir(".")
	if err != nil {
		return nil, err
	}
	out := make([]string, 0, len(entries))
	for _, e := range entries {
		out = append(out, e.Name())
	}
	return out, nil
}
