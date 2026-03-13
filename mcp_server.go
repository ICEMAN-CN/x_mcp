package main

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"runtime/debug"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/sirupsen/logrus"
)

// Helper functions for annotation pointers
func boolPtr(b bool) *bool { return &b }

// MCP 工具参数结构体定义

// SearchTweetsArgs 搜索推文参数
type SearchTweetsArgs struct {
	Query string `json:"query" jsonschema:"搜索关键词"`
	Count int    `json:"count,omitempty" jsonschema:"返回数量，默认10"`
}

// GetTimelineArgs 获取时间线参数
type GetTimelineArgs struct {
	Count int `json:"count,omitempty" jsonschema:"返回数量，默认10"`
}

// SetCookiesArgs 设置 cookies 参数
type SetCookiesArgs struct {
	Cookies string `json:"cookies" jsonschema:"从浏览器导出的 cookies JSON 字符串。使用 Cookie Editor 扩展导出 x.com 的 cookies"`
}

// InitMCPServer 初始化 MCP Server
func InitMCPServer(appServer *AppServer) *mcp.Server {
	// 创建 MCP Server
	server := mcp.NewServer(
		&mcp.Implementation{
			Name:    "twitter-x-mcp",
			Version: "1.0.0",
		},
		nil,
	)

	// 注册所有工具
	registerTools(server, appServer)

	logrus.Info("MCP Server initialized with official SDK")

	return server
}

func withPanicRecovery[T any](
	toolName string,
	handler func(context.Context, *mcp.CallToolRequest, T) (*mcp.CallToolResult, any, error),
) func(context.Context, *mcp.CallToolRequest, T) (*mcp.CallToolResult, any, error) {

	return func(ctx context.Context, req *mcp.CallToolRequest, args T) (result *mcp.CallToolResult, resp any, err error) {
		defer func() {
			if r := recover(); r != nil {
				logrus.WithFields(logrus.Fields{
					"tool":  toolName,
					"panic": r,
				}).Error("Tool handler panicked")

				logrus.Errorf("Stack trace:\n%s", debug.Stack())

				result = &mcp.CallToolResult{
					Content: []mcp.Content{
						&mcp.TextContent{
							Text: fmt.Sprintf("工具 %s 执行时发生内部错误: %v\n\n请查看服务端日志获取详细信息。", toolName, r),
						},
					},
					IsError: true,
				}
				resp = nil
				err = nil
			}
		}()

		return handler(ctx, req, args)
	}
}

// registerTools 注册所有 MCP 工具
func registerTools(server *mcp.Server, appServer *AppServer) {
	// 工具 1: 打开浏览器登录
	mcp.AddTool(server,
		&mcp.Tool{
			Name:        "open_login_browser",
			Description: "打开浏览器窗口，等待用户手动扫码登录 Twitter/X。登录成功后会自动保存 cookies。",
			Annotations: &mcp.ToolAnnotations{
				Title:           "Open Login Browser",
				DestructiveHint: boolPtr(false),
			},
		},
		withPanicRecovery("open_login_browser", func(ctx context.Context, req *mcp.CallToolRequest, _ any) (*mcp.CallToolResult, any, error) {
			result := appServer.handleOpenLoginBrowser(ctx)
			return convertToMCPResult(result), nil, nil
		}),
	)

	// 工具 2: 检查登录状态
	mcp.AddTool(server,
		&mcp.Tool{
			Name:        "check_login_status",
			Description: "检查 Twitter/X 登录状态",
			Annotations: &mcp.ToolAnnotations{
				Title:        "Check Login Status",
				ReadOnlyHint: true,
			},
		},
		withPanicRecovery("check_login_status", func(ctx context.Context, req *mcp.CallToolRequest, _ any) (*mcp.CallToolResult, any, error) {
			result := appServer.handleCheckLoginStatus(ctx)
			return convertToMCPResult(result), nil, nil
		}),
	)

	// 工具 3: 获取时间线
	mcp.AddTool(server,
		&mcp.Tool{
			Name:        "get_timeline",
			Description: "获取 Twitter/X 首页时间线推文列表",
			Annotations: &mcp.ToolAnnotations{
				Title:        "Get Timeline",
				ReadOnlyHint: true,
			},
		},
		withPanicRecovery("get_timeline", func(ctx context.Context, req *mcp.CallToolRequest, args GetTimelineArgs) (*mcp.CallToolResult, any, error) {
			result := appServer.handleGetTimeline(ctx, args.Count)
			return convertToMCPResult(result), nil, nil
		}),
	)

	// 工具 4: 搜索推文
	mcp.AddTool(server,
		&mcp.Tool{
			Name:        "search_tweets",
			Description: "根据关键词搜索 Twitter/X 推文",
			Annotations: &mcp.ToolAnnotations{
				Title:        "Search Tweets",
				ReadOnlyHint: true,
			},
		},
		withPanicRecovery("search_tweets", func(ctx context.Context, req *mcp.CallToolRequest, args SearchTweetsArgs) (*mcp.CallToolResult, any, error) {
			result := appServer.handleSearchTweets(ctx, args.Query, args.Count)
			return convertToMCPResult(result), nil, nil
		}),
	)

	// 工具 5: 设置 Cookies（手动登录后导入）
	mcp.AddTool(server,
		&mcp.Tool{
			Name:        "set_cookies",
			Description: "手动设置 Twitter/X cookies（从浏览器导出的 cookies JSON 字符串）。如果自动登录失败，请在浏览器中手动登录 x.com 后，使用 Cookie Editor 扩展导出 cookies，然后通过此工具导入。",
			Annotations: &mcp.ToolAnnotations{
				Title:           "Set Cookies",
				DestructiveHint: boolPtr(false),
			},
		},
		withPanicRecovery("set_cookies", func(ctx context.Context, req *mcp.CallToolRequest, args SetCookiesArgs) (*mcp.CallToolResult, any, error) {
			result := appServer.handleSetCookies(ctx, args.Cookies)
			return convertToMCPResult(result), nil, nil
		}),
	)

	logrus.Infof("Registered %d MCP tools", 5)
}

