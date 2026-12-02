#!/bin/bash

# Single source of truth for the module list and for the directory of each
# module.
#
#   ./scripts/modules.sh            every module, shared packages first
#   ./scripts/modules.sh services   the microservices only
#   ./scripts/modules.sh shared     the shared modules only
#   ./scripts/modules.sh pkg        the shared module only
#
# It can also be sourced, which is how the other scripts resolve a module name
# to its directory instead of repeating the `pkg` vs `internal/services` branch:
#
#   source "$(dirname "$0")/modules.sh"
#   module=$(module_path orderservice)
#
# Order matters for `mise run build`: every service module replaces
# .../internal/platform and .../internal/contracts with the local directory, so the
# shared modules are built first.
#
# Adding a microservice means adding one word here and one matrix entry in
# .github/workflows/ci.yml. Nothing else in the repository lists the modules.

# module_path maps a module name to its directory. Anything that is not one of
# the shared modules is a service directory; callers check that it exists so an
# unknown name produces their own usage error.
module_path() {
    case "${1:-}" in
    pkg) printf '%s\n' "./internal/platform" ;;
    testkit) printf '%s\n' "./internal/platform/testkit" ;;
    contracts) printf '%s\n' "./internal/contracts" ;;
    "") ;;
    *) printf '%s\n' "./internal/services/$1" ;;
    esac
}

# Only dispatch when executed, so sourcing the file does not consume the
# caller's own arguments.
if [ "${BASH_SOURCE[0]}" = "$0" ]; then
    set -e

    readonly selection="${1:-all}"

    case "$selection" in
    all) printf '%s\n' pkg testkit contracts catalogwriteservice catalogreadservice orderservice ;;
    services) printf '%s\n' catalogwriteservice catalogreadservice orderservice ;;
    shared) printf '%s\n' pkg testkit contracts ;;
    pkg) printf '%s\n' pkg ;;
    *)
        echo "unknown selection: $selection (expected all, services, shared or pkg)" >&2
        exit 1
        ;;
    esac
fi
