package jellyfin

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// Client is a typed Jellyfin API client.
type Client struct {
	baseURL    string
	apiKey     string
	httpClient *http.Client
}

// AuthorizationHeader builds the standard `Authorization: MediaBrowser ...` value.
// Jellyfin 12+ disables the legacy X-Emby-* headers and ?api_key= by default,
// so every request must use this form. token may be empty (login request).
func AuthorizationHeader(token string) string {
	h := `MediaBrowser `
	if token != "" {
		h += fmt.Sprintf("Token=%q, ", token)
	}
	return h + `Client="Jellystics", Device="Server", DeviceId="jellystics-server", Version="1.0"`
}

func NewClient(host, apiKey string) *Client {
	return &Client{
		baseURL:    strings.TrimRight(host, "/"),
		apiKey:     apiKey,
		httpClient: &http.Client{Timeout: 30 * time.Second},
	}
}

func (c *Client) get(ctx context.Context, path string, query url.Values, out any) error {
	u := fmt.Sprintf("%s%s", c.baseURL, path)
	if len(query) > 0 {
		u += "?" + query.Encode()
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", AuthorizationHeader(c.apiKey))
	req.Header.Set("Accept", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("GET %s: %w", path, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return fmt.Errorf("GET %s: status %d", path, resp.StatusCode)
	}
	return json.NewDecoder(resp.Body).Decode(out)
}

// GetUsers returns all users.
func (c *Client) GetUsers(ctx context.Context) ([]User, error) {
	var users []User
	err := c.get(ctx, "/Users", nil, &users)
	return users, err
}

// GetItems fetches library items with pagination.
func (c *Client) GetItems(ctx context.Context, params ItemsParams) (*ItemsResponse, error) {
	q := url.Values{}
	q.Set("ParentId", params.ParentId)
	q.Set("IncludeItemTypes", strings.Join(params.IncludeTypes, ","))
	q.Set("Fields", strings.Join(params.Fields, ","))
	q.Set("Recursive", "true")
	q.Set("StartIndex", fmt.Sprint(params.StartIndex))
	q.Set("Limit", fmt.Sprint(params.Limit))
	if params.SortBy != "" {
		q.Set("SortBy", params.SortBy)
	}
	if params.SortOrder != "" {
		q.Set("SortOrder", params.SortOrder)
	}

	var res ItemsResponse
	err := c.get(ctx, "/Items", q, &res)
	return &res, err
}

// ErrPartialList is returned, together with the items read, when a listing
// cannot be trusted to be complete (no item list, an empty page before the
// announced total, a total changing between pages, items listed twice):
// nothing may be archived from it.
var ErrPartialList = errors.New("jellyfin: incomplete item list")

// GetAllItems fetches all items of the given types from a library by paginating
// automatically, oldest additions first so items added meanwhile do not shift
// the pages already read.
func (c *Client) GetAllItems(ctx context.Context, libraryId string, types []string, fields []string) ([]Item, error) {
	const pageSize = 500
	var all []Item
	seen := map[string]bool{}
	start, total, partial := 0, -1, false

	for {
		res, err := c.GetItems(ctx, ItemsParams{
			ParentId:     libraryId,
			IncludeTypes: types,
			Fields:       fields,
			StartIndex:   start,
			Limit:        pageSize,
			SortBy:       "DateCreated,SortName",
		})
		if err != nil {
			return nil, err
		}
		if res.Items == nil || (total >= 0 && res.TotalRecordCount != total) {
			partial = true
		}
		total = res.TotalRecordCount
		for _, it := range res.Items {
			if !seen[it.Id] {
				seen[it.Id] = true
				all = append(all, it)
			}
		}
		start += len(res.Items)
		if len(res.Items) == 0 || start >= total {
			break
		}
	}
	if partial || len(all) != total {
		return all, fmt.Errorf("%w: got %d of %d", ErrPartialList, len(all), total)
	}
	return all, nil
}

// GetNewestItems returns the items of the given types most recently added under
// a library. Unlike Items/Latest it neither groups episodes and tracks into
// their series or album nor hides what a user already played.
func (c *Client) GetNewestItems(ctx context.Context, libraryId string, types []string, fields []string, limit int) ([]Item, error) {
	res, err := c.GetItems(ctx, ItemsParams{
		ParentId:     libraryId,
		IncludeTypes: types,
		Fields:       fields,
		Limit:        limit,
		SortBy:       "DateCreated",
		SortOrder:    "Descending",
	})
	if err != nil {
		return nil, err
	}
	return res.Items, nil
}

// GetSessions returns currently active sessions.
func (c *Client) GetSessions(ctx context.Context) ([]SessionInfo, error) {
	var sessions []SessionInfo
	err := c.get(ctx, "/Sessions", url.Values{"ControllableByUserId": []string{""}}, &sessions)
	return sessions, err
}

// AuthenticateUser authenticates a user by username/password and returns the token.
func (c *Client) AuthenticateUser(ctx context.Context, username, password string) (*AuthResponse, error) {
	body := fmt.Sprintf(`{"Username":%q,"Pw":%q}`, username, password)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost,
		c.baseURL+"/Users/AuthenticateByName",
		strings.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", AuthorizationHeader(""))

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusUnauthorized {
		return nil, fmt.Errorf("invalid credentials")
	}
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("authenticate: status %d", resp.StatusCode)
	}
	var auth AuthResponse
	if err := json.NewDecoder(resp.Body).Decode(&auth); err != nil {
		return nil, err
	}
	return &auth, nil
}

// ItemsParams controls GetItems / GetAllItems behaviour.
type ItemsParams struct {
	ParentId     string
	IncludeTypes []string
	Fields       []string
	StartIndex   int
	Limit        int
	SortBy       string
	SortOrder    string
}

// StandardFields are the Jellyfin item fields we always request.
var StandardFields = []string{
	"DateCreated", "Genres", "MediaSources", "MediaStreams",
	"Overview", "ParentId", "Path", "PremiereDate", "ProductionYear",
	"RunTimeTicks", "SortName", "Status", "CommunityRating",
	"ImageBlurHashes", "AlbumArtist", "AlbumArtists", "ArtistItems",
}

func (c *Client) post(ctx context.Context, path string, body any, out any) error {
	b, err := json.Marshal(body)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+path, bytes.NewReader(b))
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", AuthorizationHeader(c.apiKey))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("POST %s: %w", path, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		return fmt.Errorf("POST %s: status %d", path, resp.StatusCode)
	}
	return json.NewDecoder(resp.Body).Decode(out)
}

