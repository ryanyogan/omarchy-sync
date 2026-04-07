#!/bin/bash
# omarchy-sync post-update hook
# Called by Omarchy after system update to signal the sync daemon
# to re-apply synced configs (omarchy-update may have reset them to defaults)

SIGNAL_FILE="${XDG_DATA_HOME:-$HOME/.local/share}/omarchy-sync/update-signal"
mkdir -p "$(dirname "$SIGNAL_FILE")"
touch "$SIGNAL_FILE"

# Also notify-send so user knows the daemon will re-apply
command -v notify-send >/dev/null && \
    notify-send "Omarchy Sync" "Omarchy updated. Re-applying your synced configs..." --icon=system-software-update 2>/dev/null || true
