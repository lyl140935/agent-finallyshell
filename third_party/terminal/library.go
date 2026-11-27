package terminal

import upstream "github.com/egoist/mygo/plugins/terminal"

// Load loads the upstream plugin's libghostty-vt. Both packages use the same
// internal/vt bindings. The upstream dependency also exposes its native
// manifest to mygo build and mygo dev.
func Load() error { return upstream.Load() }

// LibraryPath resolves the upstream plugin's pinned native library.
func LibraryPath() (string, error) { return upstream.LibraryPath() }
