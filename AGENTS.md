# AGENTS.md — lite-ui

Engineering conventions, architectural guardrails, and verification rules for AI agents and contributors working on `github.com/11ximi/lite-ui`.

## 1. Repository Role & Hard Boundaries

`lite-ui` is the shared **MyGo 1.0 native UI** layer for `lite-*` desktop apps (`lite-music`, `lite-wsl`, etc.), paired with the pure-Go [`lite-kit`](https://github.com/11ximi/lite-kit) foundation.

### What belongs here
1. **Brand design system**: `tokens` (Arc Light/Dark tokens, contrast guards, neutral glass), `motion` (Arc curves/transitions), `icons` (24×24 stroke=1.45 lazy SVG registry), `components` (thin Arc styling helpers).
2. **100%-identical standalone cross-app experiences**:
   - `setupui`: unified native Windows installer & uninstaller window.
   - `startupui`: Windows autostart + silent-start (`--minimized`) instant-save settings rows.
   - `appearanceui`: accent color swatches + `#rrggbb` input instant-save picker.
   - `updateui`: software updates toggles + inline version check & download progress block.

### What must NEVER be added here
- **No pure-Go business logic**: put OS integration, registry, packaging, i18n engine, updater state machines, or atomic file I/O in `lite-kit`, not `lite-ui`.
- **No framework-duplicating wrappers**: never wrap MyGo 1.0 built-in widgets (`Tabs`, `Table`, `Select`, `Combobox`, `Dialog`, `CommandPalette`, `Toast`) just to invent a private widget hierarchy. Style official widgets through `tokens.ApplyTheme`.
- **No app-specific state containers**: every exported component/window must be configured via plain Go structs, callbacks, and `*ui.Signal` bindings — never coupled to a specific consumer app's global store.

## 2. Design & Interaction Contracts

- **Instant-save everywhere**: shared settings modules (`startupui`, `appearanceui`, `updateui`) always apply changes immediately on click/submit. On failure (e.g., Windows registry write denied), revert the UI switch back to the authoritative state and report via `OnError`.
- **MyGo 1.0 retained-mode discipline**:
  - Views run once; bind changing values with signals or getter closures instead of rebuilding whole subtrees.
  - High-frequency updates (such as installer file-copy progress in `setupui` or update download progress in `updateui`) must update fine-grained `*ui.Signal`s only and MUST NOT trigger `ui.DynamicOn` tree rebuilds.
  - Respect `c.Preferences().ReduceMotion` (via `motion.ApplyPressScale`) and `c.Vibrancy()`.
  - Keep `mygo vet .` at **0 findings** at all times.
- **Built-in bilingual i18n**: every user-facing string in `setupui`, `startupui`, `appearanceui`, and `updateui` uses `lite-kit/i18n.Catalog` (English source keys → Simplified Chinese) with matching `fmt` format verbs. Always verify rendered text contains no `%!(` format errors.
- **Accessibility**: every interactive switch/button/input/progress bar must carry a clear `.Label(...)` (and `.AccessDisabled` / `.AccessSelected` where applicable) so headless `ui.NewTester` and screen readers can target controls reliably.
- **MyGo version discipline**: keep `go.mod` on the lowest compatible MyGo 1.0 release used across `lite-*` apps unless a newer MyGo API is strictly required; avoid unstable/experimental APIs so consumers can upgrade MyGo independently.

## 3. Package Layout

```text
lite-ui/
├── tokens/        # Arc Light/Dark semantic tokens (cached canonical palettes), glass helpers, ui.Theme
├── motion/        # Easing curves, springs, enter/exit transitions, ReduceMotion press-scale
├── icons/         # Thread-safe lazy-parsed 24×24 SVG icon registry
├── components/    # Thin Arc primitives (TitleBar, WorkspaceCard, OptionCard/Row, ActionButton, ProgressBar, Notice, Badge)
├── setupui/       # Unified native installer & uninstaller window + RunWindow
├── startupui/     # Instant-save Windows autostart + silent-start settings rows
├── appearanceui/  # Instant-save accent preset swatches + #rrggbb hex picker
└── updateui/      # Instant-save software updates toggles, inline status/progress & actions
```

## 4. Mandatory Verification Before Commit / Tag

Run every check below; all must pass with zero warnings:

```sh
gofmt -w .
test -z "$(gofmt -l .)"
go vet ./...
go run github.com/egoist/mygo/cmd/mygo@v1.0.0-beta.13 vet .
CGO_ENABLED=0 go test -count=1 ./...
CGO_ENABLED=1 go test -race -count=1 ./...
```

And verify 6-platform cross-compilation (`CGO_ENABLED=0`):
```sh
for target in windows/amd64 windows/arm64 darwin/arm64 darwin/amd64 linux/amd64 linux/arm64; do
  GOOS=${target%/*} GOARCH=${target#*/} CGO_ENABLED=0 go build ./...
done
```

For visual changes to `setupui`, also export and inspect headless preview PNGs:
```sh
LITE_UI_PREVIEW_DIR=/tmp/lite-ui-previews go test -run TestExportPreviews ./setupui
```

Note in handoffs that headless `ui.NewTester` tests do not cover real Windows/macOS GPU rendering, native DWM rounded corners/Acrylic vibrancy, or OS file-picker round trips.

## 5. Release Checklist

1. Ensure all checks above pass and `README.md` matches the current exported packages.
2. Commit cleanly to `main` and push.
3. Tag a semantic version (`v0.x.y`) and push the tag (`git push origin v0.x.y`).
4. Confirm GitHub Actions CI is green on both `main` and the tag before bumping consumer repos (`lite-wsl`, `lite-music`).
5. When bumping consumer repos, update `THIRD_PARTY_NOTICES.txt` in `lite-wsl` to match `go.mod`.
