# In a bash script, set -e is a command that enables the "exit immediately" option. When this option is set, the script will terminate immediately if any command within the script exits with a non-zero status (indicating an error).
set -e

readonly service="$1"

source "$(dirname "$0")/modules.sh"

echo "start upgrading packages in $service"

readonly module="$(module_path "$service")"
if [ -n "$module" ]; then
    cd "$module" && go get -u -t -d -v ./... && go mod tidy
fi
