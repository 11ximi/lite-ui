# lite-ui

Shared **MyGo 1.0** native UI design system and cross-app standalone UI modules for `lite-*` desktop applications (`lite-music`, `lite-wsl`, etc.).

`lite-ui` sits directly above the pure-Go, zero-MyGo foundation in [`lite-kit`](https://github.com/11ximi/lite-kit) (`theme`, `i18n`, `setup`, `platform`, `updater`) so that:
- `lite-kit` stays pure Go (`CGO_ENABLED=0`) and completely insulated from UI framework upgrades.
- `lite-ui` owns the **Lite brand visual language** and **100%-identical standalone cross-app features** (native installer/uninstaller, startup/silent-start rows, accent color picker, software updates panel) so every `lite-*` app looks and behaves like part of the same family.

## Scope & Boundary Rules

To avoid duplicating MyGo 1.0's own widget library or becoming a maintenance bottleneck as MyGo evolves:

- **Belongs in `lite-ui`**:
  - Brand design language (`tokens`, `motion`, `icons`) and thin Arc styling primitives (`components`).
  - Independent, 100%-identical cross-app feature blocks with instant-save semantics (`setupui`, `startupui`, `appearanceui`, `updateui`).
- **Does NOT belong in `lite-ui`**:
  - Generic wrapper widgets duplicating MyGo 1.0 built-ins (`Tabs`, `Table`, `Select`, `Combobox`, `DialogFramework`, etc.) — style official widgets via `tokens.ApplyTheme` instead.
  - App-specific business pages (music player, lyrics, WSL distro management, `.wslconfig` editor) or global app state management.

## Packages

| Package | Purpose | Key Exports |
| --- | --- | --- |
| `tokens` | Arc Light/Dark semantic tokens derived from `lite-kit/theme` (with O(1) cached canonical palettes), WCAG ≥4.5:1 contrast helpers, neutral glass surfaces, typography/radius/control metrics, and `ui.Theme` sync | `Tokens`, `For`, `ForMode`, `BuildUITheme`, `ApplyTheme`, `Contrast`, `ShellChrome`, `WorkspacePaneBg`, `SettingsGlassBg`, `ModalGlassBg` |
| `motion` | Canonical Arc easing curves, springs, reusable enter/exit transitions, and `ReduceMotion`-aware press-scale feedback | `EaseStandard`, `EaseOut`, `SpringSmooth`, `ApplyPressScale`, `ModalTransition`, `BackdropTransition`, `ErrorBannerTransition` |
| `icons` | Shared lazy-parsed 24×24 stroke (`1.45px`) SVG icon registry with thread-safe runtime extension | `Get`, `Has`, `Register`, `Parse` |
| `components` | Thin Arc styling helpers built on MyGo 1.0 primitives | `TitleBar`, `TitleBarLayout`, `WorkspaceCard`, `Card`, `OptionCard`, `OptionRow`, `InsetDivider`, `ActionButton`, `IconButton`, `DangerIconButton`, `Badge`, `IconBadge`, `HeroHeader`, `Notice`, `ProgressBar` |
| `setupui` | Unified single-surface native Windows installer & uninstaller window powered by `lite-kit/setup` (content-fitted sizing, built-in EN/ZH i18n, upgrade detection, drive-root resolution, autostart + silent-start toggles, fine-grained progress updates, close guard, `HandOffUninstall`, one-call `RunWindow`) | `Config`, `UI`, `New`, `Engine`, `NewKitEngine`, `RunWindow`, `BrandBitmapIcon`, `LocalizedText` |
| `startupui` | Unified instant-save Windows startup + silent-start (`--minimized`) settings rows with automatic disable coupling and write-failure rollback | `Config`, `Rows`, `RegistryReader`, `RegistryApplier` |
| `appearanceui` | Unified instant-save Accent Color picker (8 `lite-kit/theme.AccentPresets` swatches, `#rrggbb` monospace input, live validation, Apply/Reset) | `AccentConfig`, `AccentPicker` |
| `updateui` | Unified instant-save Software Updates settings rows (Automatic checks, Automatic install, inline Version checks with spinner / fine-grained `ProgressBar` / ready / waiting / rollback states, contextual actions, inline error notice) | `State`, `Kind`, `Config`, `Section` |

## Quick Usage

### 1. Native Installer / Uninstaller (`setupui`)

```go
err := setupui.RunWindow(setupui.Config{
    AppName:             "Lite Music",
    AppExeName:          "LiteMusic.exe",
    InstallDirName:      "LiteMusic",
    Version:             version,
    FallbackIcon:        "music",
    BrandIcon:           setupui.BrandBitmapIcon(iconPNG, "music"),
    Lang:                lang,
    Options:             opts,
    Engine:              setupui.NewKitEngine(kitEngine),
    ShowRemoveData:      true,
    SupportsSilentStart: true,
    UseHandOffUninstall: true,
})
```

### 2. Instant-Save Settings Blocks (`startupui`, `appearanceui`, `updateui`)

All three modules follow the same **instant-save (click-to-apply)** contract and accept `tokens.Tokens` + `Lang` (`"en"` / `"zh-CN"`):

- `startupui.Rows(startupui.Config{Tokens: d, Lang: lang, Enabled: ..., Silent: ..., OnChange: ..., OnError: ...})`
- `appearanceui.AccentPicker(appearanceui.AccentConfig{Tokens: d, Lang: lang, Current: ..., OnApply: ..., OnInvalid: ...})`
- `updateui.Section(updateui.Config{Tokens: d, Lang: lang, State: ..., ProgressSig: ..., StageSig: ..., OnAutoCheck: ..., OnAutoInstall: ..., OnCheck: ..., OnDownload: ..., OnInstall: ..., OnOpenPage: ...})`

## MyGo Compatibility

`lite-ui/go.mod` intentionally pins the lowest compatible MyGo 1.0 beta (`v1.0.0-beta.13`) and relies only on core stable retained-mode APIs (`Row`, `Column`, `Box`, `Text`, `TextInputBase`, `Switch`, `ButtonBase`, `ProgressBar`, `Spinner`, `Icon`, `Image`, `Signal`, `Watch`, `DynamicOn`). Under Go MVS, consumer apps on newer MyGo versions (e.g. `beta.14`) upgrade independently without being blocked by `lite-ui`.

## Verification

```sh
test -z "$(gofmt -l .)"
go vet ./...
go run github.com/egoist/mygo/cmd/mygo@v1.0.0-beta.13 vet .
CGO_ENABLED=0 go test -count=1 ./...
CGO_ENABLED=1 go test -race -count=1 ./...
```
