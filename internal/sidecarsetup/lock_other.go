//go:build !unix && !windows

package sidecarsetup

import (
	"context"
	"time"
)

// fileLock has no implementation on this platform.
type fileLock struct{}

func tryLock(string) (*fileLock, error)                                    { return nil, errNoLock }
func trySharedLock(string) (*fileLock, error)                              { return nil, errNoLock }
func (*fileLock) release() error                                           { return nil }
func lockHeld(string) (bool, error)                                        { return false, errNoLock }
func lockWithin(context.Context, string, time.Duration) (*fileLock, error) { return nil, errNoLock }
