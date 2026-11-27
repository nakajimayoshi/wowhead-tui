#!/bin/sh
set -eu

REPO="__REPO__"
BIN="wowhead-tui"

say() {
	printf '%s\n' "$*"
}

fail() {
	printf 'error: %s\n' "$*" >&2
	exit 1
}

need() {
	command -v "$1" >/dev/null 2>&1 || fail "$1 is required but was not found"
}

sha256() {
	if command -v sha256sum >/dev/null 2>&1; then
		sha256sum "$1" | cut -d ' ' -f 1
	elif command -v shasum >/dev/null 2>&1; then
		shasum -a 256 "$1" | cut -d ' ' -f 1
	else
		fail "sha256sum or shasum is required to verify the download"
	fi
}

main() {
	need curl
	need tar
	need uname

	os=$(uname -s | tr '[:upper:]' '[:lower:]')
	case "$os" in
	darwin | linux) ;;
	*) fail "unsupported OS '$os'. On Windows, run: irm https://__SITE__install.ps1 | iex" ;;
	esac

	arch=$(uname -m)
	case "$arch" in
	x86_64 | amd64) arch=amd64 ;;
	arm64 | aarch64) arch=arm64 ;;
	*) fail "unsupported CPU architecture '$arch'" ;;
	esac
	if [ "$os" = darwin ] && [ "$arch" = amd64 ] && [ "$(sysctl -n sysctl.proc_translated 2>/dev/null || echo 0)" = 1 ]; then
		arch=arm64
	fi

	asset="${BIN}_${os}_${arch}.tar.gz"
	base="https://github.com/${REPO}/releases/latest/download"
	dir="${WOWHEAD_TUI_INSTALL_DIR:-$HOME/.local/bin}"

	tmp=$(mktemp -d)
	trap 'rm -rf "$tmp"' EXIT INT TERM

	say "Downloading ${asset}..."
	curl --proto '=https' --tlsv1.2 -fsSL "${base}/${asset}" -o "${tmp}/${asset}" || fail "download failed: ${base}/${asset}"
	curl --proto '=https' --tlsv1.2 -fsSL "${base}/checksums.txt" -o "${tmp}/checksums.txt" || fail "could not download checksums.txt"

	expected=$(awk -v f="$asset" '$2 == f { print $1 }' "${tmp}/checksums.txt")
	[ -n "$expected" ] || fail "no checksum listed for ${asset}"
	actual=$(sha256 "${tmp}/${asset}")
	[ "$expected" = "$actual" ] || fail "checksum mismatch for ${asset}"

	tar -xzf "${tmp}/${asset}" -C "$tmp" "$BIN"
	mkdir -p "$dir"
	mv -f "${tmp}/${BIN}" "${dir}/${BIN}"
	chmod 755 "${dir}/${BIN}"

	say "Installed ${BIN} to ${dir}/${BIN}"
	case ":${PATH}:" in
	*":${dir}:"*) say "Run it with: ${BIN}" ;;
	*)
		say ""
		say "${dir} is not on your PATH. Add this line to your shell profile (~/.zshrc or ~/.bashrc):"
		say "  export PATH=\"${dir}:\$PATH\""
		say "Or run it directly: ${dir}/${BIN}"
		;;
	esac
}

main "$@"
