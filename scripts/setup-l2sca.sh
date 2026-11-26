#!/bin/sh
# Installs the reference tool for the L2SCA comparison into .tools/l2sca/ (git-ignored).
# Only `mise run compare:l2sca` uses these; the tool itself does not.
#
# The reference is NeoSCA 0.0.55 (PyPI package `neosca`), a fork of Xiaofei Lu's
# L2 Syntactic Complexity Analyzer (L2SCA). It is not the original Java L2SCA. NeoSCA
# runs on Java with the Stanford Parser and Stanford Tregex, the same parser and
# pattern tools L2SCA uses, so its numbers may still differ slightly from the original.
#
# Stanza is not used. The earlier plan (the original L2SCA zip plus a Stanza model
# download) is dropped. The English grammar model ships inside the Stanford Parser's
# models jar, so the comparison needs no network once this script has finished.
#
# What it does:
#   1. Creates .tools/l2sca/.venv with uv and installs neosca from scripts/l2sca-requirements.txt,
#      a hash-pinned requirements file, with --require-hashes.
#   2. Fetches the Stanford Parser 4.2.0 and Tregex 4.2.0 zips from downloads.cs.stanford.edu
#      (the URLs NeoSCA itself uses), checks each against its pinned SHA-256 and `unzip -tq`,
#      then unpacks them under .tools/l2sca/.
#   3. Finds Java: the java on PATH, or Temurin 21 installed with mise when none is on PATH.
#   4. Writes .tools/l2sca/env.sh, which sets JAVA_HOME, STANFORD_PARSER_HOME and
#      STANFORD_TREGEX_HOME for scripts/compare-l2sca.py.
#
# Idempotent: each step is skipped when its result is already in place. Non-interactive:
# nothing is prompted for. A failure stops the script with the step that failed.
# Progress notes go to stderr, so stdout stays clean for the comparison report.
#
# Environment overrides:
#   STANFORD_PARSER_URL       URL of the Stanford Parser 4.2.0 zip
#   STANFORD_PARSER_ARCHIVE   path to a Stanford Parser zip you already have (skips the download)
#   STANFORD_TREGEX_URL       URL of the Stanford Tregex 4.2.0 zip
#   STANFORD_TREGEX_ARCHIVE   path to a Stanford Tregex zip you already have (skips the download)
#   UV_PYTHON                 interpreter for the venv (default: 3.13; 3.11 and 3.12 also install)
# An archive, given by URL or by path, must match its pinned SHA-256 below.
set -eu

PYTHON_VERSION="${UV_PYTHON:-3.13}"
STANFORD_PARSER_URL="${STANFORD_PARSER_URL:-https://downloads.cs.stanford.edu/nlp/software/stanford-parser-4.2.0.zip}"
STANFORD_TREGEX_URL="${STANFORD_TREGEX_URL:-https://downloads.cs.stanford.edu/nlp/software/stanford-tregex-4.2.0.zip}"
STANFORD_PARSER_SHA256=8c2110c78f7f82b66bcf91089a18e415669eda4346bbd9a6e3bc2bde63e5fed1
STANFORD_TREGEX_SHA256=711490f3b2ae41ec9be91f3d7c9b192ad38ddda041f491505b49fc673bfc0401
NEOSCA_VERSION=0.0.55

ROOT=$(cd "$(dirname "$0")/.." && pwd)
TOOLS="$ROOT/.tools/l2sca"
VENV="$TOOLS/.venv"
DOWNLOADS="$TOOLS/downloads"
REQUIREMENTS="$ROOT/scripts/l2sca-requirements.txt"

note() { echo "setup:l2sca: $*" >&2; }
fail() { echo "setup:l2sca: error: $*" >&2; exit 1; }

# quote <value>: print the value as a single-quoted shell word, escaping any ' inside.
quote() {
	printf "'%s'" "$(printf '%s' "$1" | sed "s/'/'\\\\''/g")"
}

