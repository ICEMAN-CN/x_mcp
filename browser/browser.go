package browser

import (
	"encoding/json"
	"net/url"
	"os"

	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/launcher"
	"github.com/go-rod/rod/lib/proto"
	"github.com/sirupsen/logrus"
	"github.com/xpzouying/twitter-x-mcp/configs"
	"github.com/xpzouying/twitter-x-mcp/cookies"
)

type browserConfig struct {
	binPath     string
	userDataDir string
}

type Option func(*browserConfig)

func WithBinPath(binPath string) Option {
	return func(c *browserConfig) {
		c.binPath = binPath
	}
}

func WithUserDataDir(dir string) Option {
	return func(c *browserConfig) {
		c.userDataDir = dir
	}
}

// maskProxyCredentials masks username and password in proxy URL for safe logging
func maskProxyCredentials(proxyURL string) string {
	u, err := url.Parse(proxyURL)
	if err != nil || u.User == nil {
		return proxyURL
	}
	if _, hasPassword := u.User.Password(); hasPassword {
		u.User = url.UserPassword("***", "***")
	} else {
		u.User = url.User("***")
	}
	return u.String()
}

// Cookie 表示从浏览器导出的 cookie 格式（Cookie Editor 格式）
type Cookie struct {
	Name           string  `json:"name"`
	Value          string  `json:"value"`
	Domain         string  `json:"domain"`
	Path           string  `json:"path"`
	ExpirationDate float64 `json:"expirationDate,omitempty"`
	Expires        float64 `json:"expires,omitempty"` // 有些格式用 expires
	HttpOnly       bool    `json:"httpOnly,omitempty"`
	Secure         bool    `json:"secure,omitempty"`
	SameSite       string  `json:"sameSite,omitempty"`
	HostOnly       bool    `json:"hostOnly,omitempty"`
	Session        bool    `json:"session,omitempty"`
}

// NewBrowser 创建浏览器实例（支持使用已有 profile）
func NewBrowser(headless bool, options ...Option) *rod.Browser {
	cfg := &browserConfig{}
	for _, opt := range options {
		opt(cfg)
	}

	binPath := cfg.binPath
	if binPath == "" {
		binPath = configs.GetBinPath()
	}

	userDataDir := cfg.userDataDir
	if userDataDir == "" {
		userDataDir = configs.GetUserDataDir()
	}

	// 创建 launcher
	l := launcher.New()

	if binPath != "" {
		l.Bin(binPath)
		logrus.Infof("Using browser: %s", binPath)
	}

	// 如果指定了用户数据目录，使用已有的浏览器 profile
	if userDataDir != "" {
		l.UserDataDir(userDataDir)
		logrus.Infof("Using browser profile: %s", userDataDir)
	}

	// 设置 headless 模式
	if headless {
		l.Headless(true)
	} else {
		l.Headless(false)
	}

	// 设置代理
	if proxy := os.Getenv("TX_PROXY"); proxy != "" {
		l.Proxy(proxy)
		logrus.Infof("Using proxy: %s", maskProxyCredentials(proxy))
	}

	// 启动浏览器
	url, err := l.Launch()
	if err != nil {
		logrus.Fatalf("Failed to launch browser: %v", err)
	}

	// 连接浏览器
	browser := rod.New().ControlURL(url).MustConnect()

	// 加载 cookies
	cookiePath := cookies.GetCookiesFilePath()
	cookieLoader := cookies.NewLoadCookie(cookiePath)

	if data, err := cookieLoader.LoadCookies(); err == nil {
		if err := setCookies(browser, data); err != nil {
			logrus.Warnf("failed to set cookies: %v", err)
		} else {
			logrus.Infof("loaded %d cookies from file", len(data)/100) // rough estimate
		}
	} else {
		logrus.Debugf("no cookies to load: %v", err)
	}

	return browser
}

// setCookies 将 cookies 设置到浏览器
func setCookies(browser *rod.Browser, data []byte) error {
	var exportedCookies []Cookie
	if err := json.Unmarshal(data, &exportedCookies); err != nil {
		return err
	}

	var networkCookies []*proto.NetworkCookieParam
	for _, c := range exportedCookies {
		// 只设置 x.com 和 twitter.com 相关的 cookies
		if c.Domain == "" {
			continue
		}
		domain := c.Domain
		if domain[0] == '.' {
			domain = domain[1:] // 去掉开头的点
		}
		if domain != "x.com" && domain != "twitter.com" {
			continue
		}

		cookie := &proto.NetworkCookieParam{
			Name:   c.Name,
			Value:  c.Value,
			Domain: c.Domain,
			Path:   c.Path,
			Secure: c.Secure,
		}

		// 处理过期时间（浮点数时间戳）
		exp := c.ExpirationDate
		if exp == 0 {
			exp = c.Expires
		}
		if exp > 0 {
			cookie.Expires = proto.TimeSinceEpoch(exp)
		}

		networkCookies = append(networkCookies, cookie)
	}

	if len(networkCookies) == 0 {
		logrus.Warn("no valid x.com cookies found in exported data")
		return nil
	}

	logrus.Infof("Setting %d cookies for x.com", len(networkCookies))

	// 设置 cookies
	return browser.SetCookies(networkCookies)
}
