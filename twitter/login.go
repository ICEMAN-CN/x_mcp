package twitter

import (
	"context"
	"encoding/json"
	"time"

	"github.com/go-rod/rod"
	"github.com/pkg/errors"
	"github.com/sirupsen/logrus"
)

// LoginAction 登录相关操作
type LoginAction struct {
	page *rod.Page
}

// NewLogin 创建登录操作实例
func NewLogin(page *rod.Page) *LoginAction {
	return &LoginAction{page: page}
}

// CheckLoginStatus 检查登录状态
// 通过检查侧边栏的用户菜单按钮来判断是否已登录
func (a *LoginAction) CheckLoginStatus(ctx context.Context) (bool, *UserProfile, error) {
	pp := a.page.Context(ctx)

	// 导航到 Twitter 首页
	pp.MustNavigate("https://x.com/home").MustWaitLoad()
	time.Sleep(2 * time.Second)

	// 检查侧边栏用户菜单按钮（已登录状态下存在）
	// 选择器：[data-testid="SideNav_AccountSwitcher_Button"]
	selectors := []string{
		`[data-testid="SideNav_AccountSwitcher_Button"]`,
		`[data-testid="AppTabBar_Home_Link"]`,
		`nav[role="navigation"] [data-testid="UserAvatar"]`,
	}

	for _, selector := range selectors {
		exists, _, err := pp.Has(selector)
		if err != nil {
			logrus.Debugf("check selector %s error: %v", selector, err)
			continue
		}
		if exists {
			// 尝试获取用户信息
			profile, err := a.getUserProfile(pp)
			if err != nil {
				logrus.Warnf("failed to get user profile: %v", err)
			}
			return true, profile, nil
		}
	}

	// 检查是否在登录页面
	if exists, _, _ := pp.Has(`[data-testid="loginButton"]`); exists {
		return false, nil, nil
	}

	// 检查是否需要验证
	if exists, _, _ := pp.Has(`[data-testid="ocfEnterTextTextInput"]`); exists {
		logrus.Warn("Twitter requires verification/challenge")
		return false, nil, nil
	}

	return false, nil, nil
}

// getUserProfile 从页面获取当前登录用户的信息
func (a *LoginAction) getUserProfile(page *rod.Page) (*UserProfile, error) {
	profile := &UserProfile{}

	// 尝试从侧边栏获取用户信息
	// 点击用户菜单按钮获取更多信息
	userMenuBtn, err := page.Element(`[data-testid="SideNav_AccountSwitcher_Button"]`)
	if err != nil {
		return nil, errors.Wrap(err, "failed to find user menu button")
	}

	// 尝试从 aria-label 获取用户名
	if ariaLabel, err := userMenuBtn.Attribute("aria-label"); err == nil && ariaLabel != nil {
		// aria-label 格式通常是 "账号菜单 (用户名)"
		profile.Name = *ariaLabel
	}

	// 尝试获取头像
	if avatar, err := page.Element(`[data-testid="UserAvatar"] img`); err == nil {
		if src, err := avatar.Attribute("src"); err == nil && src != nil {
			profile.AvatarURL = *src
		}
	}

	return profile, nil
}

// OpenLoginBrowser 打开浏览器等待用户手动登录
// 返回登录成功后的 cookies
func (a *LoginAction) OpenLoginBrowser(ctx context.Context) ([]byte, error) {
	pp := a.page.Context(ctx)

	// 导航到 Twitter 登录页
	pp.MustNavigate("https://x.com/i/flow/login").MustWaitLoad()
	logrus.Info("请在浏览器中完成登录...")

	// 等待登录成功
	// 检测首页出现或用户菜单按钮出现
	for {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		default:
		}

		// 检查是否登录成功（跳转到首页）
		info, err := pp.Info()
		if err == nil {
			currentURL := info.URL
			if currentURL == "https://x.com/home" || currentURL == "https://x.com/" {
				// 再检查用户菜单按钮
				if exists, _, _ := pp.Has(`[data-testid="SideNav_AccountSwitcher_Button"]`); exists {
					logrus.Info("登录成功！")

					// 获取 cookies
					cookies, err := pp.Browser().GetCookies()
					if err != nil {
						return nil, errors.Wrap(err, "failed to get cookies")
					}

					data, err := json.Marshal(cookies)
					if err != nil {
						return nil, errors.Wrap(err, "failed to marshal cookies")
					}

					return data, nil
				}
			}
		}

		time.Sleep(1 * time.Second)
	}
}

// WaitForLogin 等待登录完成
func (a *LoginAction) WaitForLogin(ctx context.Context) bool {
	pp := a.page.Context(ctx)
	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return false
		case <-ticker.C:
			// 检查用户菜单按钮是否存在
			if exists, _, _ := pp.Has(`[data-testid="SideNav_AccountSwitcher_Button"]`); exists {
				return true
			}
			// 检查是否在首页
			info, err := pp.Info()
			if err == nil && info.URL == "https://x.com/home" {
				return true
			}
		}
	}
}
