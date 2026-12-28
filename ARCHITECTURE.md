# Lite 家族架构分层与归属规范

本文档为整个 `lite-*` 桌面应用家族（`lite-kit`、`lite-ui`、`lite-wsl`、`lite-music` 及未来所有 `lite-*` 应用）确立**项目定性、边界红线与功能归属判定标准**。后续新增任何能力或新建应用，均以本文档为准。

---

## 1. 项目定性（三层架构模型）

整个 Lite 家族围绕「**Windows 优先、极低内存常驻、Arc 原生玻璃质感、纯 Go / MyGo 1.0 零 WebView**」的目标，严格划分为三个正交层级：

```text
┌──────────────────────────────────────────────────────────────────────┐
│ Layer 2: lite-* 业务应用（lite-wsl / lite-music / 未来新 App）        │
│   垂直领域业务后端 · 应用专属页面/交互 · 应用配置 Schema · 专属图标/词表 │
└───────────────────────────────┬──────────────────────────────────────┘
                                │ 依赖
┌───────────────────────────────▼──────────────────────────────────────┐
│ Layer 1: lite-ui（MyGo 1.0 设计体系 + 共享 UI 模块 + 薄运行时桥接层）   │
│   1A. Design System: tokens / motion / icons(通用) / components      │
│   1B. Shared UI Modules: setupui / startupui / appearanceui /        │
│                          languageui / updateui                       │
│   1C. Thin Runtime Bridges: appkit（Setup CLI / Updater / Window 材质）│
└───────────────────────────────┬──────────────────────────────────────┘
                                │ 依赖
┌───────────────────────────────▼──────────────────────────────────────┐
│ Layer 0: lite-kit（纯 Go、零 UI 框架依赖的系统与发版底座）              │
│   atomicfile · platform · theme · i18n · setup · updater · packaging │
└──────────────────────────────────────────────────────────────────────┘
```

### Layer 0 — `lite-kit`（纯 Go 系统与工程底座）
* **一句话定性**：无界面、零 `mygo` 依赖、`CGO_ENABLED=0`、可在任意平台无头全量测试的基础库与发布工具链。
* **依赖上限**：仅允许 Go 标准库与极少量纯 Go 系统包（如 `golang.org/x/sys`）。
* **核心职责**：
  * 文件系统与持久化安全：`atomicfile`（原子写、限长读、损坏备份）。
  * 操作系统底层集成：`platform`（内存工作集回收 `IdleTrimmer`、托盘运行期 GC/内存基线、系统版本与材质能力检测、Windows Run 开机自启、静默启动参数约定）。
  * 主题纯数据与色彩数学：`theme`（Arc Light/Dark 基准色板、WCAG 亮度与对比度计算、强调色校验、字体栈校验）。
  * 国际化引擎与静态审计：`i18n`、`i18n/i18ncheck`。
  * 安装/卸载引擎与清单修复：`setup`（Win32 进程检查、原子安装、COM 快捷方式、注册表、同卷快速卸载交接、`RepairInstallation`、CLI 参数解析）。
  * 框架无关更新状态机：`updater`（代际隔离、定时检查、节流进度、忙时推迟重启）。
  * 构建与发布打包：`packaging`、`cmd/litekit-ci`（`mygo.json`/`CHANGELOG.md` 校验、极薄 NSIS 自解压壳、便携包、SHA256SUMS）。
* **绝对红线**：禁止引入 `github.com/egoist/mygo` 或任何图形/窗口句柄；禁止引入具体应用的业务概念。

### Layer 1 — `lite-ui`（MyGo 1.0 共享 UI 与薄运行时桥接层）
* **一句话定性**：唯一允许同时依赖 `lite-kit` 与 `github.com/egoist/mygo` 的共享库，承载 Lite 家族统一的品牌视觉、跨应用 100% 相同的 UI 模块，以及消除重复宿主胶水的薄运行时桥接层。
* **内部三子层分工**：
  * **1A. 品牌设计体系与极薄原语**：`tokens`（语义令牌、玻璃材质色、`ui.Theme` 同步）、`motion`（缓动曲线与减弱动效适配）、`icons`（仅通用 24×24 线形 UI 图标 + `Register`/`RegisterAll` 扩展口）、`components`（`SettingRow`、`InsetDivider`、`ActionButton`、`IconButton`、`Badge`、`Notice`、`ProgressBar` 等极薄 Arc 原语）。
  * **1B. 跨应用共享功能 UI**：`setupui`、`startupui`、`appearanceui`、`languageui`、`updateui`。统一遵守即时生效、Signal 细粒度更新、内置中英双语、无障碍 Label 与 `ui.NewTester` 无头可测纪律。
  * **1C. 薄运行时桥接层（`appkit`）**：只封装所有 Lite 应用都要重复写的 MyGo 宿主接线逻辑，且完全不绑定具体应用的全局 `App`/`Settings` 结构：
    * Setup CLI 入口与 `Uninstall.exe` 分发、更新前后 `RepairInstallation` 包装；
    * `mygo.Updater` ↔ `lite-kit/updater` ↔ `lite-ui/updateui` 的标准适配器与静默启动 `ConfirmStart`；
    * 窗口主题源、Win10/Win11 材质与背景色应用、`IdleTrimmer` 窗口联动。
* **绝对红线**：
  * 禁止塞入纯 Go 非 UI 逻辑（必须下沉到 `lite-kit`）；
  * 禁止二次封装 MyGo 1.0 官方标准控件（`Tabs`、`Table`、`Select`、`Combobox`、`Dialog`、`CommandPalette`、`Toast` 等应直接通过 `tokens.ApplyTheme` 换肤）；
  * 禁止硬编码某个具体应用的业务图标、业务文案或全局状态容器。

