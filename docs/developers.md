# Releasing ekaki

## Preview a release

Run these commands from the repository root. The script builds the CLI for macOS and Linux on arm64 and amd64. It writes four archives, SHA-256 checksums and a Homebrew formula to `dist/v0.0.0/`. The preview stays local.

```sh
bash scripts/package-release.sh v0.0.0
(cd dist/v0.0.0 && shasum -a 256 -c checksums.txt && ruby -c ekaki.rb)
```

A local build reports `ekaki dev` when you run `ekaki --version`. The packaging script embeds the tag, so the preview reports `ekaki v0.0.0`.

## Configure the tap

For automatic updates, set the Actions secret `HOMEBREW_TAP_TOKEN` in `tsugumi-sys/ekaki`. Use a fine-grained token with **Contents** read and write access limited to [tsugumi-sys/homebrew-tap](https://github.com/tsugumi-sys/homebrew-tap).

## Publish

Once [Go CI](../.github/workflows/go.yml) passes on `main`, publish a stable GitHub release with a new `vMAJOR.MINOR.PATCH` tag. This example publishes v0.1.0 from the ekaki checkout.

```sh
gh release create v0.1.0 --target main --generate-notes
```

The [release workflow](../.github/workflows/release.yml) runs CI on the tagged commit, verifies the packages and uploads the archives, `checksums.txt` and `ekaki.rb` to the release. Drafts, pre-releases and tag pushes alone skip packaging.

With the secret configured, the workflow updates `Formula/ekaki.rb` on the tap's `main` branch if the formula is missing or the release is newer.

Without the secret, download `ekaki.rb` from the release and commit it to the tap at `Formula/ekaki.rb`. Use the published formula so its checksums match the downloads.

After the tap update, check the installation.

```sh
brew install tsugumi-sys/tap/ekaki
brew test tsugumi-sys/tap/ekaki
ekaki --version
```
