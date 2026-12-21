#!/bin/bash
# Generate a stable macOS appcast locally. Publish after uploading the matching DMG.
set -euo pipefail
cd "$(dirname "$0")/.."
version=${1:?pass a stable version}
[[ "$version" =~ ^[0-9]+\.[0-9]+\.[0-9]+$ ]] || exit 2
bin=${SPARKLE_BIN:?set SPARKLE_BIN to the Sparkle bin directory}
account=ituk06.codex-usage-lens
test "$("$bin/generate_keys" --account "$account" -p)" = "$(cat scripts/sparkle-public-key.txt)"
dmg=Codex-Usage-Lens-macOS-universal.dmg
file=".build/lens/$dmg"
sig=$("$bin/sign_update" --account "$account" -p "$file")
"$bin/sign_update" --account "$account" --verify "$file" "$sig"
dir=docs/updates/macos
mkdir -p "$dir"
tmp=$(mktemp "$dir/appcast.XXXXXX")
trap 'rm -f "$tmp"' EXIT
cat > "$tmp" <<XML
<?xml version="1.0" encoding="utf-8"?>
<rss version="2.0" xmlns:sparkle="http://www.andymatuschak.org/xml-namespaces/sparkle">
<channel>
<title>Codex Usage Lens</title>
<link>https://ituk06.github.io/codex-usage-lens/</link>
<item>
<title>Codex Usage Lens $version</title>
<pubDate>$(LC_ALL=C date -u '+%a, %d %b %Y %T +0000')</pubDate>
<sparkle:version>$version</sparkle:version>
<sparkle:shortVersionString>$version</sparkle:shortVersionString>
<sparkle:minimumSystemVersion>14.0</sparkle:minimumSystemVersion>
<link>https://github.com/ituk06/codex-usage-lens/releases/tag/v$version</link>
<enclosure url="https://github.com/ituk06/codex-usage-lens/releases/download/v$version/$dmg" sparkle:edSignature="$sig" length="$(stat -f %z "$file")" type="application/octet-stream"/>
</item>
</channel>
</rss>
XML
xmllint --noout "$tmp"
chmod 644 "$tmp"
mv "$tmp" "$dir/appcast.xml"
