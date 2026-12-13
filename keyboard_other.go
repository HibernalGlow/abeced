//go:build !darwin

package main

import "errors"

const hasOnScreenKeyboard = false

func openOnScreenKeyboard() error {
	return errors.New("on-screen keyboard is only supported on macOS")
}
