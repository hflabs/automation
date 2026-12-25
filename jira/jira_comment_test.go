package jira

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestCommentIssueVisibility(t *testing.T) {
	for _, tc := range []struct {
		name       string
		visibility CommentVisibility
	}{
		{"unrestricted", CommentVisibility{}},
		{"role", CommentVisibility{Type: "role", Value: "Workers"}},
		{"group", CommentVisibility{Type: "group", Value: "jira-users"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodPost || r.URL.Path != "/issue/EK-123/comment" {
					t.Errorf("unexpected request: %s %s", r.Method, r.URL)
				}
				if got := r.Header.Get("Authorization"); got != "Bearer test-token" {
					t.Errorf("Authorization = %q", got)
				}
				var body map[string]json.RawMessage
				if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
					t.Error(err)
				}
				if string(body["body"]) != `"test comment"` {
					t.Errorf("unexpected body: %s", body["body"])
				}
				if tc.visibility == (CommentVisibility{}) {
					if _, ok := body["visibility"]; ok {
						t.Error("unrestricted comment must omit visibility")
					}
				} else {
					var visibility CommentVisibility
					if err := json.Unmarshal(body["visibility"], &visibility); err != nil {
						t.Error(err)
					}
					if visibility != tc.visibility {
						t.Errorf("visibility = %+v, want %+v", visibility, tc.visibility)
					}
				}
				w.WriteHeader(http.StatusCreated)
				fmt.Fprint(w, `{"id":"123"}`)
			}))
			defer server.Close()
			client := NewJira(server.URL, "test-token")
			var err error
			if tc.visibility == (CommentVisibility{}) {
				err = client.CommentIssue(context.Background(), "EK-123", "test comment")
			} else {
				err = client.CommentIssueWithVisibility(context.Background(), "EK-123", "test comment", tc.visibility)
			}
			if err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestCommentIssueWithVisibilityErrors(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusForbidden)
		fmt.Fprint(w, `{"errorMessages":["forbidden"]}`)
	}))
	defer server.Close()
	client := NewJira(server.URL, "test-token")
	visibility := CommentVisibility{Type: "role", Value: "Workers"}
	if err := client.CommentIssueWithVisibility(context.Background(), "EK-123", "test", visibility); err == nil {
		t.Error("expected forbidden error")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := client.CommentIssueWithVisibility(ctx, "EK-123", "test", visibility); !errors.Is(err, context.Canceled) {
		t.Errorf("error = %v, want context.Canceled", err)
	}
}

func TestGetIssueTester(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/issue/EK-123" || r.URL.Query().Get("fields") != "customfield_15282,customfield_10010" {
			t.Errorf("unexpected request: %s", r.URL)
		}
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"key":"EK-123","fields":{"customfield_15282":{"name":"tester"},"customfield_10010":{"name":"closer"}}}`)
	}))
	defer server.Close()
	issue, err := NewJira(server.URL, "test-token").GetIssueById(context.Background(), "EK-123", "customfield_15282", "customfield_10010")
	if err != nil {
		t.Fatal(err)
	}
	if issue.Fields.Tester.Name != "tester" || issue.Fields.Closer.Name != "closer" {
		t.Errorf("tester and closer must remain separate: %+v", issue.Fields)
	}
}
