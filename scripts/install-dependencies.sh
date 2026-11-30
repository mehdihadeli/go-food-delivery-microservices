#!/bin/bash

# In a bash script, set -e is a command that enables the "exit immediately" option. When this option is set, the script will terminate immediately if any command within the script exits with a non-zero status (indicating an error).
set -e

readonly service="$1"

source "$(dirname "$0")/modules.sh"

# https://www.reddit.com/r/golang/comments/x722i0/go_install_vs_go_mod_tidy_vs_go_get/
readonly module="$(module_path "$service")"
if [ -n "$module" ]; then
    cd "$module" && go mod download && go mod tidy
fi



