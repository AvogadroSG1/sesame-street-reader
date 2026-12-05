#!/bin/sh
# Fail when the compiler fuses a multiply-add in the metric packages.
#
# Fused multiply-add rounds once instead of twice, so metric floats would
# differ between arm64 (and amd64 GOAMD64=v3) and default amd64 builds.
# Wrapping each product in an explicit float64(...) prevents fusion.
set -eu

packages="./internal/cogload ./internal/textstat"
pattern='FMADDD|FMSUBD|FNMADDD|FNMSUBD|VFMADD|VFMSUB|VFNMADD|VFNMSUB'
status=0

check() {
	label=$1
	shift
	out=$(env "$@" go build -gcflags=-S $packages 2>&1) || {
		printf '%s\n' "$out" >&2
		echo "fma-guard: build failed for $label" >&2
		exit 1
	}
	hits=$(printf '%s\n' "$out" | grep -E "\\b($pattern)" || true)
	if [ -n "$hits" ]; then
		echo "fma-guard: fused multiply-add found for $label:" >&2
		printf '%s\n' "$hits" | grep -oE '\([^)]*\.go:[0-9]+\)' | sort -u >&2
		status=1
	fi
}

check "GOARCH=arm64" GOOS=linux GOARCH=arm64
check "GOARCH=amd64 GOAMD64=v3" GOOS=linux GOARCH=amd64 GOAMD64=v3

if [ "$status" -eq 0 ]; then
	echo "fma-guard: no fused multiply-add in $packages"
fi
exit "$status"
