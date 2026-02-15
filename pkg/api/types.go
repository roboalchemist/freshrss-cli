package api

// SubscriptionList is the response from /subscription/list.
type SubscriptionList struct {
	Subscriptions []Subscription `json:"subscriptions"`
}

// Subscription represents a single feed subscription.
type Subscription struct {
	ID         string     `json:"id"`
	Title      string     `json:"title"`
	Categories []Category `json:"categories"`
	URL        string     `json:"url"`
	HTMLURL    string     `json:"htmlUrl"`
	IconURL    string     `json:"iconUrl"`
}

// Category represents a feed category/label.
type Category struct {
	ID    string `json:"id"`
	Label string `json:"label"`
}

// TagList is the response from /tag/list.
type TagList struct {
	Tags []Tag `json:"tags"`
}

// Tag represents a tag/label/category.
type Tag struct {
	ID   string `json:"id"`
	Type string `json:"type,omitempty"`
}

// StreamContents is the response from /stream/contents.
type StreamContents struct {
	Direction    string `json:"direction"`
	ID           string `json:"id"`
	Title        string `json:"title"`
	Continuation string `json:"continuation,omitempty"`
	Items        []Item `json:"items"`
}

// Item represents a single article/entry.
type Item struct {
	ID            string   `json:"id"`
	CrawlTimeMsec string   `json:"crawlTimeMsec"`
	TimestampUsec string   `json:"timestampUsec"`
	Published     int64    `json:"published"`
	Title         string   `json:"title"`
	Summary       *Content `json:"summary,omitempty"`
	Canonical     []Link   `json:"canonical,omitempty"`
	Alternate     []Link   `json:"alternate,omitempty"`
	Categories    []string `json:"categories"`
	Origin        *Origin  `json:"origin,omitempty"`
	Author        string   `json:"author"`
}

// Content holds article content.
type Content struct {
	Direction string `json:"direction"`
	Content   string `json:"content"`
}

// Link holds a URL and type.
type Link struct {
	Href string `json:"href"`
	Type string `json:"type,omitempty"`
}

// Origin represents the feed an article came from.
type Origin struct {
	StreamID string `json:"streamId"`
	Title    string `json:"title"`
	HTMLURL  string `json:"htmlUrl"`
}

// UnreadCount is the response from /unread-count.
type UnreadCount struct {
	Max          int          `json:"max"`
	UnreadCounts []UnreadFeed `json:"unreadcounts"`
}

// UnreadFeed holds unread count for a single feed.
type UnreadFeed struct {
	ID             string `json:"id"`
	Count          int    `json:"count"`
	NewestItemMsec string `json:"newestItemTimestampUsec"`
}

// SearchResult is the response from /search/items.
type SearchResult struct {
	Items []Item `json:"items"`
}
