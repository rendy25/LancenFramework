//go:build windows

package main

import (
	"os"
	"os/exec"
	"strconv"
	"syscall"
)

func configureProcess(c *exec.Cmd) {}
func terminationSignal() os.Signal { return syscall.SIGTERM }
func killProcessTree(c *exec.Cmd) {
	if c.Process == nil {
		return
	}
	_ = exec.Command("taskkill", "/PID", strconv.Itoa(c.Process.Pid), "/T", "/F").Run()
	_ = c.Process.Kill()
}
