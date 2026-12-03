//go:build !windows

package main

// The floating desktop widget is Windows-only; these are the no-op stand-ins
// so the rest of the app builds everywhere.

func startWidget(*App) error { return nil }

func stopWidget() {}

func widgetSetState(bool, string, bool) {}

func (a *App) startWidget() {}
