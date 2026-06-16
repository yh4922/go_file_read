// types.go — 大量类型定义，用于测试 Monaco 长代码滚动。
// 本文件无实际逻辑，仅为触发编辑器内部滚动条而构造。

package models

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

// ============================================================
// 用户与权限
// ============================================================

// User 表示系统中的一个用户账户。
type User struct {
	ID            int64       `json:"id" db:"id"`
	Username      string      `json:"username" db:"username"`
	Email         string      `json:"email" db:"email"`
	PasswordHash  string      `json:"-" db:"password_hash"`
	DisplayName   string      `json:"display_name" db:"display_name"`
	AvatarURL     string      `json:"avatar_url,omitempty" db:"avatar_url"`
	Bio           string      `json:"bio,omitempty" db:"bio"`
	Role          Role        `json:"role" db:"role"`
	Status        UserStatus  `json:"status" db:"status"`
	EmailVerified bool        `json:"email_verified" db:"email_verified"`
	CreatedAt     time.Time   `json:"created_at" db:"created_at"`
	UpdatedAt     time.Time   `json:"updated_at" db:"updated_at"`
	LastLoginAt   *time.Time  `json:"last_login_at,omitempty" db:"last_login_at"`
	Settings      UserSettings `json:"settings,omitempty" db:"-"`
	Metadata      Metadata    `json:"metadata,omitempty" db:"metadata"`
}

// Role 是用户的角色枚举。
type Role string

const (
	RoleGuest  Role = "guest"
	RoleMember Role = "member"
	RoleEditor Role = "editor"
	RoleAdmin  Role = "admin"
	RoleOwner  Role = "owner"
)

// UserStatus 表示账户的当前状态。
type UserStatus string

const (
	StatusActive    UserStatus = "active"
	StatusInactive  UserStatus = "inactive"
	StatusSuspended UserStatus = "suspended"
	StatusBanned    UserStatus = "banned"
	StatusPending   UserStatus = "pending"
)

// UserSettings 存储用户的个性化偏好。
type UserSettings struct {
	Theme           string `json:"theme"`
	Language        string `json:"language"`
	Timezone        string `json:"timezone"`
	DateFormat      string `json:"date_format"`
	EmailDigest     bool   `json:"email_digest"`
	Notifications   NotificationPrefs `json:"notifications"`
	Privacy         PrivacyPrefs      `json:"privacy"`
}

// NotificationPrefs 控制各类通知的开关。
type NotificationPrefs struct {
	EmailOnMention   bool `json:"email_on_mention"`
	EmailOnReply     bool `json:"email_on_reply"`
	EmailOnFollow    bool `json:"email_on_follow"`
	PushOnMessage    bool `json:"push_on_message"`
	PushOnMention    bool `json:"push_on_mention"`
	DigestFrequency  string `json:"digest_frequency"`
}

// PrivacyPrefs 控制个人信息的可见性。
type PrivacyPrefs struct {
	ProfilePublic   bool `json:"profile_public"`
	EmailPublic     bool `json:"email_public"`
	ActivityPublic  bool `json:"activity_public"`
	Searchable      bool `json:"searchable"`
}

// Metadata 是一个自由格式的键值存储，用于附加任意元数据。
type Metadata map[string]any

// ============================================================
// 内容与帖子
// ============================================================

