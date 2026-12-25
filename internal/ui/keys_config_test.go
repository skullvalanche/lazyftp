package ui

import (
	"strings"
	"testing"

	"charm.land/bubbles/v2/key"
	"github.com/charmbracelet/x/ansi"
)

func TestApplyKeyOverrides_ValidOverrides(t *testing.T) {
	// Save original keys to restore later
	origQuit := keyQuit
	origUp := keyUp
	defer func() {
		// Restore original bindings to avoid polluting other tests
		keyQuit = origQuit
		keyUp = origUp
	}()

	// Override "quit" with "ctrl+q"
	overrides := map[string]string{
		"quit": "ctrl+q",
		"up":   "u",
	}

	// Apply overrides
	ApplyKeyOverrides(overrides)

	// "quit" should now have key "ctrl+q"
	if got := strings.Join(keyQuit.Keys(), ","); got != "ctrl+q" {
		t.Errorf("quit keys want ctrl+q, got %q", got)
	}

	// "up" should now have key "u"
	if got := strings.Join(keyUp.Keys(), ","); got != "u" {
		t.Errorf("up keys want u, got %q", got)
	}
}

func TestApplyKeyOverrides_UnknownNamesIgnored(t *testing.T) {
	// Save original to restore
	origQuit := keyQuit
	defer func() { keyQuit = origQuit }()

	// Try to override an unknown binding
	overrides := map[string]string{
		"unknown": "invalid",
	}

	// Apply overrides - should not affect real keys
	ApplyKeyOverrides(overrides)

	// "quit" should still have original keys
	if got := strings.Join(keyQuit.Keys(), ","); got != strings.Join(origQuit.Keys(), ",") {
		t.Errorf("quit keys changed after unknown override, want %q, got %q", strings.Join(origQuit.Keys(), ","), got)
	}
}

func TestApplyKeyOverrides_EmptyStringIgnored(t *testing.T) {
	// Save original to restore
	origQuit := keyQuit
	defer func() { keyQuit = origQuit }()

	// Try to override with empty string
	overrides := map[string]string{
		"quit": "",
	}

	ApplyKeyOverrides(overrides)

	// "quit" should not be affected
	if got := strings.Join(keyQuit.Keys(), ","); got != strings.Join(origQuit.Keys(), ",") {
		t.Errorf("quit keys changed after empty override, want %q, got %q", strings.Join(origQuit.Keys(), ","), got)
	}
}

func TestKeyOverridesShowInHelp(t *testing.T) {
	origQuit, origDelete := keyQuit, keyDelete
	defer func() {
		keyQuit, keyDelete = origQuit, origDelete
	}()
	ApplyKeyOverrides(map[string]string{"quit": "x", "delete": "ctrl+d"})

	if got := keyQuit.Help().Key; got != "x" {
		t.Errorf("help key = %q, want x", got)
	}
	if got := keyDelete.Help().Key; got != "ctrl+d" {
		t.Errorf("help key = %q, want ctrl+d", got)
	}
	_, _, lines := helpScreenLayout(120, 60)
	help := ansi.Strip(strings.Join(lines, "\n"))
	if !strings.Contains(strings.Join(strings.Fields(help), " "), "x quit") {
		t.Errorf("help screen does not list the overridden quit key:\n%s", help)
	}
	// The hint bar renders the same Help text.
	if hints := ansi.Strip(renderHints([]key.Binding{keyQuit}, 80)); !strings.Contains(hints, "x quit") {
		t.Errorf("hint bar = %q, want x quit", hints)
	}
}
