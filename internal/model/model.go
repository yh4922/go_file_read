// Package model defines the data structures shared across the service.
package model

import "time"

// LinkKind enumerates the preview kinds a link can resolve to.
type LinkKind string

const (
	KindMarkdown LinkKind = "markdown"
	KindHTML     LinkKind = "html"
	KindCode     LinkKind = "code"
	KindDownload LinkKind = "download"
)

// Link is one preview/download link row.
type Link struct {
	ID         string    `json:"id"`
	Kind       LinkKind  `json:"kind"`
	FilePath   string    `json:"file_path"`
	Language   string    `json:"language,omitempty"` // detected code language for KindCode
	ExpiresAt  int64     `json:"expires_at"`          // unix seconds; 0 = never
	CreatedAt  time.Time `json:"created_at"`
	CreatedBy  string    `json:"created_by"`
	Hits       int64     `json:"hits"`
}

// Expired reports whether the link is past its expiry. A link whose expires_at
// equals the current second is already considered expired (>=, not >), so a
// revoke that sets expires_at = now takes effect immediately rather than one
// second later.
func (l Link) Expired(now time.Time) bool {
	return l.ExpiresAt != 0 && now.Unix() >= l.ExpiresAt
}

// ProxyStatus is the lifecycle state of a frp proxy.
type ProxyStatus string

const (
	ProxyActive  ProxyStatus = "active"
	ProxyStopped ProxyStatus = "stopped"
)

// Proxy is one frp http proxy row.
type Proxy struct {
	Name       string      `json:"name"`
	LocalIP    string      `json:"local_ip"`
	LocalPort  int         `json:"local_port"`
	Subdomain  string      `json:"subdomain"`
	TargetURL  string      `json:"target_url,omitempty"`
	Status     ProxyStatus `json:"status"`
	CreatedAt  time.Time   `json:"created_at"`
}

// CreateLinkRequest is the body of POST /api/links.
type CreateLinkRequest struct {
	Path       string    `json:"path"`
	Alias      string    `json:"alias,omitempty"`
	ExpireDays *int      `json:"expire_days,omitempty"` // nil = default
	Kind       *LinkKind `json:"kind,omitempty"`         // nil = auto-detect
}

// CreateLinkResponse is returned by POST /api/links.
type CreateLinkResponse struct {
	ID        string `json:"id"`
	URL       string `json:"url"`
	RawURL    string `json:"raw_url"`
	Kind      string `json:"kind"`
	ExpiresAt int64  `json:"expires_at"`
}

// CreateProxyRequest is the body of POST /api/proxies.
type CreateProxyRequest struct {
	Name      string `json:"name"`
	Subdomain string `json:"subdomain,omitempty"`
	Target    string `json:"target,omitempty"`     // "http(s)://host:port" or "host:port"
	LocalIP   string `json:"local_ip,omitempty"`   // used when Target empty
	LocalPort int    `json:"local_port,omitempty"` // used when Target empty
}

// CreateProxyResponse is returned by POST /api/proxies.
type CreateProxyResponse struct {
	Name      string `json:"name"`
	Subdomain string `json:"subdomain"`
	URL       string `json:"url"`
}
