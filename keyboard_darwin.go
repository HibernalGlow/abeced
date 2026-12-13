//go:build darwin

package main

import (
	"errors"
	"os/exec"
)

const hasOnScreenKeyboard = true

// openOnScreenKeyboard opens macOS's built-in on-screen keyboard
// (Accessibility Keyboard / Keyboard Viewer).
func openOnScreenKeyboard() error {
	// Modern macOS (Catalina+) uses AssistiveControl.app for both the
	// Accessibility Keyboard and Keyboard Viewer; older versions used
	// KeyboardViewer.app. Fall back to the Accessibility Keyboard settings
	// pane if direct launch is unavailable.
	attempts := [][]string{
		{"-a", "/System/Library/Input Methods/AssistiveControl.app"},
		{"-b", "com.apple.inputmethod.AssistiveControl"},
		{"-b", "com.apple.AssistiveControl"},
		{"-a", "/System/Library/Input Methods/KeyboardViewer.app"},
		{"-b", "com.apple.inputmethod.KeyboardViewer"},
		{"x-apple.systempreferences:com.apple.preference.universalaccess?Keyboard"},
	}
	var errs []error
	for _, args := range attempts {
		if err := exec.Command("open", args...).Run(); err == nil {
			return nil
		} else {
			errs = append(errs, err)
		}
	}
	return errors.Join(errs...)
}
