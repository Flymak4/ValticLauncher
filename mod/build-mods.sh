#!/usr/bin/env bash
# Builds the Valtic menu mod for each loader and copies the jars where the launcher embeds them.
set -u
cd "$(dirname "$0")"
OUT=../internal/core/modjars
mkdir -p "$OUT" common/src/main/resources/assets/valtic_menu/font
curl -fsSL -o common/src/main/resources/assets/valtic_menu/font/inter.ttf \
  "https://github.com/google/fonts/raw/main/ofl/inter/Inter%5Bopsz%2Cwght%5D.ttf" || echo "font download failed"
for L in fabric neoforge; do
  echo "::group::$L"
  if (cd "$L" && gradle build --no-daemon --stacktrace); then
    J=$(ls "$L"/build/libs/*.jar | grep -v -- '-sources' | head -n1)
    cp "$J" "$OUT/valtic-menu-$L-1.21.1.jar" && echo "built $J"
  else
    echo "::warning::$L menu mod failed to build"
  fi
  echo "::endgroup::"
done
ls -la "$OUT"
