#!/usr/bin/env bash
set -euo pipefail

if [[ $# != 1 || ! $1 =~ ^v[0-9]+\.[0-9]+\.[0-9]+$ ]]; then
  echo "Usage: bash scripts/package-release.sh v1.2.3" >&2
  exit 1
fi

tag=$1
version=${tag#v}
repo="https://github.com/${GITHUB_REPOSITORY:-tsugumi-sys/ekaki}"
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
cp LICENSE NOTICE "$work/"

cat > "$work/ekaki.rb" <<EOF
class Ekaki < Formula
  desc "Render pixel art from JSON in the terminal or as a GIF"
  homepage "$repo"
  version "$version"
  license "MIT"
EOF

for os in darwin linux; do
  platform=linux
  if [[ $os == darwin ]]; then platform=macos; fi
  printf '\n  on_%s do\n' "$platform" >> "$work/ekaki.rb"

  for arch in arm64 amd64; do
    archive="ekaki_${version}_${os}_${arch}.tar.gz"
    CGO_ENABLED=0 GOOS=$os GOARCH=$arch go build -trimpath -ldflags="-s -w -X main.version=$tag" -o "$work/ekaki" ./cmd/ekaki
    COPYFILE_DISABLE=1 tar -czf "$work/$archive" -C "$work" ekaki LICENSE NOTICE
    hash=$(shasum -a 256 "$work/$archive")
    hash=${hash%% *}
    printf '%s  %s\n' "$hash" "$archive" >> "$work/checksums.txt"

    cpu=arm
    if [[ $arch == amd64 ]]; then cpu=intel; fi
    cat >> "$work/ekaki.rb" <<EOF
    on_$cpu do
      url "$repo/releases/download/$tag/$archive"
      sha256 "$hash"
    end
EOF
  done
  echo '  end' >> "$work/ekaki.rb"
done

cat >> "$work/ekaki.rb" <<'EOF'

  def install
    bin.install "ekaki"
    prefix.install "LICENSE", "NOTICE"
  end

  test do
    assert_equal "ekaki v#{version}", shell_output("#{bin}/ekaki --version").strip
    assert_match "ekaki play", shell_output("#{bin}/ekaki --help")
  end
end
EOF

out="dist/$tag"
mkdir -p "$out"
cp "$work"/*.tar.gz "$work/checksums.txt" "$work/ekaki.rb" "$out/"
