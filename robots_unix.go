//go:build unix

package zas

import "syscall"

// A FIFO substituted before the open must not block before f.Stat.
const robotsReadFlags = syscall.O_NONBLOCK
