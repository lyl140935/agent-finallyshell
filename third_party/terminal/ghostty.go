package terminal

import upstream "github.com/egoist/mygo/plugins/terminal"

// GhosttyTheme loads a theme from MyGo's built-in catalog or a user file.
func GhosttyTheme(name string) (*Theme, error) {
	theme, err := upstream.GhosttyTheme(name)
	return (*Theme)(theme), err
}

// GhosttyThemes lists the themes GhosttyTheme accepts.
func GhosttyThemes() []string { return upstream.GhosttyThemes() }

// ParseGhosttyTheme reads Ghostty's color configuration.
func ParseGhosttyTheme(data []byte) (*Theme, error) {
	theme, err := upstream.ParseGhosttyTheme(data)
	return (*Theme)(theme), err
}
