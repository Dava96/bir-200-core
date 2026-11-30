//go:build !roundtrip_hardware || !windows || !cgo

package main

import "fmt"

func capture(string) error     { return hardwareUnavailable() }
func verifyPedal(string) error { return hardwareUnavailable() }

func hardwareUnavailable() error {
	return fmt.Errorf("hardware mode requires Windows, CGO, and -tags roundtrip_hardware")
}
