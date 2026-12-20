//go:build !unix && !windows

package sidecarsetup

import (
	"context"
	"errors"
	"time"
)

// fileLock has no implementation on this platform.
type fileLock struct{}

var errNoLock = errors.New("install locking is not supported on this platform")

func tryLock(string) (*fileLock, error)                                    { return nil, errNoLock }
func (*fileLock) release() error                                           { return nil }
func lockHeld(string) (bool, error)                                        { return false, errNoLock }
func lockWithin(context.Context, string, time.Duration) (*fileLock, error) { return nil, errNoLock }