### Layer 2 — `lite-*` 业务应用（`lite-wsl`、`lite-music` 及新应用）
* **一句话定性**：垂直领域产品，只关心自身业务价值、领域交互与专属体验。
* **归属内容**：
  * 领域后端与外部协议（如 WSL 命令与 VHDX 管理、音频解码与音乐源、Docker/SSH/剪贴板后端等）；
  * 应用自身 `Settings` 持久化 Schema（底层写盘调 `lite-kit/atomicfile`）；
  * 应用专属页面、领域弹窗、业务托盘菜单项、全局/局部快捷键；
  * 应用专属图标（启动时调用 `icons.RegisterAll(...)` 注册，不往 `lite-ui/icons` 塞）；
  * 应用专属中英翻译词表（底层调 `lite-kit/i18n`，单测接 `i18ncheck`）。

---

## 2. 新功能归属判定树（每次新增需求必查）

当你要加一个新功能或新工具函数时，按以下顺序自上而下判断，**命中第一条即止**：

1. **它是否只服务于当前某 1 个应用，或包含业务领域名词（WSL/音乐/容器/SSH 等）？**
   * 是 → **留在 Layer 2 具体应用中**（遵循 Rule of Two/Three：在第二个应用真实需要之前，不要提前抽象）。
2. **它是否完全不依赖 `github.com/egoist/mygo`（纯 Go 可在 Linux 无头单测）？**
   * 是 → **放进 Layer 0 `lite-kit`**（按职责归入 `atomicfile` / `platform` / `theme` / `i18n` / `setup` / `updater` / `packaging` 或新建纯 Go 子包）。
3. **它依赖 `mygo`，但本质上是对 MyGo 官方标准控件包一层壳？**
   * 是 → **不要进 `lite-ui`**！优先调 `tokens.ApplyTheme` 换肤，或在具体应用中直接组合 MyGo 原生控件。
4. **它依赖 `mygo`，且属于以下三类之一？**
   * 品牌视觉/动效/通用图标/极薄 Arc 排版原语 → **`lite-ui` 1A**（`tokens` / `motion` / `icons` / `components`）
   * 跨应用 100% 相同的独立设置块或向导窗口 → **`lite-ui` 1B**（`*ui` 子包）
   * 跨应用 100% 相同的 MyGo 运行时宿主胶水（不耦合应用状态结构） → **`lite-ui` 1C**（`appkit`）
5. **其余情况** → 默认留在 **Layer 2 具体应用**，待至少两个应用出现实质重复后再抽取上浮。

---

## 3. 常见能力归属速查表

| 能力 / 模块 | 归属仓库与包 | 原因说明 |
| --- | --- | --- |
| 原子写 JSON / 损坏配置备份 | `lite-kit/atomicfile` | 纯 Go 文件 IO，零 UI 依赖 |
| 内存工作集回收 / 托盘 GC 基线 / `--minimized` 识别 | `lite-kit/platform` | 纯 Go / Win32 底层运行期能力 |
| 安装引擎 / 卸载交接 / `.mygo-files` 修复 | `lite-kit/setup` | 纯 Go 引擎，全平台可测 |
| 自动更新状态机（代际隔离 / 忙时推迟） | `lite-kit/updater` | 框架无关状态机 |
| 发版校验 / NSIS 打包 / SHA256SUMS | `lite-kit/packaging` + `cmd/litekit-ci` | 纯 Go 构建与发布工具链 |
| Arc 色板令牌 / 玻璃透明色 / `ApplyTheme` | `lite-ui/tokens` | 依赖 `mygo/style` 与 `mygo/ui` |
| 设置行统一布局 (`SettingRow`) / 分割线 / Arc 按钮 | `lite-ui/components` | 极薄 Arc 样式原语 |
| 通用 UI 图标（close/check/search/settings 等） | `lite-ui/icons` | 跨应用共享的基础符号 |
| 业务专属图标（发行版、音符、容器、终端等） | 具体 App（调用 `icons.RegisterAll`） | 防止 `lite-ui/icons` 无限膨胀 |
| 安装/卸载窗口、语言/外观/自启/更新设置块 | `lite-ui/setupui`、`*ui` | 跨应用 100% 相同功能块 |
| `mygo.Updater` ↔ `lite-kit/updater` ↔ `updateui` 桥接 | `lite-ui/appkit` | 消除各 App 重复的 MyGo 更新胶水 |
| `main()` 安装参数分发 + 窗口材质/主题应用 | `lite-ui/appkit` | 消除各 App 重复的 MyGo 宿主胶水 |
| 业务配置结构与业务页面（如 `.wslconfig`、歌单页） | 具体 App (`internal/...`) | 强领域绑定，不得污染共享层 |

---

## 4. 升级与发版顺序规范

依赖方向严格单向：`lite-kit` → `lite-ui` → `lite-*` 应用。

1. **纯 Go 改动先发 `lite-kit`**：通过 `CGO_ENABLED=0 go test -race -count=1 ./...` 与 `go vet ./...` → 打 tag（如 `v0.x.y`）并推送。
2. **UI / 运行时桥接改动再发 `lite-ui`**：同步 `lite-ui/go.mod` 中的 `lite-kit` 版本 → 通过 `gofmt`、`go vet`、`mygo vet`、`CGO_ENABLED=0/1` 测试及 6 平台交叉编译 → 打 tag 并推送。
3. **下游 `lite-*` 应用按需升级**：升级 `go.mod`（并同步各自 `THIRD_PARTY_NOTICES.txt`），避免跨仓库隐式耦合或使用未发布的本地 `replace`。
