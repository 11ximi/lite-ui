package setupui

import (
	"fmt"
	"strings"

	kiti18n "github.com/11ximi/lite-kit/i18n"
)

// LocalizedText holds paired English and Simplified Chinese strings for optional
// app-specific overrides inside the unified setup UI.
type LocalizedText struct {
	EN string
	ZH string
}

// Resolve picks the localized string for lang, falling back to the non-empty side.
func (l LocalizedText) Resolve(lang string) string {
	if isChinese(lang) {
		if l.ZH != "" {
			return l.ZH
		}
		return l.EN
	}
	if l.EN != "" {
		return l.EN
	}
	return l.ZH
}

// IsEmpty reports whether both language variants are empty.
func (l LocalizedText) IsEmpty() bool {
	return strings.TrimSpace(l.EN) == "" && strings.TrimSpace(l.ZH) == ""
}

func isChinese(lang string) bool {
	norm := strings.ToLower(strings.TrimSpace(strings.ReplaceAll(lang, "_", "-")))
	return norm == "zh" || norm == "zh-cn" || norm == "zh-hans" || norm == "zh-sg"
}

func normalizeLang(lang string) string {
	if isChinese(lang) {
		return kiti18n.Chinese
	}
	return kiti18n.English
}

var catalog = kiti18n.New(map[string]string{
	"Application title bar drag area": "应用标题栏拖动区域",
	"Install %s":                      "安装 %s",
	"Upgrade %s":                      "升级 %s",
	"Uninstall %s":                    "卸载 %s",
	"Version v%s · Fresh install":     "版本 v%s · 全新安装",
	"Version v%s · In-place upgrade preserves your settings and data":        "版本 v%s · 原地升级，保留你的设置与数据",
	"Fresh install · You can adjust startup options later in Settings":       "全新安装 · 安装后可随时在设置中调整启动选项",
	"In-place upgrade · Preserves your existing settings and data":           "原地升级 · 保留你的现有设置与数据",
	"Removes the application files, shortcuts, and Windows uninstall entry.": "移除程序文件、快捷方式与 Windows 卸载注册表项。",
	"Install location":                                        "安装位置",
	"Installed location":                                      "已安装位置",
	"Choose Install Location":                                 "选择安装位置",
	"Change…":                                                 "更改…",
	"Create desktop shortcut":                                 "创建桌面快捷方式",
	"Place a %s icon on your desktop":                         "在桌面放置 %s 图标",
	"Create Start Menu shortcuts":                             "创建开始菜单快捷方式",
	"Find and launch %s from the Start menu":                  "可从开始菜单搜索并启动 %s",
	"Launch at startup":                                       "开机自动启动",
	"Run %s automatically when you sign in to Windows":        "登录 Windows 后自动运行 %s",
	"Start minimized":                                         "静默启动",
	"Stay in the system tray without opening the main window": "开机启动时仅驻留托盘，不弹出主窗口",
	"Also remove user settings and cache":                     "同时删除用户设置与缓存",
	"Removes saved settings and local cache.":                 "删除已保存的设置与本地缓存。",
	"Removes saved settings and local cache in %s":            "删除位于 %s 的用户设置与缓存",
	"You can change startup options later in Settings":        "安装后可随时在设置中修改开机自启",
	"Install":                     "立即安装",
	"Upgrade":                     "立即升级",
	"Uninstall":                   "卸载",
	"Cancel":                      "取消",
	"Retry":                       "重试",
	"Finish":                      "完成",
	"Installing %s…":              "正在安装 %s…",
	"Upgrading %s…":               "正在升级 %s…",
	"Uninstalling %s…":            "正在卸载 %s…",
	"Checking running processes…": "正在检查运行中的进程…",
	"Writing application files…":  "正在写入程序文件…",
	"Removing application files…": "正在移除程序文件…",
	"Please keep this window open while it runs":            "执行期间请保持此窗口打开",
	"Installation progress":                                 "安装进度",
	"Installation complete":                                 "安装完成",
	"Upgrade complete":                                      "升级完成",
	"Uninstall complete":                                    "卸载完成",
	"%s is ready at %s":                                     "%s 已就绪，位于 %s",
	"%s has been cleanly removed from your system.":         "%s 已从系统中干净移除。",
	"Launch %s now":                                         "立即启动 %s",
	"Open the main window as soon as installation finishes": "安装完成后立即打开主窗口",
	"Choose a valid install folder.":                        "请选择有效的安装目录。",
	"%s isn't installed in this folder.":                    "此目录中未安装 %s。",
	"%s is currently running. Close it and try again.":      "%s 正在运行，请先退出后再试。",
	"Couldn't open the folder picker.":                      "无法打开目录选择器。",
	"Couldn't launch %s: %s":                                "无法启动 %s：%s",
	"Done":                                                  "完成",
})

func tr(lang, key string, args ...any) string {
	tmpl := catalog.Translate(lang, key)
	if len(args) == 0 {
		return tmpl
	}
	return fmt.Sprintf(tmpl, args...)
}
