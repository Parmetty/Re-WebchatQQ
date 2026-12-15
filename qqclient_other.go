//go:build !windows

package main

func queryProcessPath(pid int) string { return "" }

func pickExeFile() (string, error) { return "", nil }
