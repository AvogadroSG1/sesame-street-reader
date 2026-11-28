//go:build !unix || aix || solaris

package features

func isolateBDDDaemon() (func(), error) { return func() {}, nil }
