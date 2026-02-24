# Neon

A dark theme for [Obsidian](https://obsidian.md).

## Installation

### Manual

1. Clone this repo into your vault's `.obsidian/themes/` directory:
   ```
   git clone https://github.com/haleyrc/obsidian-neon.git Neon
   ```
2. Open Obsidian Settings > Appearance
3. Select **Neon** from the theme dropdown
4. Set the base color scheme to **Dark**

## Releasing New Versions

1. Update the version in `VERSION`
2. Run `go run scripts/bump-version.go` to sync `manifest.json` and `versions.json`
3. Commit and push
4. Tag the commit (e.g. `git tag 1.0.1`) and push the tag
5. The GitHub Actions workflow will create a release with the required assets
