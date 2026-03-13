package twitter

import (
	"context"
	"fmt"
	"net/url"
	"time"

	"github.com/go-rod/rod"
	"github.com/sirupsen/logrus"
)

// SearchAction 搜索操作
type SearchAction struct {
	page *rod.Page
}

// NewSearch 创建搜索操作实例
func NewSearch(page *rod.Page) *SearchAction {
	return &SearchAction{page: page}
}

// Search 搜索推文
func (s *SearchAction) Search(ctx context.Context, query string, count int) (*SearchResponse, error) {
	pp := s.page.Context(ctx)

	// 构建搜索 URL
	// https://x.com/search?q={keyword}&src=typed_query
	searchURL := fmt.Sprintf("https://x.com/search?q=%s&src=typed_query", url.QueryEscape(query))
	pp.MustNavigate(searchURL).MustWaitLoad()
	time.Sleep(3 * time.Second)

	// 解析推文
	tweets := make([]Tweet, 0)
	seenIDs := make(map[string]bool)
	timelineAction := &TimelineAction{page: s.page}

	scrollCount := 0
	maxScrolls := 10 // 最多滚动10次

	for len(tweets) < count && scrollCount < maxScrolls {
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

			tweet := timelineAction.parseTweet(article)
			if tweet.ID != "" && !seenIDs[tweet.ID] {
				seenIDs[tweet.ID] = true
				tweets = append(tweets, tweet)
			}
		}

		// 如果还没有足够的推文，滚动加载更多
		if len(tweets) < count {
			pp.MustEval(`() => window.scrollBy(0, window.innerHeight * 2)`)
			time.Sleep(2 * time.Second)
			scrollCount++
		}
	}

	return &SearchResponse{
		Tweets: tweets,
		Count:  len(tweets),
		Query:  query,
	}, nil
}

// SearchLatest 搜索最新推文
func (s *SearchAction) SearchLatest(ctx context.Context, query string, count int) (*SearchResponse, error) {
	pp := s.page.Context(ctx)

	// 构建搜索 URL - 最新标签
	searchURL := fmt.Sprintf("https://x.com/search?q=%s&src=typed_query&f=live", url.QueryEscape(query))
	pp.MustNavigate(searchURL).MustWaitLoad()
	time.Sleep(3 * time.Second)

	// 解析推文（同 Search 方法）
	tweets := make([]Tweet, 0)
	seenIDs := make(map[string]bool)
	timelineAction := &TimelineAction{page: s.page}

	scrollCount := 0
	maxScrolls := 10

	for len(tweets) < count && scrollCount < maxScrolls {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		default:
		}

		articles, err := pp.Elements(`article[data-testid="tweet"]`)
		if err != nil {
			logrus.Warnf("failed to get tweet articles: %v", err)
			break
		}

		for _, article := range articles {
			if len(tweets) >= count {
				break
			}

			tweet := timelineAction.parseTweet(article)
			if tweet.ID != "" && !seenIDs[tweet.ID] {
				seenIDs[tweet.ID] = true
				tweets = append(tweets, tweet)
			}
		}

		if len(tweets) < count {
			pp.MustEval(`() => window.scrollBy(0, window.innerHeight * 2)`)
			time.Sleep(2 * time.Second)
			scrollCount++
		}
	}

	return &SearchResponse{
		Tweets: tweets,
		Count:  len(tweets),
		Query:  query,
	}, nil
}
