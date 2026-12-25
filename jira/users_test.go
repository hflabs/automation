package jira

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestUserLookup(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "Bearer test-token", r.Header.Get("Authorization"))
		assert.Equal(t, http.MethodGet, r.Method)
		q := r.URL.Query()
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/user/search":
			assert.Equal(t, ".", q.Get("username"))
			assert.Equal(t, "1000", q.Get("maxResults"))
			fmt.Fprint(w, `[{"name":"user","emailAddress":"user@example.org"}]`)
		case "/user":
			switch {
			case q.Get("username") == "user+1&2" && !q.Has("key"):
				fmt.Fprint(w, `{"name":"user+1&2"}`)
			case q.Get("key") == "key+1&2" && !q.Has("username"):
				fmt.Fprint(w, `{"name":"other"}`)
			default:
				w.WriteHeader(http.StatusNotFound)
			}
		default:
			t.Errorf("unexpected URL: %s", r.URL)
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer server.Close()
	client := NewJira(server.URL+"/", "test-token")
	ctx := t.Context()
	users, err := client.SearchUsers(ctx, ".", 1000)
	require.NoError(t, err)
	require.Equal(t, []JiraUser{{Name: "user", Email: "user@example.org"}}, users)
	user, err := client.GetUserByUsername(ctx, "user+1&2")
	require.NoError(t, err)
	require.Equal(t, "user+1&2", user.Name)
	user, err = client.GetUserByKey(ctx, "key+1&2")
	require.NoError(t, err)
	require.Equal(t, "other", user.Name)
	_, err = client.GetUserByUsername(ctx, "missing")
	require.Error(t, err)
}