// Post 是用户发布的一篇文章或动态。
type Post struct {
	ID          int64         `json:"id" db:"id"`
	AuthorID    int64         `json:"author_id" db:"author_id"`
	Author      *User         `json:"author,omitempty" db:"-"`
	Title       string        `json:"title" db:"title"`
	Slug        string        `json:"slug" db:"slug"`
	Excerpt     string        `json:"excerpt,omitempty" db:"excerpt"`
	Body        string        `json:"body" db:"body"`
	BodyFormat  BodyFormat    `json:"body_format" db:"body_format"`
	Status      PostStatus    `json:"status" db:"status"`
	Visibility  Visibility    `json:"visibility" db:"visibility"`
	Tags        []string      `json:"tags,omitempty" db:"-"`
	CategoryID  *int64        `json:"category_id,omitempty" db:"category_id"`
	PublishedAt *time.Time    `json:"published_at,omitempty" db:"published_at"`
	CreatedAt   time.Time     `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time     `json:"updated_at" db:"updated_at"`
	Stats       PostStats     `json:"stats,omitempty" db:"-"`
	Attachments []Attachment  `json:"attachments,omitempty" db:"-"`
}

// BodyFormat 描述帖子正文的标记格式。
type BodyFormat string

const (
	FormatPlain    BodyFormat = "plain"
	FormatMarkdown BodyFormat = "markdown"
	FormatHTML     BodyFormat = "html"
	FormatRST      BodyFormat = "rst"
)

// PostStatus 表示帖子在发布流程中的状态。
type PostStatus string

const (
	PostDraft     PostStatus = "draft"
	PostReview    PostStatus = "review"
	PostScheduled PostStatus = "scheduled"
	PostPublished PostStatus = "published"
	PostArchived  PostStatus = "archived"
	PostTrash     PostStatus = "trash"
)

// Visibility 控制谁可以看到这篇帖子。
type Visibility string

const (
	VisPublic   Visibility = "public"
	VisUnlisted Visibility = "unlisted"
	VisPrivate  Visibility = "private"
	VisDirect   Visibility = "direct"
)

// PostStats 缓存帖子的互动计数。
type PostStats struct {
	Views       int64 `json:"views"`
	Likes       int64 `json:"likes"`
	Comments    int64 `json:"comments"`
	Shares      int64 `json:"shares"`
	Bookmarks   int64 `json:"bookmarks"`
}

// Attachment 是附加到帖子的文件。
type Attachment struct {
	ID        int64  `json:"id"`
	PostID    int64  `json:"post_id"`
	Filename  string `json:"filename"`
	URL       string `json:"url"`
	MimeType  string `json:"mime_type"`
	Size      int64  `json:"size"`
	Width     int    `json:"width,omitempty"`
	Height    int    `json:"height,omitempty"`
	AltText   string `json:"alt_text,omitempty"`
	CreatedAt time.Time `json:"created_at"`
}

// ============================================================
// 评论
// ============================================================

// Comment 是对帖子的回复。
type Comment struct {
	ID        int64     `json:"id"`
	PostID    int64     `json:"post_id"`
	AuthorID  int64     `json:"author_id"`
	Author    *User     `json:"author,omitempty"`
	ParentID  *int64    `json:"parent_id,omitempty"`
	Body      string    `json:"body"`
	Status    string    `json:"status"`
	Likes     int64     `json:"likes"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
	Replies   []Comment `json:"replies,omitempty"`
}

// ============================================================
// 分类与标签
// ============================================================

// Category 是帖子的分类节点，支持树形结构。
type Category struct {
	ID          int64   `json:"id"`
	Name        string  `json:"name"`
	Slug        string  `json:"slug"`
	Description string  `json:"description,omitempty"`
	ParentID    *int64  `json:"parent_id,omitempty"`
	PostCount   int64   `json:"post_count"`
	Order       int     `json:"order"`
	Children    []Category `json:"children,omitempty"`
}

// Tag 是一个简单的标签。
type Tag struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	Slug      string    `json:"slug"`
	PostCount int64     `json:"post_count"`
	CreatedAt time.Time `json:"created_at"`
}

// ============================================================
// 仓库接口
// ============================================================

// UserRepository 定义用户数据的持久化操作。
type UserRepository interface {
	GetByID(ctx context.Context, id int64) (*User, error)
	GetByEmail(ctx context.Context, email string) (*User, error)
	GetByUsername(ctx context.Context, username string) (*User, error)
	List(ctx context.Context, filter UserFilter) ([]*User, int64, error)
	Create(ctx context.Context, u *User) error
	Update(ctx context.Context, u *User) error
	Delete(ctx context.Context, id int64) error
	UpdateSettings(ctx context.Context, id int64, s UserSettings) error
	UpdatePassword(ctx context.Context, id int64, passwordHash string) error
	VerifyEmail(ctx context.Context, id int64) error
}

