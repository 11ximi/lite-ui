# lite-ui

Shared MyGo 1.0 native UI design system and common windows for `lite-*` desktop applications (`lite-music`, `lite-wsl`, etc.).

`lite-ui` builds on top of the pure-Go foundation in [`lite-kit`](https://github.com/11ximi/lite-kit) (`theme`, `i18n`, `setup`, `platform`) and owns all shared `github.com/egoist/mygo` visual tokens, motion curves, stroke icons, reusable Arc components, and unified feature views — keeping `lite-kit` free of MyGo dependencies while guaranteeing consistent look-and-feel across every `lite-*` app.

## Packages

| Package | Purpose |
| --- | --- |
| `tokens` | Arc Light/Dark semantic design tokens derived from `lite-kit/theme`, WCAG contrast guards, neutral glass surface helpers, typography/radius/control metrics, and `ui.Theme` builder |
| `motion` | Canonical Arc easing curves, springs, reusable enter/exit transitions, and `ReduceMotion`-aware press-scale feedback |
| `icons` | Shared lazy-parsed 24×24 stroke (`1.45px`) SVG icon registry with runtime extension support |
| `components` | Reusable Arc UI primitives reconciled against MyGo 1.0 (`TitleBar`, `WorkspaceCard`, `OptionCard`, `OptionRow`, `ActionButton`, `IconButton`, `Badge`, `Notice`, `HeroHeader`, `IconBadge`, `Meter`) |
| `setupui` | Unified native Windows installer and uninstaller window powered by `lite-kit/setup`, with built-in English / Simplified Chinese translations, Arc glass framing, close guards, upgrade detection, and one-call `RunWindow` |

## Verification

```sh
CGO_ENABLED=0 go test -race -count=1 ./...
go vet ./...
```
