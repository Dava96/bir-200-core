//go:build !windows || !amd64 || !cgo || !ir200bench

package main

import (
	"context"
	"errors"
)

func measureHardware(context.Context, string) error {
	return errors.New("the response bench requires Windows x64, CGO_ENABLED=1, a C++ compiler, and -tags ir200bench")
}