// UserFilter 是用户查询的过滤条件。
type UserFilter struct {
	Role     Role        `json:"role,omitempty"`
	Status   UserStatus  `json:"status,omitempty"`
	Search   string      `json:"search,omitempty"`
	OrderBy  string      `json:"order_by,omitempty"`
	Order    string      `json:"order,omitempty"`
	Page     int         `json:"page"`
	PageSize int         `json:"page_size"`
}

// PostRepository 定义帖子数据的持久化操作。
type PostRepository interface {
	GetByID(ctx context.Context, id int64) (*Post, error)
	GetBySlug(ctx context.Context, slug string) (*Post, error)
	List(ctx context.Context, filter PostFilter) ([]*Post, int64, error)
	ListByAuthor(ctx context.Context, authorID int64, filter PostFilter) ([]*Post, int64, error)
	ListByCategory(ctx context.Context, categoryID int64, filter PostFilter) ([]*Post, int64, error)
	ListByTag(ctx context.Context, tag string, filter PostFilter) ([]*Post, int64, error)
	Create(ctx context.Context, p *Post) error
	Update(ctx context.Context, p *Post) error
	Delete(ctx context.Context, id int64) error
	Publish(ctx context.Context, id int64, at time.Time) error
	Archive(ctx context.Context, id int64) error
	IncrementViews(ctx context.Context, id int64) error
}

// PostFilter 是帖子查询的过滤条件。
type PostFilter struct {
	Status     []PostStatus `json:"status,omitempty"`
	Visibility []Visibility `json:"visibility,omitempty"`
	AuthorID   *int64       `json:"author_id,omitempty"`
	CategoryID *int64       `json:"category_id,omitempty"`
	Tags       []string     `json:"tags,omitempty"`
	Search     string       `json:"search,omitempty"`
	FromDate   *time.Time   `json:"from_date,omitempty"`
	ToDate     *time.Time   `json:"to_date,omitempty"`
	OrderBy    string       `json:"order_by,omitempty"`
	Order      string       `json:"order,omitempty"`
	Page       int          `json:"page"`
	PageSize   int          `json:"page_size"`
}

// CommentRepository 定义评论数据的持久化操作。
type CommentRepository interface {
	GetByID(ctx context.Context, id int64) (*Comment, error)
	ListByPost(ctx context.Context, postID int64) ([]*Comment, error)
	ListReplies(ctx context.Context, parentID int64) ([]*Comment, error)
	Create(ctx context.Context, c *Comment) error
	Update(ctx context.Context, c *Comment) error
	Delete(ctx context.Context, id int64) error
}

// ============================================================
// 服务层错误
// ============================================================

var (
	ErrNotFound         = errors.New("models: resource not found")
	ErrAlreadyExists    = errors.New("models: resource already exists")
	ErrPermissionDenied = errors.New("models: permission denied")
	ErrValidation       = errors.New("models: validation failed")
	ErrConflict         = errors.New("models: conflict")
	ErrUnauthorized     = errors.New("models: unauthorized")
	ErrRateLimited      = errors.New("models: rate limited")
	ErrInternal         = errors.New("models: internal error")
)

// ============================================================
// 辅助函数
// ============================================================

// ValidateEmail 检查邮箱格式是否合法。
func ValidateEmail(email string) bool {
	if email == "" {
		return false
	}
	pattern := `^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`
	matched, _ := regexp.MatchString(pattern, email)
	return matched
}

