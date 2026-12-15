//go:build !windows

package main

func shouldRunGUI() bool { return false }

func interactive() bool { return ownConsole() }

func startGUI(consoleURL string) {}
