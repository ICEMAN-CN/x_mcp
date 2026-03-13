package main

import (
	"context"
	"encoding/json"
	"time"

	"github.com/go-rod/rod"
	"github.com/go-rod/stealth"
	"github.com/sirupsen/logrus"
	"github.com/xpzouying/twitter-x-mcp/browser"
	"github.com/xpzouying/twitter-x-mcp/configs"
	"github.com/xpzouying/twitter-x-mcp/cookies"
	"github.com/xpzouying/twitter-x-mcp/twitter"
)

// TwitterService Twitter 业务服务
type TwitterService struct{}

// NewTwitterService 创建 Twitter 服务实例
func NewTwitterService() *TwitterService {
	return &TwitterService{}
}

// OpenLoginBrowser 打开浏览器等待用户登录
func (s *TwitterService) OpenLoginBrowser(ctx context.Context) (*LoginResult, error) {
	// 使用非无头模式，使用已有的 Edge profile
	b := browser.NewBrowser(false,
		browser.WithBinPath(configs.GetBinPath()),
		browser.WithUserDataDir(configs.GetDefaultUserDataDir()),
	)
	defer b.Close()

	// 使用 stealth 模式创建页面
	page, err := stealth.Page(b)
	if err != nil {
		return nil, err
	}
	defer page.Close()

	loginAction := twitter.NewLogin(page)

	// 等待用户登录完成，设置超时
	loginCtx, cancel := context.WithTimeout(ctx, 10*time.Minute)
	defer cancel()

	cookieData, err := loginAction.OpenLoginBrowser(loginCtx)
	if err != nil {
		return nil, err
	}

	// 保存 cookies（使用已有 profile 时不需要，但保留以备其他用途）
	cookiePath := cookies.GetCookiesFilePath()
	cookieLoader := cookies.NewLoadCookie(cookiePath)
	if err := cookieLoader.SaveCookies(cookieData); err != nil {
		logrus.Warnf("failed to save cookies: %v", err)
	}

	return &LoginResult{
		Success: true,
		Message: "登录成功，cookies 已保存",
	}, nil
}

// CheckLoginStatus 检查登录状态
func (s *TwitterService) CheckLoginStatus(ctx context.Context) (*twitter.LoginStatusResponse, error) {
	b := newBrowser()
	defer b.Close()

	page, err := stealth.Page(b)
	if err != nil {
		return nil, err
	}
	defer page.Close()

	loginAction := twitter.NewLogin(page)

	isLoggedIn, profile, err := loginAction.CheckLoginStatus(ctx)
	if err != nil {
		return nil, err
	}

	response := &twitter.LoginStatusResponse{
		IsLoggedIn: isLoggedIn,
	}

	if profile != nil {
		response.Username = profile.Name
		response.UserID = profile.Handle
	}

	return response, nil
}

// GetTimeline 获取首页时间线
func (s *TwitterService) GetTimeline(ctx context.Context, count int) (*twitter.TimelineResponse, error) {
	if count <= 0 {
		count = 10
	}

	b := newBrowser()
	defer b.Close()

	page, err := stealth.Page(b)
	if err != nil {
		return nil, err
	}
	defer page.Close()

	timelineAction := twitter.NewTimeline(page)
	return timelineAction.GetTimeline(ctx, count)
}

// SearchTweets 搜索推文
func (s *TwitterService) SearchTweets(ctx context.Context, query string, count int) (*twitter.SearchResponse, error) {
	if count <= 0 {
		count = 10
	}

	b := newBrowser()
	defer b.Close()

	page, err := stealth.Page(b)
	if err != nil {
		return nil, err
	}
	defer page.Close()

	searchAction := twitter.NewSearch(page)
	return searchAction.Search(ctx, query, count)
}

// DeleteCookies 删除 cookies 文件
func (s *TwitterService) DeleteCookies(ctx context.Context) error {
	cookiePath := cookies.GetCookiesFilePath()
	cookieLoader := cookies.NewLoadCookie(cookiePath)
	return cookieLoader.DeleteCookies()
}

// SetCookies 设置 cookies（从浏览器导出的 JSON）
func (s *TwitterService) SetCookies(ctx context.Context, cookiesJSON string) error {
	// 直接保存到文件
	cookiePath := cookies.GetCookiesFilePath()
	cookieLoader := cookies.NewLoadCookie(cookiePath)
	return cookieLoader.SaveCookies([]byte(cookiesJSON))
}

// LoginResult 登录结果
type LoginResult struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
}

// newBrowser 创建浏览器实例
func newBrowser() *rod.Browser {
	return browser.NewBrowser(configs.IsHeadless(),
		browser.WithBinPath(configs.GetBinPath()),
		browser.WithUserDataDir(configs.GetDefaultUserDataDir()),
	)
}

// saveCookies 保存 cookies
func saveCookiesFromPage(page *rod.Page) error {
	cks, err := page.Browser().GetCookies()
	if err != nil {
		return err
	}

	data, err := json.Marshal(cks)
	if err != nil {
		return err
	}

	cookiePath := cookies.GetCookiesFilePath()
	cookieLoader := cookies.NewLoadCookie(cookiePath)
	return cookieLoader.SaveCookies(data)
}
