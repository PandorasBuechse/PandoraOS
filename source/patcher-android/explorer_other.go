// Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
// GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).

//go:build !windows

package main

type explorerWatch struct{}

func explorerWatchStart() *explorerWatch                    { return nil }
func (w *explorerWatch) closeNew(letters []string) []string { return nil }
func autoplayNotify()                                       {}
func (w *explorerWatch) open() int                          { return 0 }
