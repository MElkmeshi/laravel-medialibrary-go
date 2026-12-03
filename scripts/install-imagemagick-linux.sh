#!/usr/bin/env bash
# From spatie/image-go v0.1.0, using its verified portable ImageMagick build.
set -euo pipefail

version=7.1.2-36
archive="ImageMagick-${version}-portable-Q16-HDRI-linux-x64.tar.xz"
directory="${RUNNER_TEMP:?}/imagemagick"
mkdir -p "$directory"
curl -fL --retry 2 "https://github.com/ImageMagick/ImageMagick/releases/download/${version}/${archive}" -o "$directory/$archive"
echo "72c8dd0268f824f621e1628737b79d8e80bc63a5d46a69950dabb13c5de80c91  $directory/$archive" | sha256sum --check
tar -xJf "$directory/$archive" -C "$directory" --strip-components=1
"$directory/bin/magick" -version
echo "$directory/bin" >> "${GITHUB_PATH:?}"
