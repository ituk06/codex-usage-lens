package main

import (
	"os/exec"
	"sort"
	"strings"
	"syscall"
	"unsafe"
)

// Let Windows supply interactive console handles instead of a GUI parent's NUL streams.
func newConsole(c *exec.Cmd) error {
	exe, err := syscall.UTF16PtrFromString(c.Path)
	if err != nil {
		return err
	}
	dir, err := syscall.UTF16PtrFromString(c.Dir)
	if err != nil {
		return err
	}
	args := make([]string, len(c.Args))
	for i, a := range c.Args {
		args[i] = syscall.EscapeArg(a)
	}
	line, err := syscall.UTF16PtrFromString(strings.Join(args, " "))
	if err != nil {
		return err
	}
	sort.Slice(c.Env, func(i, j int) bool { return strings.ToUpper(c.Env[i]) < strings.ToUpper(c.Env[j]) })
	var env []uint16
	for _, v := range c.Env {
		value, e := syscall.UTF16FromString(v)
		if e != nil {
			return e
		}
		env = append(env, value...)
	}
	env = append(env, 0)
	var si syscall.StartupInfo
	si.Cb = uint32(unsafe.Sizeof(si))
	var pi syscall.ProcessInformation
	const createNewConsole = 0x10
	if err = syscall.CreateProcess(exe, line, nil, nil, false, createNewConsole|syscall.CREATE_UNICODE_ENVIRONMENT, &env[0], dir, &si, &pi); err != nil {
		return err
	}
	syscall.CloseHandle(pi.Thread)
	syscall.CloseHandle(pi.Process)
	return nil
}
func hideConsole(c *exec.Cmd) { c.SysProcAttr = &syscall.SysProcAttr{HideWindow: true} }
