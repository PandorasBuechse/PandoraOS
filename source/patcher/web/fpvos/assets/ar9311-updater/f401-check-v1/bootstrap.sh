#!/bin/sh
# Check only. Sourced by stock's consumed one-shot web: clean hook. No firmware writes anywhere in here.
[ "${flagfile:-}" = /factory/sirius-clean-system-flag ] && [ ! -e "$flagfile" ] || exit 1
chmod 700 /usrdata/fpvos-update
export FPVOS_BOOTSTRAP_HOOK=stock-clean
exec /usrdata/fpvos-update bootstrap