# check_sha <file> <sha256>: succeeds when the file's SHA-256 is the expected one.
check_sha() {
	if command -v sha256sum >/dev/null 2>&1; then
		printf '%s  %s\n' "$2" "$1" | sha256sum -c >/dev/null 2>&1
	else
		printf '%s  %s\n' "$2" "$1" | shasum -a 256 -c >/dev/null 2>&1
	fi
}

# archive <label> <override variable> <url> <local override or empty> <final zip> <sha256>
# Puts a verified archive at <final zip>. The download (or local copy) goes to <final zip>.part,
# which is checked against the pinned SHA-256 and with `unzip -tq` before it is moved into place.
archive() {
	label=$1
	var=$2
	url=$3
	override=$4
	final=$5
	sha=$6
	part="$final.part"
	if [ -f "$final" ] && check_sha "$final" "$sha" && unzip -tq "$final" >/dev/null 2>&1; then
		note "$label archive already present and verified"
		return 0
	fi
	if [ -n "$override" ]; then
		[ -f "$override" ] || fail "$var points at a file that does not exist: $override"
		note "using local $label archive $override"
		cp -f "$override" "$part"
	else
		command -v curl >/dev/null 2>&1 || fail "curl is required to download $label but is not on PATH"
		note "downloading $label from $url"
		if ! curl -fsSL --retry 2 --connect-timeout 20 -o "$part" "$url"; then
			rm -f "$part"
			fail "cannot download $label from $url (network restricted, or the URL changed). Download the zip yourself and rerun with $var=/path/to/the/zip."
		fi
	fi
	if ! check_sha "$part" "$sha"; then
		rm -f "$part"
		fail "the $label archive does not match its pinned SHA-256 ($sha). It may be a different release, or the download was damaged. Use the 4.2.0 release, or set $var to a copy of it."
	fi
	if ! unzip -tq "$part" >/dev/null 2>&1; then
		rm -f "$part"
		fail "the $label archive is not a valid zip (unzip -tq failed)."
	fi
	mv -f "$part" "$final"
}

# unpack_once <name> <zip> <jar glob> <destination dir>: unzip unless the jar is already there.
unpack_once() {
	name=$1
	zip=$2
	jar_glob=$3
	dest=$4
	if find "$dest" -name "$jar_glob" 2>/dev/null | grep -q .; then
		note "$name already unpacked in ${dest#"$ROOT"/}"
		return 0
	fi
	command -v unzip >/dev/null 2>&1 || fail "unzip is required to unpack $name but is not on PATH"
	mkdir -p "$dest"
	unzip -q -o "$zip" -d "$dest" || fail "could not unpack the $name archive $zip"
	find "$dest" -name "$jar_glob" | grep -q . ||
		fail "the $name archive contains no $jar_glob. Check that the archive is the 4.2.0 release."
}

# 1. Python environment with NeoSCA, installed from hash-pinned requirements.
command -v uv >/dev/null 2>&1 || fail "uv is required (mise installs it from mise.toml; run mise install)"
[ -f "$REQUIREMENTS" ] || fail "$REQUIREMENTS is missing"
if [ ! -x "$VENV/bin/python" ]; then
	note "creating $VENV with Python $PYTHON_VERSION"
	uv venv --quiet --python "$PYTHON_VERSION" "$VENV" ||
		fail "could not create the venv with Python $PYTHON_VERSION. Install it (uv python install $PYTHON_VERSION) or set UV_PYTHON to another 3.11-3.13 interpreter."
fi
note "installing neosca $NEOSCA_VERSION and its pinned dependencies into .tools/l2sca/.venv"
uv pip install --quiet --python "$VENV/bin/python" --require-hashes -r "$REQUIREMENTS" ||
	fail "could not install the hash-pinned requirements in scripts/l2sca-requirements.txt. A hash mismatch or an unreachable index is the usual cause."
