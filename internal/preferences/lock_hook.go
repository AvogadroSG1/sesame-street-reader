package preferences

// onLockBusy is a test-only seam invoked when acquireOSLock observes
// errLockBusy. It is nil in shipped builds.
var onLockBusy func(lockPath string)
