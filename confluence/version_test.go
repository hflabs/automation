package confluence

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestPageVersionReadAndUpdate(t *testing.T) {
	var methods []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		methods = append(methods, r.Method)
		if r.URL.Path != "/rest/api/content/123" || r.Header.Get("Authorization") != "Bearer token" {
			t.Errorf("unexpected request: %s %s, auth %q", r.Method, r.URL, r.Header.Get("Authorization"))
		}
		if r.Method == http.MethodGet {
			if got := r.URL.Query().Get("expand"); got != "body.storage,version" {
				t.Errorf("expand = %q", got)
			}
			fmt.Fprint(w, `{"id":"123","title":"FAQ","version":{"number":5},"body":{"storage":{"value":"original","representation":"storage"}}}`)
			return
		}
		var page PageInfo
		if err := json.NewDecoder(r.Body).Decode(&page); err != nil {
			t.Error(err)
			return
		}
		if r.Method != http.MethodPut || page.Id != "123" || page.Type != "page" || page.Title != "FAQ" || page.Version == nil || page.Version.Number != 6 || page.Body == nil || page.Body.Storage.Value != "original + FAQ" || page.Body.Storage.Representation != "storage" {
			t.Errorf("unexpected update: %+v", page)
		}
		fmt.Fprint(w, `{}`)
	}))
	defer server.Close()
	client := NewConfluence(server.URL+"/rest/api/content", "token")
	page, err := client.GetPageById(context.Background(), "123")
	if err != nil {
		t.Fatal(err)
	}
	err = client.UpdatePageByIdWithVersion(context.Background(), page.Id, page.Title, page.Body.Storage.Value+" + FAQ", page.Version.Number)
	if err != nil {
		t.Fatal(err)
	}
	if len(methods) != 2 || methods[0] != http.MethodGet || methods[1] != http.MethodPut {
		t.Errorf("requests = %v, want exactly GET then PUT", methods)
	}
}

func TestGetPageByIdRejectsIncompletePage(t *testing.T) {
	for _, body := range []string{
		`{"version":{"number":5}}`,
		`{"body":{"storage":{"value":"text"}}}`,
		`{"body":{"storage":{"value":"text"}},"version":{"number":0}}`,
	} {
		t.Run(body, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				fmt.Fprint(w, body)
			}))
			defer server.Close()
			if _, err := NewConfluence(server.URL, "token").GetPageById(context.Background(), "123"); err == nil {
				t.Fatal("expected incomplete page error")
			}
		})
	}
}

func TestPageVersionErrors(t *testing.T) {
	for _, tc := range []struct {
		status int
		want   error
	}{
		{http.StatusNotFound, ErrNotFound},
		{http.StatusConflict, ErrConflict},
		{http.StatusForbidden, nil},
	} {
		t.Run(http.StatusText(tc.status), func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(tc.status)
			}))
			defer server.Close()
			client := NewConfluence(server.URL, "token")
			_, readErr := client.GetPageById(context.Background(), "123")
			updateErr := client.UpdatePageByIdWithVersion(context.Background(), "123", "FAQ", "text", 5)
			for _, err := range []error{readErr, updateErr} {
				if err == nil || (tc.want != nil && !errors.Is(err, tc.want)) {
					t.Errorf("error = %v, want %v", err, tc.want)
				}
			}
			ctx, cancel := context.WithCancel(context.Background())
			cancel()
			_, readErr = client.GetPageById(ctx, "123")
			updateErr = client.UpdatePageByIdWithVersion(ctx, "123", "FAQ", "text", 5)
			for _, err := range []error{readErr, updateErr} {
				if !errors.Is(err, context.Canceled) {
					t.Errorf("error = %v, want context.Canceled", err)
				}
			}
		})
	}
}
