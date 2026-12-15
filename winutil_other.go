//go:build !windows

package main

func messageBox(title, text string, flags uint32) {}

func ownConsole() bool { return false }

func openBrowser(url string) {}
