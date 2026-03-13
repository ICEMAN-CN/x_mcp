package twitter

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/go-rod/rod"
	"github.com/sirupsen/logrus"
)

// TimelineAction 时间线操作
type TimelineAction struct {
	page *rod.Page
}

// NewTimeline 创建时间线操作实例
func NewTimeline(page *rod.Page) *TimelineAction {
	return &TimelineAction{page: page}
}

// GetTimeline 获取首页时间线推文
func (t *TimelineAction) GetTimeline(ctx context.Context, count int) (*TimelineResponse, error) {
	pp := t.page.Context(ctx)

	// 导航到首页
	pp.MustNavigate("https://x.com/home").MustWaitLoad()
	time.Sleep(3 * time.Second)

	// 解析推文
	tweets := make([]Tweet, 0)
	seenIDs := make(map[string]bool)

	for len(tweets) < count {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		default:
		}

		// 获取所有推文元素
		articles, err := pp.Elements(`article[data-testid="tweet"]`)
		if err != nil {
			logrus.Warnf("failed to get tweet articles: %v", err)
			break
		}

		for _, article := range articles {
			if len(tweets) >= count {
				break
			}

			tweet := t.parseTweet(article)
			if tweet.ID != "" && !seenIDs[tweet.ID] {
				seenIDs[tweet.ID] = true
				tweets = append(tweets, tweet)
			}
		}

		// 如果还没有足够的推文，滚动加载更多
		if len(tweets) < count {
			// 滚动到页面底部
			pp.MustEval(`() => window.scrollBy(0, window.innerHeight * 2)`)
			time.Sleep(2 * time.Second)
		}
	}

	return &TimelineResponse{
		Tweets: tweets,
		Count:  len(tweets),
	}, nil
}

// parseTweet 解析单个推文元素
func (t *TimelineAction) parseTweet(article *rod.Element) Tweet {
	tweet := Tweet{}

	// 获取推文链接和ID
	if link, err := article.Element(`a[href*="/status/"]`); err == nil {
		if href, err := link.Attribute("href"); err == nil && href != nil {
			tweet.URL = "https://x.com" + *href
			// 从 URL 提取 ID: /username/status/123456789
			parts := strings.Split(*href, "/")
			for i, p := range parts {
				if p == "status" && i+1 < len(parts) {
					tweet.ID = parts[i+1]
					break
				}
			}
		}
	}

	// 获取推文文本
	if textEl, err := article.Element(`div[data-testid="tweetText"]`); err == nil {
		if text, err := textEl.Text(); err == nil {
			tweet.Text = text
		}
	}

	// 获取作者信息
	// 作者名在 div[data-testid="User-Name"] 中
	if userEl, err := article.Element(`div[data-testid="User-Name"]`); err == nil {
		// 作者昵称
		if nameSpan, err := userEl.Element(`span`); err == nil {
			if name, err := nameSpan.Text(); err == nil {
				tweet.AuthorName = name
			}
		}
		// 作者 handle (@username)
		if handleSpan, err := userEl.Element(`a[href^="/"] span`); err == nil {
			if handle, err := handleSpan.Text(); err == nil {
				// 移除 @ 符号
				tweet.AuthorHandle = strings.TrimPrefix(handle, "@")
				tweet.AuthorID = strings.TrimPrefix(handle, "@")
			}
		}
	}

	// 获取互动数据
	// 点赞数
	if likeBtn, err := article.Element(`[data-testid="like"]`); err == nil {
		tweet.LikeCount = t.parseCountFromButton(likeBtn)
	}
	// 转发数
	if retweetBtn, err := article.Element(`[data-testid="retweet"]`); err == nil {
		tweet.RetweetCount = t.parseCountFromButton(retweetBtn)
	}
	// 回复数
	if replyBtn, err := article.Element(`[data-testid="reply"]`); err == nil {
		tweet.ReplyCount = t.parseCountFromButton(replyBtn)
	}
	// 浏览量（如果有）
	if viewCount, err := article.Element(`[data-testid="views"] span`); err == nil {
		if text, err := viewCount.Text(); err == nil {
			tweet.ViewCount = t.parseCount(text)
		}
	}

	// 检查是否是转发
	if _, err := article.Element(`[data-testid="socialContext"]`); err == nil {
		tweet.IsRetweet = true
	}

	// 获取媒体URLs（图片）
	if mediaEls, err := article.Elements(`[data-testid="tweetPhoto"] img`); err == nil {
		for _, mediaEl := range mediaEls {
			if src, err := mediaEl.Attribute("src"); err == nil && src != nil {
				tweet.MediaURLs = append(tweet.MediaURLs, *src)
			}
		}
	}

	return tweet
}

// parseCountFromButton 从按钮元素解析数量
func (t *TimelineAction) parseCountFromButton(btn *rod.Element) int {
	// aria-label 通常包含数量，格式如 "123 likes"
	if ariaLabel, err := btn.Attribute("aria-label"); err == nil && ariaLabel != nil {
		return t.parseCount(*ariaLabel)
	}
	return 0
}

// parseCount 从文本解析数量
func (t *TimelineAction) parseCount(text string) int {
	// 处理简写格式：1K, 2.5K, 1M 等
	text = strings.ToLower(strings.TrimSpace(text))

	// 提取数字部分
	var numStr string
	for _, c := range text {
		if (c >= '0' && c <= '9') || c == '.' || c == 'k' || c == 'm' || c == 'b' {
			numStr += string(c)
		} else if c == ' ' && numStr != "" {
			break
		}
	}

	if numStr == "" {
		return 0
	}

	// 解析简写
	var multiplier float64 = 1
	if strings.HasSuffix(numStr, "k") {
		multiplier = 1000
		numStr = strings.TrimSuffix(numStr, "k")
	} else if strings.HasSuffix(numStr, "m") {
		multiplier = 1000000
		numStr = strings.TrimSuffix(numStr, "m")
	} else if strings.HasSuffix(numStr, "b") {
		multiplier = 1000000000
		numStr = strings.TrimSuffix(numStr, "b")
	}

	var num float64
	fmt.Sscanf(numStr, "%f", &num)
	return int(num * multiplier)
}
