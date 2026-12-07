// Package lemlist is a lemlist API client for Laravel for Go: team, campaigns and stats, leads,
// unsubscribes, activities and webhooks.
package lemlist

import (
	"cmp"
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	laravel "go.laravel.com"
	"go.laravel.com/httpclient"
)

// Config is the client config, read from LEMLIST_* env vars.
type Config struct {
	// APIKey (LEMLIST_API_KEY) is sent as the basic-auth password (empty user).
	APIKey string
	// BaseURL (LEMLIST_BASE_URL), default https://api.lemlist.com/api.
	BaseURL string
}

// DefaultConfig is the config without env vars.
func DefaultConfig() Config { return Config{BaseURL: "https://api.lemlist.com/api"} }

// APIError is a call lemlist refused: its message, error or first error title, the HTTP status
// and the whole body.
type APIError struct {
	Status  int
	Message string
	Body    any
}

func (e *APIError) Error() string { return e.Message }

// Client is the package and the client.
type Client struct {
	configure []func(cfg *Config)
	config    Config
}

// New returns the package. configure runs after the env vars.
func New(configure ...func(cfg *Config)) *Client {
	c := &Client{configure: configure, config: DefaultConfig()}
	for _, f := range configure {
		f(&c.config)
	}
	return c
}

// WithConfig returns a client for cfg, without the package's env reading.
func WithConfig(cfg Config) *Client { return &Client{config: cfg} }

// Register reads LEMLIST_* and installs the client.
func (c *Client) Register(app *laravel.Registrar) error {
	env := app.Env()
	cfg := DefaultConfig()
	cfg.APIKey = env.String("LEMLIST_API_KEY", "")
	cfg.BaseURL = cmp.Or(env.String("LEMLIST_BASE_URL", ""), cfg.BaseURL)
	for _, f := range c.configure {
		f(&cfg)
	}
	c.config = cfg
	app.Services(c)
	return nil
}

// From resolves the registered client.
func From(ctx context.Context) *Client { return laravel.ServicesOf[*Client](ctx) }

// encode is PHP rawurlencode: everything but A-Z a-z 0-9 - _ . ~.
func encode(value string) string {
	var b strings.Builder
	for _, c := range []byte(value) {
		if c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || strings.IndexByte("-_.~", c) >= 0 {
			b.WriteByte(c)
		} else {
			fmt.Fprintf(&b, "%%%02X", c)
		}
	}
	return b.String()
}

func str(data map[string]any, key string) string {
	s, _ := data[key].(string)
	return s
}

// Send is any call: query may be nil, body is sent as JSON when not nil. The result is the decoded
// JSON (an object, an array, ...).
func (c *Client) Send(ctx context.Context, method, path string, query url.Values, body any) (any, error) {
	req := httpclient.BaseURL(strings.TrimRight(c.config.BaseURL, "/")).BasicAuth("", c.config.APIKey).AcceptJSON()
	if len(query) > 0 {
		req = req.Query(query)
	}
	if body != nil {
		req = req.JSON(body)
	}
	res, err := req.Send(ctx, method, path)
	if err != nil {
		return nil, err
	}
	data, _ := res.JSON[any]()
	if res.Failed() {
		obj, _ := data.(map[string]any)
		message := cmp.Or(str(obj, "message"), str(obj, "error"))
		if errs, ok := obj["errors"].([]any); ok && message == "" && len(errs) > 0 {
			first, _ := errs[0].(map[string]any)
			message = str(first, "title")
		}
		message = cmp.Or(message, fmt.Sprintf("Lemlist API error (HTTP %d).", res.Status))
		return nil, &APIError{Status: res.Status, Message: message, Body: data}
	}
	return data, nil
}

func (c *Client) object(ctx context.Context, method, path string, query url.Values, body any) (map[string]any, error) {
	data, err := c.Send(ctx, method, path, query, body)
	obj, _ := data.(map[string]any)
	return obj, err
}

func (c *Client) list(ctx context.Context, path string, query url.Values) ([]map[string]any, error) {
	data, err := c.Send(ctx, http.MethodGet, path, query, nil)
	items, _ := data.([]any)
	rows := []map[string]any{}
	for _, item := range items {
		if row, ok := item.(map[string]any); ok {
			rows = append(rows, row)
		}
	}
	return rows, err
}

// Page is paging; zero fields aren't sent.
type Page struct {
	Offset, Limit int
}

