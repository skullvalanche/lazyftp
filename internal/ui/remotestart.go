package ui

import (
	"fmt"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/skullvalanche/stfu_ftp/internal/client"
)

// remoteStartDir is where the Remote panel opens: the directory the server
// puts a session in, or the root, with a note for the Log, when it cannot say.
func remoteStartDir(c client.Client) (dir, note string) {
	dir, err := c.Getwd()
	if err == nil && !strings.HasPrefix(dir, "/") {
		err = fmt.Errorf("the server sent %q", dir)
	}
	if err != nil {
		return "/", fmt.Sprintf("Could not read the server's working directory (%v); opening /", err)
	}
	return dir, ""
}

// configuredRemoteDir is the folder a connection asks for, or start when it
// asks for none or the server will not list it. Relative paths and ~ are from
// start.
func configuredRemoteDir(c client.Client, want, start string) (dir, note string) {
	if want == "" {
		return start, ""
	}
	dir = want
	if rest, ok := strings.CutPrefix(want, "~"); ok && (rest == "" || rest[0] == '/') {
		dir = path.Join(start, rest)
	} else if !strings.HasPrefix(want, "/") {
		dir = path.Join(start, want)
	}
	if _, err := c.List(dir); err != nil {
		return start, fmt.Sprintf("Could not open %s (%v); opening %s", dir, err, start)
	}
	return dir, ""
}

// configuredLocalDir resolves ~ to the home directory and a relative path
// against from.
func configuredLocalDir(want, from string) string {
	if rest, ok := strings.CutPrefix(want, "~"); ok && (rest == "" || rest[0] == '/' || rest[0] == filepath.Separator) {
		if home, err := os.UserHomeDir(); err == nil {
			return filepath.Join(home, rest)
		}
	}
	if filepath.IsAbs(want) {
		return filepath.Clean(want)
	}
	return filepath.Join(from, want)
}
