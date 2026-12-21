//go:build !windows

package main

type explorerWatch struct{}

func explorerWatchStart() *explorerWatch                    { return nil }
func (w *explorerWatch) closeNew(letters []string) []string { return nil }
func autoplayNotify()                                       {}
