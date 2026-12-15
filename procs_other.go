//go:build !windows

package main

import "os/exec"

func hideCmd(c *exec.Cmd) *exec.Cmd { return c }

func caInstalledOS(tp string) bool { return false }
