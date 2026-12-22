package jellyfin

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"testing"
	"time"
)

// A listing that cannot be complete is flagged, so nothing gets archived from it.
func TestGetAllItems_PartialListings(t *testing.T) {
	cases := map[string]func(start int) string{
		"empty page before the total": func(start int) string {
			if start == 0 {
				return `{"Items":[{"Id":"a"}],"TotalRecordCount":3}`
			}
			return `{"Items":[],"TotalRecordCount":3}`
		},
		"total changes between pages": func(start int) string {
			if start == 0 {
				return `{"Items":[{"Id":"a"},{"Id":"b"}],"TotalRecordCount":4}`
			}
			return `{"Items":[{"Id":"c"}],"TotalRecordCount":3}`
		},
		"item listed twice": func(start int) string {
			if start == 0 {
				return `{"Items":[{"Id":"a"}],"TotalRecordCount":2}`
			}
			return `{"Items":[{"Id":"a"}],"TotalRecordCount":2}`
		},
		"no item list": func(int) string { return `{}` },
	}
	for name, page := range cases {
		c, _ := newTestClient(t, "k", func(w http.ResponseWriter, r *http.Request) {
			start, _ := strconv.Atoi(r.URL.Query().Get("StartIndex"))
			_, _ = w.Write([]byte(page(start)))
		})
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		_, err := c.GetAllItems(ctx, "lib", []string{"Movie"}, nil)
		cancel()
		if !errors.Is(err, ErrPartialList) {
			t.Errorf("%s: err = %v, want ErrPartialList", name, err)
		}
	}
}

func TestGetAllItems_EmptyLibraryIsComplete(t *testing.T) {
	c, _ := newTestClient(t, "k", func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"Items":[],"TotalRecordCount":0}`))
	})
	all, err := c.GetAllItems(context.Background(), "lib", []string{"Movie"}, nil)
	if err != nil || len(all) != 0 {
		t.Fatalf("items = %v, err = %v", all, err)
	}
}

func TestLibraryOfPath(t *testing.T) {
	folders := []VirtualFolder{
		{ItemId: "movies", Locations: []string{"/media/movies/"}},
		{ItemId: "kids", Locations: []string{"/media/movies/kids"}},
		{ItemId: "win", Locations: []string{`D:\Shows`}},
	}
	for path, want := range map[string]string{
		"/media/movies/Alien (1979)/a.mkv": "movies",
		"/media/movies/kids/Up/up.mkv":     "kids",
		`D:\Shows\Lost\s01e01.mkv`:         "win",
		"/media/movies-old/x.mkv":          "",
		"":                                 "",
	} {
		if got := libraryOfPath(folders, path); got != want {
			t.Errorf("libraryOfPath(%q) = %q, want %q", path, got, want)
		}
	}
}
