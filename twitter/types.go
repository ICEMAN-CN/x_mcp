package twitter

import "time"

// Tweet 表示一条推文
type Tweet struct {
	ID           string    `json:"id"`
	Text         string    `json:"text"`
	AuthorName   string    `json:"author_name"`
	AuthorID     string    `json:"author_id,omitempty"`
	AuthorHandle string    `json:"author_handle,omitempty"`
	CreatedAt    time.Time `json:"created_at,omitempty"`
	LikeCount    int       `json:"like_count,omitempty"`
	RetweetCount int       `json:"retweet_count,omitempty"`
	ReplyCount   int       `json:"reply_count,omitempty"`
	ViewCount    int       `json:"view_count,omitempty"`
	URL          string    `json:"url"`
	IsRetweet    bool      `json:"is_retweet,omitempty"`
	IsReply      bool      `json:"is_reply,omitempty"`
	MediaURLs    []string  `json:"media_urls,omitempty"`
}

// TimelineResponse 时间线响应
type TimelineResponse struct {
	Tweets []Tweet `json:"tweets"`
	Count  int     `json:"count"`
}

// SearchResponse 搜索响应
type SearchResponse struct {
	Tweets []Tweet `json:"tweets"`
	Count  int     `json:"count"`
	Query  string  `json:"query"`
}

// LoginStatusResponse 登录状态响应
type LoginStatusResponse struct {
	IsLoggedIn bool   `json:"is_logged_in"`
	Username   string `json:"username,omitempty"`
	UserID     string `json:"user_id,omitempty"`
}

// UserProfile 用户资料
type UserProfile struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Handle      string `json:"handle"`
	Description string `json:"description,omitempty"`
	AvatarURL   string `json:"avatar_url,omitempty"`
	Followers   int    `json:"followers,omitempty"`
	Following   int    `json:"following,omitempty"`
}
