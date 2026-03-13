package configs

import (
	"os"
	"runtime"
)

var (
	useHeadless = false // 默认非无头模式，方便调试和查看浏览器
	binPath     = ""
	userDataDir = "" // 浏览器用户数据目录
)

func InitHeadless(h bool) {
	useHeadless = h
}

// IsHeadless 是否无头模式
func IsHeadless() bool {
	return useHeadless
}

func SetBinPath(b string) {
	binPath = b
}

func GetBinPath() string {
	if binPath != "" {
		return binPath
	}
	// 默认使用 Edge 浏览器
	return GetDefaultBrowserPath()
}

// SetUserDataDir 设置浏览器用户数据目录
func SetUserDataDir(d string) {
	userDataDir = d
}

// GetUserDataDir 获取浏览器用户数据目录
func GetUserDataDir() string {
	if userDataDir != "" {
		return userDataDir
	}
	return ""
}

// GetDefaultBrowserPath 获取默认浏览器路径（Chrome 优先）
func GetDefaultBrowserPath() string {
	switch runtime.GOOS {
	case "darwin":
		// macOS: Chrome 优先
		paths := []string{
			"/Applications/Google Chrome.app/Contents/MacOS/Google Chrome",
			"/Applications/Chromium.app/Contents/MacOS/Chromium",
			"/Applications/Microsoft Edge.app/Contents/MacOS/Microsoft Edge",
		}
		for _, p := range paths {
			if _, err := os.Stat(p); err == nil {
				return p
			}
		}
	case "windows":
		// Windows: Chrome 优先
		paths := []string{
			"C:\\Program Files\\Google\\Chrome\\Application\\chrome.exe",
			"C:\\Program Files (x86)\\Google\\Chrome\\Application\\chrome.exe",
			"C:\\Program Files (x86)\\Microsoft\\Edge\\Application\\msedge.exe",
			"C:\\Program Files\\Microsoft\\Edge\\Application\\msedge.exe",
		}
		for _, p := range paths {
			if _, err := os.Stat(p); err == nil {
				return p
			}
		}
	case "linux":
		paths := []string{
			"/usr/bin/google-chrome",
			"/usr/bin/chromium-browser",
			"/usr/bin/chromium",
			"/usr/bin/microsoft-edge",
		}
		for _, p := range paths {
			if _, err := os.Stat(p); err == nil {
				return p
			}
		}
	}
	return ""
}

// GetDefaultUserDataDir 获取默认浏览器用户数据目录
// 使用独立目录，不与日常 Chrome 冲突
func GetDefaultUserDataDir() string {
	// 优先使用环境变量
	if dir := os.Getenv("TX_USER_DATA_DIR"); dir != "" {
		return dir
	}

	// 默认使用项目目录下的 chrome-profile
	// 这样不会与用户的日常 Chrome 冲突
	return "chrome-profile"
}
