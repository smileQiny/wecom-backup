#!/usr/bin/env bash
set -euo pipefail

ROOT="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")/.." && pwd)"

print_install_hint() {
  local os arch
  os="$(uname -s)"
  arch="$(uname -m)"

  echo "fnpack is not installed or not in PATH."
  echo "Install hint (official binary URL):"

  if [[ "$os" == "Darwin" && "$arch" == "arm64" ]]; then
    cat <<'EOF'
curl -L "https://download.hostlink.com.hk/fnosdev/fnpack/fnpack-v1.0.7-darwin-arm64" -o ~/.local/bin/fnpack
chmod +x ~/.local/bin/fnpack
EOF
  elif [[ "$os" == "Darwin" && "$arch" == "x86_64" ]]; then
    cat <<'EOF'
curl -L "https://download.hostlink.com.hk/fnosdev/fnpack/fnpack-v1.0.7-darwin-amd64" -o ~/.local/bin/fnpack
chmod +x ~/.local/bin/fnpack
EOF
  elif [[ "$os" == "Linux" && "$arch" == "x86_64" ]]; then
    cat <<'EOF'
curl -L "https://download.hostlink.com.hk/fnosdev/fnpack/fnpack-v1.0.7-linux-amd64" -o ~/.local/bin/fnpack
chmod +x ~/.local/bin/fnpack
EOF
  elif [[ "$os" == "Linux" && "$arch" == "aarch64" ]]; then
    cat <<'EOF'
curl -L "https://download.hostlink.com.hk/fnosdev/fnpack/fnpack-v1.0.7-linux-arm64" -o ~/.local/bin/fnpack
chmod +x ~/.local/bin/fnpack
EOF
  else
    echo "Unsupported platform: $os $arch"
    echo "Open docs: https://developer.fnnas.com/docs/dev/cli-tool/"
  fi
}

if ! command -v fnpack >/dev/null 2>&1; then
  print_install_hint
  exit 127
fi

if [[ $# -eq 0 ]]; then
  set -- build
fi

cd "$ROOT"
fnpack "$@"
