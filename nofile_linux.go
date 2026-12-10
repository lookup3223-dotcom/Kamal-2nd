//go:build linux

package main

import (
	"log"
	"syscall"
)

// raiseNofileLimit bumps the open-file-descriptor limit to its hard cap.
// Called once at startup so the server can handle thousands of concurrent
// TLS connections without hitting "too many open files".
func raiseNofileLimit() {
	var rLimit syscall.Rlimit
	if err := syscall.Getrlimit(syscall.RLIMIT_NOFILE, &rLimit); err != nil {
		log.Printf("[warn] getrlimit: %v", err)
		return
	}
	if rLimit.Cur < rLimit.Max {
		rLimit.Cur = rLimit.Max
		if err := syscall.Setrlimit(syscall.RLIMIT_NOFILE, &rLimit); err != nil {
			log.Printf("[warn] setrlimit: %v", err)
			return
		}
	}
	log.Printf("[api] nofile limit raised to %d", rLimit.Cur)
}
