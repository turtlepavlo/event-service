set -euo pipefail

TOKEN="${GH_PAT:-${GITHUB_TOKEN:-}}"
echo "token_len=${#TOKEN}"

if [ -z "$TOKEN" ]; then
  echo "ERROR: GH_PAT/GITHUB_TOKEN is empty" >&2
  exit 1
fi

git config --global url."https://x-access-token:${TOKEN}@github.com/".insteadOf "https://github.com/"

GIT_TERMINAL_PROMPT=0 git ls-remote https://github.com/turtlepavlo/sso HEAD
