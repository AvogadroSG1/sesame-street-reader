//go:build !unix || aix || solaris

package sidecar

import "context"

const daemonSupported = false

func connectDaemon(ctx context.Context, cfg Config) (*Client, error) {
	return Start(ctx, cfg)
}
