//go:build !windows

package main

import "os/exec"

func newConsole(c *exec.Cmd) error { return c.Start() }
func hideConsole(c *exec.Cmd)      {}
