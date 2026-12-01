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

func TestTokenClient(t *testing.T) {
	updates := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("Authorization"); got != "Bearer test-token" {
			t.Errorf("Authorization = %q", got)
		}
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/rest/api/content/search":
			if r.URL.Query().Get("cql") != `type="page" AND title~"hello \"world\""` || r.URL.Query().Get("expand") != "space" {
				t.Errorf("unexpected search: %s", r.URL)
			}
			fmt.Fprint(w, `{"results":[{"id":"123","title":"Title","space":{"key":"CDI"}}]}`)
		case "/rest/api/content/123":
			if r.Method == http.MethodPut {
				updates++
				var page PageInfo
				if err := json.NewDecoder(r.Body).Decode(&page); err != nil {
					t.Error(err)
				}
				if page.Version.Number != 8 || page.Body.Storage.Value != "updated" || page.Body.Storage.Representation != "storage" || page.Title != "Title" {
					t.Errorf("unexpected update: %+v", page)
				}
				fmt.Fprint(w, `{}`)
				return
			}
			fmt.Fprint(w, `{"id":"123","type":"page","title":"Title","version":{"number":7},"body":{"storage":{"value":"original<hr />tail","representation":"storage"}}}`)
		default:
			t.Errorf("unexpected URL: %s", r.URL)
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer server.Close()
	client := NewConfluence(server.URL+"/rest/api/content/", "test-token")
	ctx := context.Background()
	pages, err := client.GetPagesByIncludedName(ctx, `hello "world"`, "")
	if err != nil || len(pages) != 1 || pages[0].Space.Key != "CDI" {
		t.Fatalf("search: %v, %v", pages, err)
	}
	if err := client.UpdatePageById(ctx, "123", "updated", true); err != nil {
		t.Fatal(err)
	}
	if updates != 1 {
		t.Errorf("updates = %d", updates)
	}
	if body, err := client.GetContentById(ctx, "123"); err != nil || body != "original<hr />tail" {
		t.Errorf("content: %q, %v", body, err)
	}
}

func TestTokenErrors(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusForbidden)
	}))
	defer server.Close()
	client := NewConfluence(server.URL, "test-token")
	if _, err := client.GetPagesByIncludedName(context.Background(), "text", "CDI"); err == nil {
		t.Error("expected forbidden search error")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := client.GetContentById(ctx, "123"); !errors.Is(err, context.Canceled) {
		t.Errorf("error = %v, want context.Canceled", err)
	}
}