// convertToMCPResult 将自定义的 MCPToolResult 转换为官方 SDK 的格式
func convertToMCPResult(result *MCPToolResult) *mcp.CallToolResult {
	var contents []mcp.Content
	for _, c := range result.Content {
		switch c.Type {
		case "text":
			contents = append(contents, &mcp.TextContent{Text: c.Text})
		case "image":
			// 解码 base64 字符串为 []byte
			imageData, err := base64.StdEncoding.DecodeString(c.Data)
			if err != nil {
				logrus.WithError(err).Error("Failed to decode base64 image data")
				// 如果解码失败，添加错误文本
				contents = append(contents, &mcp.TextContent{
					Text: "图片数据解码失败: " + err.Error(),
				})
			} else {
				contents = append(contents, &mcp.ImageContent{
					Data:     imageData,
					MIMEType: c.MimeType,
				})
			}
		}
	}

	return &mcp.CallToolResult{
		Content: contents,
		IsError: result.IsError,
	}
}

// MCP Handler 实现

// handleOpenLoginBrowser 处理打开浏览器登录
func (s *AppServer) handleOpenLoginBrowser(ctx context.Context) *MCPToolResult {
	result, err := s.twitterService.OpenLoginBrowser(ctx)
	if err != nil {
		return &MCPToolResult{
			IsError: true,
			Content: []MCPContent{
				{Type: "text", Text: fmt.Sprintf("打开浏览器失败: %v", err)},
			},
		}
	}

	data, _ := json.MarshalIndent(result, "", "  ")
	return &MCPToolResult{
		Content: []MCPContent{
			{Type: "text", Text: string(data)},
		},
	}
}

// handleCheckLoginStatus 处理检查登录状态
func (s *AppServer) handleCheckLoginStatus(ctx context.Context) *MCPToolResult {
	result, err := s.twitterService.CheckLoginStatus(ctx)
	if err != nil {
		return &MCPToolResult{
			IsError: true,
			Content: []MCPContent{
				{Type: "text", Text: fmt.Sprintf("检查登录状态失败: %v", err)},
			},
		}
	}

	var text string
	if result.IsLoggedIn {
		text = fmt.Sprintf("已登录\n用户名: %s\n用户ID: %s", result.Username, result.UserID)
	} else {
		text = "未登录，请使用 open_login_browser 工具登录"
	}

	return &MCPToolResult{
		Content: []MCPContent{
			{Type: "text", Text: text},
		},
	}
}

// handleGetTimeline 处理获取时间线
func (s *AppServer) handleGetTimeline(ctx context.Context, count int) *MCPToolResult {
	result, err := s.twitterService.GetTimeline(ctx, count)
	if err != nil {
		return &MCPToolResult{
			IsError: true,
			Content: []MCPContent{
				{Type: "text", Text: fmt.Sprintf("获取时间线失败: %v", err)},
			},
		}
	}

	data, _ := json.MarshalIndent(result, "", "  ")
	return &MCPToolResult{
		Content: []MCPContent{
			{Type: "text", Text: string(data)},
		},
	}
}

// handleSearchTweets 处理搜索推文
func (s *AppServer) handleSearchTweets(ctx context.Context, query string, count int) *MCPToolResult {
	if query == "" {
		return &MCPToolResult{
			IsError: true,
			Content: []MCPContent{
				{Type: "text", Text: "搜索关键词不能为空"},
			},
		}
	}

	result, err := s.twitterService.SearchTweets(ctx, query, count)
	if err != nil {
		return &MCPToolResult{
			IsError: true,
			Content: []MCPContent{
				{Type: "text", Text: fmt.Sprintf("搜索推文失败: %v", err)},
			},
		}
	}

	data, _ := json.MarshalIndent(result, "", "  ")
	return &MCPToolResult{
		Content: []MCPContent{
			{Type: "text", Text: string(data)},
		},
	}
}

// handleSetCookies 处理设置 cookies
func (s *AppServer) handleSetCookies(ctx context.Context, cookiesJSON string) *MCPToolResult {
	if cookiesJSON == "" {
		return &MCPToolResult{
			IsError: true,
			Content: []MCPContent{
				{Type: "text", Text: "cookies 不能为空"},
			},
		}
	}

	err := s.twitterService.SetCookies(ctx, cookiesJSON)
	if err != nil {
		return &MCPToolResult{
			IsError: true,
			Content: []MCPContent{
				{Type: "text", Text: fmt.Sprintf("设置 cookies 失败: %v", err)},
			},
		}
	}

	return &MCPToolResult{
		Content: []MCPContent{
			{Type: "text", Text: "cookies 设置成功！现在可以使用其他工具了。"},
		},
	}
}
