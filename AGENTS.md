# AGENTS.md — lite-ui 开发规范

本文件约定 `github.com/11ximi/lite-ui` 的架构边界、编码纪律与发布验证清单，供 AI 助手与协作者遵循。

## 1. 仓库定位与红线

`lite-ui` 是 `lite-*` 桌面应用（`lite-music`、`lite-wsl` 等）共享的 **MyGo 1.0 原生 UI 与薄运行时桥接层**（Layer 1），与纯 Go 底座 [`lite-kit`](https://github.com/11ximi/lite-kit)（Layer 0）分工协作。完整的三层项目定性与归属判定规范见 [ARCHITECTURE.md](ARCHITECTURE.md)。

### 允许放进来的内容
1. **Layer 1A · 品牌设计体系**：`tokens`（Arc 浅/深语义色、对比度兜底、中性玻璃表面）、`motion`（动效曲线与过渡）、`icons`（24×24 线宽 1.45 懒解析通用 UI SVG 图标库，应用专属图标通过 `Register`/`RegisterAll` 注入）、`components`（轻量 Arc 样式原语，如 `SettingRow`、`InsetDivider`、`ActionButton` 等）。
2. **Layer 1B · 跨应用 100% 相同的独立功能模块**：
   - `setupui`：统一原生 Windows 安装与卸载窗口；
   - `startupui`：Windows 开机自启与静默启动（`--minimized`）即时保存设置行；
   - `appearanceui`：外观模式、强调色色板、界面字体选择器与窗口材质/不透明度即时保存设置块；
   - `languageui`：界面语言即时保存切换行；
   - `updateui`：软件更新开关、内联状态/下载进度条与操作按钮块。
3. **Layer 1C · 薄运行时桥接层（`appkit`）**：
   - 统一封装跨应用 100% 重复的 MyGo 宿主接线逻辑（`HandleSetupCLI` / `NewRepairFunc` / `NewMyGoUpdaterProvider` / `ConfirmMinimizedStart` / `SnapshotToUIState` / `SyncUpdateSignals` / `ApplyThemeSource` / `ApplyWindowMaterial` / `NewWindowIdleTrimmer`），严禁耦合任何具体应用的全局 `App` / `Settings` 结构。

### 严禁放进来的内容
- **禁止放纯 Go 非 UI 逻辑**：操作系统集成、注册表底层、安装引擎、打包、i18n 引擎、更新状态机、原子写盘等一律放在 `lite-kit`，不得塞进 `lite-ui`。
- **禁止重复包装 MyGo 1.0 标准控件**：不要为 `Tabs`、`Table`、`Select`、`Combobox`、`Dialog`、`CommandPalette`、`Toast` 等已有官方控件再造一层私有组件库；统一外观优先通过 `tokens.ApplyTheme` 注入 `ui.Theme`。
- **禁止绑定具体应用的状态容器**：所有导出组件与窗口都必须通过普通 Go `Config` 结构体、回调函数和 `*ui.Signal` 注入，不得耦合任何单一应用的全局 `App` / `settings` 结构。

## 2. 设计与交互规范

- **统一即时生效（点击即保存）**：所有共享设置模块（`startupui`、`appearanceui`、`updateui`）默认采用点击/提交即刻生效保存模型；若底层写入失败（例如 Windows 注册表无权限），必须将开关自动回滚到真实状态并通过 `OnError` 回调通知宿主弹出提示。
- **遵循 MyGo 1.0 保留式 UI 纪律**：
  - 视图函数只执行一次，变化状态通过 `*ui.Signal` 或 getter 绑定驱动，不在视图体里直接读取会变化的信号。
  - 高频状态更新（例如 `setupui` 的文件复制进度、`updateui` 的更新包下载进度）**必须只更新细粒度信号**，禁止触发 `ui.DynamicOn` 整树重建。
  - 动效必须尊重系统「减弱动效」偏好（通过 `motion.ApplyPressScale`），透明材质必须兼容 `c.Vibrancy()` 开关两种状态。
  - 任何修改后都必须保持 `mygo vet .` **零警告**。
- **内置中英双语 i18n**：`setupui`、`startupui`、`appearanceui`、`updateui` 的用户可见文案全部通过 `lite-kit/i18n.Catalog` 管理（英文源文 → 简体中文），中英文格式占位符（如 `%s`）必须严格一一对应，测试须确保渲染结果中不出现 `%!(`。
- **可访问性与测试定位**：每个交互控件（开关、按钮、输入框、进度条）都必须带明确的 `.Label(...)`（以及必要的 `.AccessDisabled` / `.AccessSelected`），确保 `ui.NewTester` 无头测试和读屏软件能稳定定位。
- **MyGo 版本约束**：`go.mod` 保持在各消费端应用中最低兼容的 MyGo 1.0 版本，避免依赖实验性或未稳定 API，以免卡住下游应用独立升级。

## 3. 目录结构

```text
lite-ui/
├── ARCHITECTURE.md  # Lite 家族三层架构定性与新功能归属判定规范
├── tokens/          # Arc 浅/深语义令牌（内置主题 O(1) 缓存）、玻璃表面、ui.Theme 同步
├── motion/          # 缓动曲线、弹簧、进出场过渡、遵循减弱动效的按压缩放
├── icons/           # 线程安全懒解析 24×24 线形通用 UI SVG 图标库（支持 Register/RegisterAll）
├── components/      # 轻量 Arc 原语（TitleBarLayout、SettingRow、InsetDivider、ActionButton、IconButton、DangerIconButton、Badge、IconBadge、Notice、ProgressBar）
├── setupui/         # 统一原生安装/卸载窗口（状态机、视图与 RunWindow 入口）
├── startupui/       # 即时保存的开机自启 + 静默启动设置行
├── appearanceui/    # 即时保存的外观模式 + 强调色选择器 + 界面字体选择器 + 窗口材质/不透明度
├── languageui/      # 即时保存的界面语言切换行
├── updateui/        # 即时保存的软件更新开关、内联状态/进度条与操作区
├── appkit/          # 薄 MyGo 运行时桥接层（Setup CLI、MyGo Updater 适配、窗口材质与内存回收联动）
├── e2e/             # 按构建标签接入 MyGo 自动化调试（e2e → plugins/automation，e2e_headless → apptest）
├── trayui/          # 统一 Arc 风格托盘面板（Flyout + 玻璃表面、媒体卡片、操作行/开关/行内按钮）与 Linux 原生菜单回退
└── internal/
    └── langutil/    # 内部语言归一化与字符串兜底辅助
```

## 4. 提交与发版前必跑验证

每次改动提交或打 tag 前，必须全部通过以下检查：

```sh
gofmt -w .
test -z "$(gofmt -l .)"
go vet ./...
go run github.com/egoist/mygo/cmd/mygo@v1.0.0-beta.15 vet .
CGO_ENABLED=0 go test -count=1 ./...
CGO_ENABLED=1 go test -race -count=1 ./...
```

并验证 6 个桌面目标平台无 cgo 交叉编译通过：

```sh
for target in windows/amd64 windows/arm64 darwin/arm64 darwin/amd64 linux/amd64 linux/arm64; do
  GOOS=${target%/*} GOARCH=${target#*/} CGO_ENABLED=0 go build ./...
done
```

凡涉及 `setupui` 视觉布局修改，必须导出无头预览图并逐张目检确认：

```sh
LITE_UI_PREVIEW_DIR=/tmp/lite-ui-previews go test -run TestExportPreviews ./setupui
```

在交付说明中须如实注明：Linux 无头 `ui.NewTester` 测试无法覆盖 Windows/macOS 真机 GPU 渲染、原生 DWM 圆角与 Acrylic 材质观感以及系统原生目录选择弹窗的实机往返。

## 5. 发版流程

1. 确认上述全部验证通过，且 `README.md` 与当前导出的包保持一致。
2. 整理干净提交并推送到 `main`。
3. 按语义化版本打 tag（`v0.x.y`）并推送（`git push origin v0.x.y`）。
4. 确认 GitHub Actions CI 在 `main` 和对应 tag 上均变绿后，再升级下游应用（`lite-wsl`、`lite-music`）。
5. 升级 `lite-wsl` 时，务必同步更新其 `THIRD_PARTY_NOTICES.txt` 中的 `github.com/11ximi/lite-ui` 版本号。
