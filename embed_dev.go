//go:build !embed

package main

import "io/fs"

// webFS returns nil in dev mode; the Vue dev server handles static files.
func webFS() fs.FS { return nil }