// GetInstalledPlugins returns the list of installed Jellyfin plugins.
func (c *Client) GetInstalledPlugins(ctx context.Context) ([]Plugin, error) {
	var plugins []Plugin
	err := c.get(ctx, "/Plugins", nil, &plugins)
	return plugins, err
}

// GetItem fetches a single Jellyfin item by ID.
// Endpoint: GET /Items/{id}
func (c *Client) GetItem(ctx context.Context, id string, fields []string) (*Item, error) {
	q := url.Values{}
	if len(fields) > 0 {
		q.Set("Fields", strings.Join(fields, ","))
	}
	q.Set("Ids", id)
	var res ItemsResponse
	err := c.get(ctx, "/Items", q, &res)
	if err != nil {
		return nil, err
	}
	if len(res.Items) == 0 {
		return nil, fmt.Errorf("item %s not found", id)
	}
	return &res.Items[0], nil
}

// GetRecentlyAdded fetches the latest items for a given user and library.
// Endpoint: GET /Users/{userId}/Items/Latest
func (c *Client) GetRecentlyAdded(ctx context.Context, userId, libraryId string, limit int, fields []string) ([]Item, error) {
	q := url.Values{}
	q.Set("Limit", fmt.Sprint(limit))
	if libraryId != "" {
		q.Set("ParentId", libraryId)
	}
	if len(fields) > 0 {
		q.Set("Fields", strings.Join(fields, ","))
	}

	var items []Item
	err := c.get(ctx, fmt.Sprintf("/Users/%s/Items/Latest", userId), q, &items)
	return items, err
}

// GetSystemInfo fetches Jellyfin system info from a given base URL and API key.
// This is a standalone function (not a method) because it is used before the client is configured.
func GetSystemInfo(ctx context.Context, baseURL, apiKey string) (map[string]interface{}, int, error) {
	httpClient := &http.Client{Timeout: 10 * time.Second}
	u := strings.TrimRight(baseURL, "/") + "/System/Info"
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, 0, err
	}
	req.Header.Set("Authorization", AuthorizationHeader(apiKey))
	req.Header.Set("Accept", "application/json")

	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, 0, err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return nil, resp.StatusCode, fmt.Errorf("status %d", resp.StatusCode)
	}

	var info map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&info); err != nil {
		return nil, resp.StatusCode, err
	}
	return info, resp.StatusCode, nil
}

// SubmitCustomQuery posts a SQL query to the PlaybackReporting plugin and returns the raw rows.
// Endpoint: POST /user_usage_stats/submit_custom_query
func (c *Client) SubmitCustomQuery(ctx context.Context, query string) ([]PlaybackReportingRow, error) {
	payload := map[string]string{"CustomQueryString": query}
	var res CustomQueryResponse
	if err := c.post(ctx, "/user_usage_stats/submit_custom_query", payload, &res); err != nil {
		return nil, err
	}
	return res.Results, nil
}

// GetUserItemData returns the user's playback state for an item: after a
// playback stops, Jellyfin stores the stop position there (reset to 0 and
// Played=true past MaxResumePct, reset to 0 below MinResumePct).
func (c *Client) GetUserItemData(ctx context.Context, userId, itemId string) (*UserItemData, error) {
	var res struct {
		UserData *UserItemData `json:"UserData"`
	}
	q := url.Values{"userId": []string{userId}}
	err := c.get(ctx, "/Items/"+url.PathEscape(itemId), q, &res)
	if err != nil {
		// Jellyfin < 10.9 only has the legacy route.
		err = c.get(ctx, "/Users/"+url.PathEscape(userId)+"/Items/"+url.PathEscape(itemId), nil, &res)
	}
	if err != nil {
		return nil, err
	}
	if res.UserData == nil {
		return nil, fmt.Errorf("no user data for item %s", itemId)
	}
	return res.UserData, nil
}
