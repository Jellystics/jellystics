package jellyfin

import (
	"context"
	"net/url"
	"strings"
)

// VirtualFolder is one library as GET /Library/VirtualFolders lists it. ItemId
// is the id of the library's collection folder.
type VirtualFolder struct {
	Name           string   `json:"Name"`
	CollectionType string   `json:"CollectionType"`
	ItemId         string   `json:"ItemId"`
	Locations      []string `json:"Locations"`
}

// GetVirtualFolders returns every library of the server. Unlike the user views
// (/Users/{id}/Views) it does not depend on anyone's home screen: a library an
// administrator hid or grouped there is still listed.
func (c *Client) GetVirtualFolders(ctx context.Context) ([]VirtualFolder, error) {
	var folders []VirtualFolder
	err := c.get(ctx, "/Library/VirtualFolders", nil, &folders)
	return folders, err
}

// itemsByIdBatch bounds the Ids query parameter (URL length).
const itemsByIdBatch = 100

// LibrariesOfItems tells which library each item belongs to, by the item's
// path under a library's locations. It serves items the catalog does not know
// yet. Items Jellyfin no longer has, or without a path, are left out.
func (c *Client) LibrariesOfItems(ctx context.Context, ids []string) (map[string]string, error) {
	out := map[string]string{}
	if len(ids) == 0 {
		return out, nil
	}
	folders, err := c.GetVirtualFolders(ctx)
	if err != nil {
		return nil, err
	}
	for start := 0; start < len(ids); start += itemsByIdBatch {
		end := min(start+itemsByIdBatch, len(ids))
		var res ItemsResponse
		q := url.Values{"Ids": []string{strings.Join(ids[start:end], ",")}, "Fields": []string{"Path"}}
		if err := c.get(ctx, "/Items", q, &res); err != nil {
			return nil, err
		}
		for _, it := range res.Items {
			if it.Path == nil {
				continue
			}
			if lib := libraryOfPath(folders, *it.Path); lib != "" {
				out[it.Id] = lib
			}
		}
	}
	return out, nil
}

// libraryOfPath returns the id of the library with the longest location
// containing path ("" when none). Windows servers use backslashes.
func libraryOfPath(folders []VirtualFolder, path string) string {
	slashes := func(s string) string { return strings.ReplaceAll(s, `\`, "/") }
	path = slashes(path)
	best, id := 0, ""
	for _, f := range folders {
		for _, l := range f.Locations {
			l = strings.TrimRight(slashes(l), "/")
			if l != "" && len(l) > best && (path == l || strings.HasPrefix(path, l+"/")) {
				best, id = len(l), f.ItemId
			}
		}
	}
	return id
}