func (p Page) query(q url.Values) url.Values {
	if q == nil {
		q = url.Values{}
	}
	if p.Offset > 0 {
		q.Set("offset", strconv.Itoa(p.Offset))
	}
	if p.Limit > 0 {
		q.Set("limit", strconv.Itoa(p.Limit))
	}
	return q
}

// Team returns the team.
func (c *Client) Team(ctx context.Context) (map[string]any, error) {
	return c.object(ctx, http.MethodGet, "/team", nil, nil)
}

// Unsubscribes lists the unsubscribed emails.
func (c *Client) Unsubscribes(ctx context.Context, page Page) ([]map[string]any, error) {
	return c.list(ctx, "/unsubscribes", page.query(nil))
}

// Unsubscribe adds an email to the unsubscribes.
func (c *Client) Unsubscribe(ctx context.Context, email string) (map[string]any, error) {
	return c.object(ctx, http.MethodPost, "/unsubscribes/"+encode(email), nil, map[string]any{})
}

// Resubscribe removes an email from the unsubscribes.
func (c *Client) Resubscribe(ctx context.Context, email string) (map[string]any, error) {
	return c.object(ctx, http.MethodDelete, "/unsubscribes/"+encode(email), nil, nil)
}

// Activities lists activities, optionally for one campaign and of one type (emailsSent,
// emailsOpened, ...); empty means all.
func (c *Client) Activities(ctx context.Context, campaignID, kind string, page Page) ([]map[string]any, error) {
	q := url.Values{}
	if campaignID != "" {
		q.Set("campaignId", campaignID)
	}
	if kind != "" {
		q.Set("type", kind)
	}
	return c.list(ctx, "/activities", page.query(q))
}

// Webhooks lists the webhooks.
func (c *Client) Webhooks(ctx context.Context) ([]map[string]any, error) {
	return c.list(ctx, "/hooks", nil)
}

// CreateWebhook subscribes targetURL to event.
func (c *Client) CreateWebhook(ctx context.Context, targetURL, event string) (map[string]any, error) {
	return c.object(ctx, http.MethodPost, "/hooks", nil, map[string]any{"targetUrl": targetURL, "event": event})
}

// DeleteWebhook deletes a webhook.
func (c *Client) DeleteWebhook(ctx context.Context, id string) (map[string]any, error) {
	return c.object(ctx, http.MethodDelete, "/hooks/"+id, nil, nil)
}

// Campaigns lists campaigns.
func (c *Client) Campaigns(ctx context.Context, page Page) ([]map[string]any, error) {
	return c.list(ctx, "/campaigns", page.query(nil))
}

// Campaign returns one campaign.
func (c *Client) Campaign(ctx context.Context, id string) (map[string]any, error) {
	return c.object(ctx, http.MethodGet, "/campaigns/"+id, nil, nil)
}

// CampaignStats returns a campaign's stats.
func (c *Client) CampaignStats(ctx context.Context, id string) (map[string]any, error) {
	return c.object(ctx, http.MethodGet, "/campaigns/"+id+"/stats", nil, nil)
}

// ExportCampaign returns a campaign's export, as decoded.
func (c *Client) ExportCampaign(ctx context.Context, id string) (any, error) {
	return c.Send(ctx, http.MethodGet, "/campaigns/"+id+"/export", nil, nil)
}

// Lead is a lead's details for AddLead; empty fields aren't sent.
type Lead struct {
	FirstName   string `json:"firstName,omitempty"`
	LastName    string `json:"lastName,omitempty"`
	CompanyName string `json:"companyName,omitempty"`
}

func leadPath(campaignID, email string) string {
	return "/campaigns/" + campaignID + "/leads/" + encode(email)
}

// Leads lists a campaign's leads.
func (c *Client) Leads(ctx context.Context, campaignID string, page Page) ([]map[string]any, error) {
	return c.list(ctx, "/campaigns/"+campaignID+"/leads", page.query(nil))
}

// GetLead returns a campaign's lead by email.
func (c *Client) GetLead(ctx context.Context, campaignID, email string) (map[string]any, error) {
	return c.object(ctx, http.MethodGet, leadPath(campaignID, email), nil, nil)
}

// AddLead adds a lead to a campaign.
func (c *Client) AddLead(ctx context.Context, campaignID, email string, lead Lead) (map[string]any, error) {
	return c.object(ctx, http.MethodPost, leadPath(campaignID, email), nil, lead)
}

// DeleteLead removes a lead from a campaign.
func (c *Client) DeleteLead(ctx context.Context, campaignID, email string) (map[string]any, error) {
	return c.object(ctx, http.MethodDelete, leadPath(campaignID, email), nil, nil)
}
