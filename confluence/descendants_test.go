package confluence

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestDescendantsWithContent(t *testing.T) {
	tests := []struct {
		name       string
		secondPage string
		status     int
		wantError  bool
	}{
		{"1. Обе страницы загружены", `{"results":[{"id":"12","body":{"storage":{"value":"<p>B</p>"}}}]}`, 200, false},
		{"2. Отказ на второй странице", "", 403, true},
		{"3. Невозможно перейти к следующей странице", `{"results":[],"_links":{"next":"more"}}`, 200, true},
		{"4. Нет поля results", `{}`, 200, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, "Bearer test-token", r.Header.Get("Authorization"))
				assert.Equal(t, "/rest/api/content/search", r.URL.Path)
				q := r.URL.Query()
				assert.Equal(t, "ancestor=10", q.Get("cql"))
				assert.Equal(t, "body.storage", q.Get("expand"))
				assert.Equal(t, "25", q.Get("limit"))
				w.Header().Set("Content-Type", "application/json")
				switch q.Get("start") {
				case "0":
					fmt.Fprint(w, `{"limit":1,"results":[{"id":"11","body":{"storage":{"value":"A"}}}],"_links":{"next":"more"}}`)
				case "1":
					w.WriteHeader(tt.status)
					fmt.Fprint(w, tt.secondPage)
				default:
					t.Errorf("unexpected URL: %s", r.URL)
					w.WriteHeader(http.StatusBadRequest)
				}
			}))
			defer server.Close()
			client := NewConfluence(server.URL+"/rest/api/content", "test-token")
			pages, err := client.GetDescendantsWithContent(t.Context(), "10")
			if tt.wantError {
				require.Error(t, err)
				require.Nil(t, pages)
				return
			}
			require.NoError(t, err)
			require.Len(t, pages, 2)
			require.Equal(t, "11", pages[0].Id)
			require.Equal(t, "<p>B</p>", pages[1].Body.Storage.Value)
		})
	}
}

func TestDownloadAttachmentRejectsExternalLink(t *testing.T) {
	other := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Error("запрос на сторонний адрес")
	}))
	defer other.Close()
	client := NewConfluence("https://confluence.example.org/rest/api/content", "test-token")
	var a Attachment
	a.Links.Download = other.URL + "/file"
	_, err := client.DownloadAttachment(t.Context(), a)
	require.Error(t, err)
}