// ValidateUsername 检查用户名是否符合规则（3-32 位字母数字下划线）。
func ValidateUsername(username string) bool {
	if len(username) < 3 || len(username) > 32 {
		return false
	}
	for _, r := range username {
		isAlpha := (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z')
		isDigit := r >= '0' && r <= '9'
		isUnderscore := r == '_'
		if !isAlpha && !isDigit && !isUnderscore {
			return false
		}
	}
	return true
}

// Slugify 把任意字符串转成 URL 安全的 slug。
func Slugify(s string) string {
	s = strings.ToLower(s)
	s = strings.TrimSpace(s)
	var b strings.Builder
	for _, r := range s {
		switch {
		case r >= 'a' && r <= 'z':
			b.WriteRune(r)
		case r >= '0' && r <= '9':
			b.WriteRune(r)
		case r == ' ' || r == '-' || r == '_':
			b.WriteRune('-')
		}
	}
	s = b.String()
	s = strings.Trim(s, "-")
	for strings.Contains(s, "--") {
		s = strings.ReplaceAll(s, "--", "-")
	}
	return s
}

// FormatNumber 把整数格式化为带千位分隔符的字符串。
func FormatNumber(n int64) string {
	s := strconv.FormatInt(n, 10)
	if len(s) <= 3 {
		return s
	}
	var b strings.Builder
	pre := len(s) % 3
	if pre > 0 {
		b.WriteString(s[:pre])
		if len(s) > pre {
			b.WriteByte(',')
		}
	}
	for i := pre; i < len(s); i += 3 {
		b.WriteString(s[i : i+3])
		if i+3 < len(s) {
			b.WriteByte(',')
		}
	}
	return b.String()
}

// Paginate 计算分页的 offset 和 limit。
func Paginate(page, size int) (offset, limit int) {
	if page < 1 {
		page = 1
	}
	if size < 1 || size > 100 {
		size = 20
	}
	offset = (page - 1) * size
	limit = size
	return
}

// SortPosts 按指定字段对帖子切片排序。
func SortPosts(posts []*Post, orderBy, order string) {
	asc := strings.EqualFold(order, "asc")
	less := func(i, j int) bool {
		a, b := posts[i], posts[j]
		switch orderBy {
		case "title":
			if asc { return a.Title < b.Title }
			return a.Title > b.Title
		case "views":
			if asc { return a.Stats.Views < b.Stats.Views }
			return a.Stats.Views > b.Stats.Views
		case "likes":
			if asc { return a.Stats.Likes < b.Stats.Likes }
			return a.Stats.Likes > b.Stats.Likes
		default:
			if asc { return a.CreatedAt.Before(b.CreatedAt) }
			return a.CreatedAt.After(b.CreatedAt)
		}
	}
	sort.Slice(posts, less)
}

// ToJSON 把任意值序列化为 JSON 字节切片。
func ToJSON(v any) ([]byte, error) {
	return json.Marshal(v)
}

// FromJSON 把 JSON 字节切片反序列化到目标。
func FromJSON(data []byte, v any) error {
	return json.Unmarshal(data, v)
}

// SafeClose 安全关闭 io.Closer，忽略已关闭错误。
func SafeClose(c io.Closer) {
	if c != nil {
		_ = c.Close()
	}
}

// MustOpenFile 打开文件，失败时 panic（仅用于初始化）。
func MustOpenFile(path string) *os.File {
	f, err := os.Open(path)
	if err != nil {
		panic(fmt.Sprintf("cannot open %s: %v", path, err))
	}
	return f
}

// AbsPath 返回规范化的绝对路径。
func AbsPath(path string) string {
	abs, err := filepath.Abs(path)
	if err != nil {
		return path
	}
	return filepath.Clean(abs)
}

// ParseURL 解析 URL 并返回其各部分。
func ParseURL(rawURL string) (*url.URL, error) {
	return url.Parse(rawURL)
}

// HTTPGet 执行一个简单的 GET 请求并返回响应体。
func HTTPGet(ctx context.Context, target string) ([]byte, int, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
	if err != nil {
		return nil, 0, err
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, 0, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, resp.StatusCode, err
	}
	return body, resp.StatusCode, nil
}

// SQLExec 是 sql.DB.Exec 的薄封装，用于简化调用。
func SQLExec(db *sql.DB, query string, args ...any) (sql.Result, error) {
	return db.Exec(query, args...)
}

// OnceGuard 用 sync.Once 实现的一次性初始化守卫。
type OnceGuard struct {
	once sync.Once
	done bool
}

// Do 执行 f 恰好一次。
func (g *OnceGuard) Do(f func()) {
	g.once.Do(func() {
		f()
		g.done = true
	})
}

// IsDone 报告 Do 是否已被调用过。
func (g *OnceGuard) IsDone() bool {
	return g.done
}
