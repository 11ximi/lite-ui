# lite-ui

面向 `lite-*` 桌面应用家族（`lite-music`、`lite-wsl` 等）的 **MyGo 1.0 原生 UI 设计体系与跨应用共享功能模块**。

`lite-ui` 构建在纯 Go、零 MyGo 依赖的底层基础库 [`lite-kit`](https://github.com/11ximi/lite-kit)（`theme`、`i18n`、`setup`、`platform`、`updater`）之上，目的是：
- 让 `lite-kit` 始终保持纯 Go（`CGO_ENABLED=0`），完全不受 UI 框架升级影响；
- 让 `lite-ui` 承载 **Lite 家族统一的品牌视觉语言**、**跨应用 100% 相同的独立功能模块**（安装/卸载程序、开机自启与静默启动、外观/材质、语言、软件更新面板）以及 **薄 MyGo 运行时桥接层**（`appkit`），确保不同应用拥有一致外观并消除重复宿主胶水。

完整的三层项目定性与新功能归属判定标准见 [ARCHITECTURE.md](ARCHITECTURE.md)。

## 定位与边界原则

为了避免重蹈「重复造 MyGo 官方轮子」的覆辙，让仓库长期可控、不被框架升级淘汰，`lite-ui` 严格遵守以下边界：

- **应该放进 `lite-ui` 的内容**：
  - Lite 家族品牌视觉规范：`tokens`（色彩/玻璃/字号/圆角）、`motion`（动效曲线与过渡）、`icons`（统一线宽图标集），以及极薄的 Arc 样式辅助原语（`components`）。
  - 跨应用 100% 相同的独立功能块，且统一采用**即时生效（点击即保存）**交互模型：`setupui`、`startupui`、`appearanceui`、`updateui`。
- **不放进 `lite-ui` 的内容**：
  - 对 MyGo 1.0 已有标准控件（如 `Tabs`、`Table`、`Select`、`Combobox`、`Dialog`、`CommandPalette` 等）做二次私有封装——标准控件应通过 `tokens.ApplyTheme` 统一换肤，而不是包壳。
  - 具体应用的业务页面（播放器、桌面歌词、WSL 发行版管理、`.wslconfig` 编辑器）或全局状态容器。

## 包一览

| 包名 | 职责说明 | 核心导出 |
| --- | --- | --- |
| `tokens` | 基于 `lite-kit/theme` 派生 Arc 浅色/深色完整语义色（内置主题 O(1) 缓存）、WCAG ≥4.5:1 对比度兜底、`Scaled` 无障碍字号缩放、中性透明玻璃与 Win10 兜底材质辅助、圆角/控件尺寸及 `ui.Theme` 同步 | `Tokens`、`For`、`ForMode`、`Scaled`、`BuildUITheme`、`ApplyTheme`、`Contrast`、`ShellChromeWith`、`WorkspacePaneBgWith`、`CardGlassBg`、`PanelGlassMaterial`、`FallbackShellMaterial` |
| `motion` | 统一 Arc 缓动曲线、弹簧参数、弹窗/横幅/遮罩进出场过渡，以及遵循系统「减弱动效」偏好的按压缩放 | `EaseStandard`、`EaseOut`、`SpringSmooth`、`ApplyPressScale`、`ModalTransition`、`BackdropTransition`、`ErrorBannerTransition` |
| `icons` | 线程安全、按需懒解析的 24×24 线形（`1.45px`）通用 UI SVG 图标库，应用专属图标通过运行期批量注册扩展 | `Get`、`Has`、`IsCore`、`Register`、`RegisterAll`、`Parse` |
| `components` | 基于 MyGo 1.0 原生控件的轻量 Arc 样式原语 | `TitleBarLayout`、`SettingRow`、`InsetDivider`、`ActionButton`、`IconButton`、`DangerIconButton`、`Badge`、`IconBadge`、`Notice`、`ProgressBar` |
| `setupui` | 统一单表面原生 Windows 安装/卸载窗口：按内容自动定高、内置中英双语、原地升级检测、盘符根目录自动补子目录、开机自启与静默启动联动、细粒度进度更新（不重建整树）、进行中防关闭拦截、同卷快速卸载交接及 `RunWindow` 一键启动 | `Config`、`UI`、`New`、`Engine`、`NewKitEngine`、`RunWindow`、`BrandBitmapIcon`、`LocalizedText` |
| `startupui` | 统一即时生效的「开机自动启动 + 静默启动（`--minimized`）」设置行，含禁用联动、写入失败自动回滚及 Windows 注册表读写辅助 | `Config`、`Rows`、`RegistryReader`、`RegistryApplier` |
| `appearanceui` | 统一即时生效的外观设置套件：外观模式（跟随系统/浅色/深色，支持 Signal/Watch 响应式同步）、强调色选择器、界面字体选择器与窗口材质/不透明度（玻璃/透明/不透明 + 50%～95% 滑杆） | `ThemeModeRow`、`AccentPicker`、`FontPicker`、`InstalledFonts`、`MaterialRows` |
| `languageui` | 统一即时生效的界面语言切换行，支持「跟随系统 / English / 简体中文」三段与「中文 / English」两段两种模式 | `Config`、`Row` |
| `updateui` | 统一即时生效的软件更新设置块：自动检查 / 自动安装开关 + 内联版本检查与细粒度 `ProgressBar` 下载进度条 + 上下文操作按钮与错误提示 | `State`、`Kind`、`Config`、`Section` |
| `appkit` | 薄 MyGo 运行时桥接层：统一 Setup CLI 分发与 `RepairInstallation`、`mygo.Updater` ↔ `lite-kit/updater` ↔ `updateui` 适配、静默启动更新确认、窗口主题/材质应用与托盘内存回收联动 | `HandleSetupCLI`、`HasMinimizedFlag`、`NewRepairFunc`、`NewMyGoUpdaterProvider`、`ConfirmMinimizedStart`、`SnapshotToUIState`、`SyncUpdateSignals`、`ApplyThemeSource`、`WindowVibrancy`、`WindowBackground`、`ApplyWindowMaterial`、`NewWindowIdleTrimmer` |
| `e2e` | 按构建标签接入 MyGo 自动化调试钩子：普通构建不链接任何调试代码，`-tags e2e` 链接 `plugins/automation`，再加 `e2e_headless` 调用 `apptest.Install`（无头假桌面） | 仅空白导入 `_ "github.com/11ximi/lite-ui/e2e"` |
| `trayui` | 统一 Arc 风格托盘面板：共享 `Panel` 快照模型、玻璃/主题跟随、固定图标列对齐、整行 hover/点击（含快捷键提示）、操作行/开关/行内图标按钮；`FamilyPanel` 产出全家族统一骨架（显示窗口 → 专属分区 → 设置… → 退出），`Controller` 管理锚定托盘图标的 `mygo.Flyout`，并为 Linux 生成同一快照的原生菜单回退 | `Panel`、`Section`、`Row`、`RowButton`、`FamilyLabels`、`FamilyOptions`（含 `ShowHint`，`Settings` 为 nil 时省略设置行）、`FamilyPanel`、`Options`、`View`、`Controller`、`Menu`、`SupportsFlyout` |

## 快速接入示例

### 1. 原生安装 / 卸载程序（`setupui`）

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

### 2. 即时生效设置模块（`startupui`、`appearanceui`、`languageui`、`updateui`）

四个设置模块均遵循统一的**点击即生效**约定，只需传入当前 `tokens.Tokens`、语言（`"en"` / `"zh-CN"`）与回调：

- **语言切换行**：`languageui.Row(languageui.Config{Tokens: d, Lang: lang, IncludeSystem: true, Current: ..., OnChange: ...})`
- **开机自启与静默启动**：`startupui.Rows(startupui.Config{Tokens: d, Lang: lang, Enabled: ..., Silent: ..., OnChange: ..., OnError: ...})`
- **外观三件套**：`appearanceui.ThemeModeRow(...)`、`appearanceui.AccentPicker(...)`、`appearanceui.FontPicker(...)`
- **软件更新设置块**：`updateui.Section(updateui.Config{Tokens: d, Lang: lang, State: ..., ProgressSig: ..., StageSig: ..., OnAutoCheck: ..., OnAutoInstall: ..., OnError: ..., OnCheck: ..., OnDownload: ..., OnInstall: ..., OnOpenPage: ...})`

## MyGo 版本兼容策略

`lite-ui/go.mod` 与所有 `lite-*` 应用统一对齐到 `v1.0.0-beta.15`，且只使用最核心稳定的保留式 UI 原语（`Row`、`Column`、`Box`、`Text`、`TextInputBase`、`Switch`、`ButtonBase`、`ProgressBar`、`Spinner`、`Icon`、`Image`、`Signal`、`Watch`、`DynamicOn`）。在 Go MVS 机制下，若未来有应用升级到更高版本 MyGo，也可平滑向上兼容。

## 本地验证命令

```sh
test -z "$(gofmt -l .)"
go vet ./...
go run github.com/egoist/mygo/cmd/mygo@v1.0.0-beta.15 vet .
CGO_ENABLED=0 go test -count=1 ./...
CGO_ENABLED=1 go test -race -count=1 ./...
```
