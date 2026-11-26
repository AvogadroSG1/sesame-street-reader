#!/bin/sh
# Installs what the L2SCA comparison needs into .tools/l2sca/ (git-ignored):
# a Java runtime, Xiaofei Lu's L2 Syntactic Complexity Analyzer (L2SCA) and the
# Stanford parser that L2SCA requires. Only the comparison uses these; the tool
# itself does not.
#
# Idempotent: a finished install is recognised by a marker file and left alone.
# Non-interactive: nothing is prompted for. A download that cannot be reached
# stops the script with a message that says how to supply the archive by hand.
#
# Environment overrides:
#   L2SCA_URL                 URL of the L2SCA zip
#   L2SCA_ARCHIVE             path to an L2SCA zip you already have (skips the download)
#   STANFORD_PARSER_URL       URL of the Stanford parser zip
#   STANFORD_PARSER_ARCHIVE   path to a Stanford parser zip you already have (skips the download)
#
# The default URLs were not verified when this script was written. If one is
# unreachable, download the archive yourself and set the matching *_ARCHIVE variable.
set -eu

ROOT=$(cd "$(dirname "$0")/.." && pwd)
TOOLS="$ROOT/.tools/l2sca"
MARKER="$TOOLS/.installed"
DOWNLOADS="$TOOLS/downloads"
L2SCA_URL="${L2SCA_URL:-https://personal.psu.edu/xxl13/downloads/L2SCA.zip}"
STANFORD_PARSER_URL="${STANFORD_PARSER_URL:-https://nlp.stanford.edu/software/stanford-parser-full-2020-11-17.zip}"

note() { echo "setup:l2sca: $*"; }
fail() { echo "setup:l2sca: error: $*" >&2; exit 1; }

# quote <value>: print the value as a single-quoted shell word, escaping any ' inside.
quote() {
	printf "'%s'" "$(printf '%s' "$1" | sed "s/'/'\\\\''/g")"
}

if [ -f "$MARKER" ]; then
	note "already installed in .tools/l2sca (delete that directory to reinstall)"
	exit 0
fi

command -v unzip >/dev/null 2>&1 || fail "unzip is required but not on PATH"
if [ -z "${L2SCA_ARCHIVE:-}" ] || [ -z "${STANFORD_PARSER_ARCHIVE:-}" ]; then
	command -v curl >/dev/null 2>&1 || fail "curl is required to download the archives but is not on PATH. Install curl, or set L2SCA_ARCHIVE and STANFORD_PARSER_ARCHIVE to local zips."
fi

# Java: use the one on PATH, otherwise install Temurin 21 through mise.
java_home=""
if command -v java >/dev/null 2>&1; then
	note "using java at $(command -v java)"
else
	command -v mise >/dev/null 2>&1 || fail "no java on PATH and mise is not available to install one. Install a JDK 11 or newer and rerun."
	note "no java on PATH; installing Temurin 21 with mise"
	mise install java@temurin-21 || fail "could not install Java with mise (java@temurin-21). Install a JDK 11 or newer, put it on PATH and rerun."
	java_home=$(mise where java@temurin-21) || fail "mise could not report where Java 21 was installed"
	PATH="$java_home/bin:$PATH"
	export PATH
	command -v java >/dev/null 2>&1 || fail "mise installed Java but java is still not on PATH"
fi

# fetch <url> <local archive override or empty> <destination file>
fetch() {
	url=$1
	override=$2
	out=$3
	if [ -n "$override" ]; then
		[ -f "$override" ] || fail "archive not found: $override"
		note "using local archive $override"
		cp -f "$override" "$out"
		return 0
	fi
	note "downloading $url"
	if ! curl -fsSL --retry 2 --connect-timeout 20 -o "$out.part" "$url"; then
		rm -f "$out.part"
		fail "cannot download $url (network restricted or URL changed). Download the zip yourself and rerun with its path in the matching *_ARCHIVE variable."
	fi
	mv -f "$out.part" "$out"
}

mkdir -p "$DOWNLOADS"
fetch "$L2SCA_URL" "${L2SCA_ARCHIVE:-}" "$DOWNLOADS/L2SCA.zip"
fetch "$STANFORD_PARSER_URL" "${STANFORD_PARSER_ARCHIVE:-}" "$DOWNLOADS/stanford-parser.zip"

unzip -l "$DOWNLOADS/stanford-parser.zip" | grep -q 'stanford-parser[^/]*\.jar' ||
	fail "the Stanford parser archive contains no stanford-parser*.jar"

mkdir -p "$TOOLS/l2sca" "$TOOLS/stanford-parser"
unzip -q -o "$DOWNLOADS/L2SCA.zip" -d "$TOOLS/l2sca" || fail "could not unpack the L2SCA archive"
unzip -q -o "$DOWNLOADS/stanford-parser.zip" -d "$TOOLS/stanford-parser" || fail "could not unpack the Stanford parser archive"

l2sca_code=$(find "$TOOLS/l2sca" \( -name '*.jar' -o -name '*.class' -o -name '*.java' \) | head -n 1)
[ -n "$l2sca_code" ] || fail "the L2SCA archive contains no Java code (.jar, .class or .java)"
parser_jar=$(find "$TOOLS/stanford-parser" -name 'stanford-parser*.jar' | head -n 1)

{
	printf '%s\n' '# Written by scripts/setup-l2sca.sh. Source it before running the comparison.'
	printf 'export L2SCA_DIR=%s\n' "$(quote "$TOOLS/l2sca")"
	printf 'export STANFORD_PARSER_JAR=%s\n' "$(quote "$parser_jar")"
	if [ -n "$java_home" ]; then
		printf 'export JAVA_HOME=%s\n' "$(quote "$java_home")"
		printf 'export PATH=%s:"$PATH"\n' "$(quote "$java_home/bin")"
	fi
} > "$TOOLS/env.sh"

printf 'installed %s\n' "$(date -u +%Y-%m-%dT%H:%M:%SZ)" > "$MARKER"
note "installed into .tools/l2sca (env in .tools/l2sca/env.sh)"
