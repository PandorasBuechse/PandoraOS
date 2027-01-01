// Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
// GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).

package main

import "sync/atomic"

// Who switched AutoPlay off last: only that one switches it on again (1.12.2-t8). The watch of
// a card just done ends 10 s later, and by then the next card may be under way.
type holds struct{ n atomic.Int64 }

func (h *holds) take() int64       { return h.n.Add(1) }
func (h *holds) last(n int64) bool { return h.n.Load() == n }

var autoplayHolds holds
