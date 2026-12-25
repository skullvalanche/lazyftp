package ui

import (
	"strings"

	"charm.land/bubbles/v2/key"
)

// keyBindingMap maps user-facing binding names (as they appear in the
// [keys] table of the TOML config) to the corresponding key.Binding
// variables declared in internal/ui/keys.go. The map values are pointers
// so that ApplyKeyOverrides can mutate the original bindings.
var keyBindingMap = map[string]*key.Binding{
	"quit":               &keyQuit,
	"menu":               &keyMenu,
	"help":               &keyHelp,
	"connect":            &keyConnect,
	"disconnect":         &keyDisconnect,
	"switch":             &keySwitch,
	"switch_zone":        &keySwitchZone,
	"upload":             &keyUpload,
	"download":           &keyDownload,
	"cancel_transfers":   &keyCancelTransfers,
	"open":               &keyOpen,
	"up":                 &keyUp,
	"mark":               &keyMark,
	"transfer":           &keyTransfer,
	"refresh":            &keyRefresh,
	"sort_next":          &keySortNext,
	"sort_flip":          &keySortFlip,
	"jump":               &keyJump,
	"toggle_hidden":      &keyToggleHidden,
	"mkdir":              &keyMkdir,
	"rename":             &keyRename,
	"delete":             &keyDelete,
	"chmod":              &keyChmod,
	"jump_go":            &keyJumpGo,
	"jump_cancel":        &keyJumpCancel,
	"mkdir_confirm":      &keyMkdirConfirm,
	"mkdir_cancel":       &keyMkdirCancel,
	"rename_confirm":     &keyRenameConfirm,
	"rename_cancel":      &keyRenameCancel,
	"chmod_confirm":      &keyChmodConfirm,
	"chmod_cancel":       &keyChmodCancel,
	"delete_confirm":     &keyDeleteConfirm,
	"delete_cancel":      &keyDeleteCancel,
	"next_field":         &keyNextField,
	"prev_field":         &keyPrevField,
	"protocol_prev":      &keyProtocolPrev,
	"protocol_next":      &keyProtocolNext,
	"protocol":           &keyProtocol,
	"submit":             &keySubmit,
	"favorites":          &keyFavorites,
	"history":            &keyHistory,
	"save_favorite":      &keySaveFavorite,
	"cancel_connecting":  &keyCancelConnecting,
	"cancel_connection":  &keyCancelConnection,
	"cancel_help":        &keyCancelHelp,
	"cancel_file_info":   &keyCancelFileInfo,
	"cancel_pick":        &keyCancelPick,
	"cancel_confirm":     &keyCancelConfirm,
	"cancel_close":       &keyCancelClose,
	"quit_confirm":       &keyQuitConfirm,
	"quit_stay":          &keyQuitStay,
	"pending_requeue":    &keyPendingRequeue,
	"pending_discard":    &keyPendingDiscard,
	"pending_later":      &keyPendingLater,
	"quit_now":           &keyQuitNow,
	"conflict_overwrite": &keyConflictOverwrite,
	"conflict_skip":      &keyConflictSkip,
	"conflict_rename":    &keyConflictRename,
	"conflict_per_file":  &keyConflictPerFile,
	"conflict_all":       &keyConflictAll,
	"conflict_rest":      &keyConflictRest,
	"conflict_esc_skip":  &keyConflictEscSkip,
	"conflict_abandon":   &keyConflictAbandon,
	"host_key_trust":     &keyHostKeyTrust,
	"host_key_reject":    &keyHostKeyReject,
	// Connection‑dialog list / save / replace modes
	"list_move":    &keyListMove,
	"list_fill":    &keyListFill,
	"list_change":  &keyListChange,
	"list_remove":  &keyListRemove,
	"save_confirm": &keySaveConfirm,
	"save_pass":    &keySavePass,
	"replace_ok":   &keyReplaceOK,
	"back":         &keyBack,
	// Global escape used in several places
	"esc": &keyEsc,
}

// ApplyKeyOverrides overrides the keys of the bindings named in overrides.
// The map keys are the user-facing binding names above; values are
// space-separated key sequences, e.g. "ctrl+c" or "q Q". Unknown names are ignored.
func ApplyKeyOverrides(overrides map[string]string) {
	for name, keys := range overrides {
		fields := strings.Fields(keys)
		if b, ok := keyBindingMap[name]; ok && len(fields) > 0 {
			b.SetKeys(fields...)
			// The help screen and the hint bar show Help().Key, which SetKeys
			// leaves at the default: point it at the override too.
			b.SetHelp(strings.Join(fields, "/"), b.Help().Desc)
		}
	}
}