installed=$(uv pip list --python "$VENV/bin/python" --format=freeze 2>/dev/null | sed -n 's/^neosca==//p')
[ "$installed" = "$NEOSCA_VERSION" ] || fail "expected neosca $NEOSCA_VERSION in the venv, found '${installed:-nothing}'"

# 2. Stanford Parser and Tregex (the parser's English model is inside its models jar).
mkdir -p "$DOWNLOADS"
PARSER_ZIP="$DOWNLOADS/stanford-parser-4.2.0.zip"
TREGEX_ZIP="$DOWNLOADS/stanford-tregex-4.2.0.zip"
archive "Stanford Parser" STANFORD_PARSER_ARCHIVE "$STANFORD_PARSER_URL" "${STANFORD_PARSER_ARCHIVE:-}" "$PARSER_ZIP" "$STANFORD_PARSER_SHA256"
archive "Stanford Tregex" STANFORD_TREGEX_ARCHIVE "$STANFORD_TREGEX_URL" "${STANFORD_TREGEX_ARCHIVE:-}" "$TREGEX_ZIP" "$STANFORD_TREGEX_SHA256"
unpack_once "Stanford Parser" "$PARSER_ZIP" 'stanford-parser*.jar' "$TOOLS/stanford-parser"
unpack_once "Stanford Tregex" "$TREGEX_ZIP" 'stanford-tregex.jar' "$TOOLS/stanford-tregex"
parser_jar=$(find "$TOOLS/stanford-parser" -name 'stanford-parser-*-models.jar' | head -n 1)
[ -n "$parser_jar" ] || fail "the Stanford Parser archive has no models jar (stanford-parser-*-models.jar); the English grammar is missing"
parser_home=$(dirname "$(find "$TOOLS/stanford-parser" -name 'stanford-parser*.jar' | head -n 1)")
tregex_home=$(dirname "$(find "$TOOLS/stanford-tregex" -name 'stanford-tregex.jar' | head -n 1)")

# 3. Java. NeoSCA and JPype need a JVM: use the java on PATH, otherwise install Temurin 21 with mise.
java_home=""
if command -v java >/dev/null 2>&1; then
	java_bin=$(readlink -f "$(command -v java)" 2>/dev/null || command -v java)
	java_home=$(dirname "$(dirname "$java_bin")")
	note "using java at $(command -v java)"
else
	command -v mise >/dev/null 2>&1 || fail "no java on PATH and mise is not available to install one. Install a JDK 11 or newer and rerun."
	note "no java on PATH; installing Temurin 21 with mise"
	mise install java@temurin-21 || fail "could not install Java with mise (java@temurin-21). Install a JDK 11 or newer, put it on PATH and rerun."
	java_home=$(mise where java@temurin-21) || fail "mise could not report where Java 21 was installed"
fi
find "$java_home" -name 'libjvm.*' 2>/dev/null | grep -q . ||
	fail "no JVM library (libjvm) under $java_home. JPype needs a JDK or JRE with a server VM; install a JDK 11 or newer and rerun."
java_version=$("$java_home/bin/java" -version 2>&1 | sed -n 's/.*version "\([^"]*\)".*/\1/p' | head -n 1)
note "Java $java_version at $java_home"

# 4. Environment file for the comparison script.
{
	printf '%s\n' '# Written by scripts/setup-l2sca.sh. Read by scripts/compare-l2sca.py.'
	printf 'export JAVA_HOME=%s\n' "$(quote "$java_home")"
	printf 'export STANFORD_PARSER_HOME=%s\n' "$(quote "$parser_home")"
	printf 'export STANFORD_TREGEX_HOME=%s\n' "$(quote "$tregex_home")"
} > "$TOOLS/env.sh"

note "ready: neosca $NEOSCA_VERSION in .tools/l2sca/.venv, environment in .tools/l2sca/env.sh"
