package confluence

import (
	"encoding/json"
	"time"
)

type confluence struct {
	token   string
	baseUrl string
}

type Space struct {
	Id   int    `json:"id,omitempty"`
	Key  string `json:"key,omitempty"`
	Name string `json:"name,omitempty"`
}
type PageVersion struct {
	Number int `json:"number,omitempty"`
}

type PageBody struct {
	Storage PageStorage `json:"storage"`
}

type PageStorage struct {
	Value          string `json:"value,omitempty"`
	Representation string `json:"representation,omitempty"`
}

type Label struct {
	Prefix string `json:"prefix,omitempty"`
	Name   string `json:"name,omitempty"`
}

type labelResponse struct {
	Results    []Label `json:"results"`
	TotalCount int     `json:"totalCount"`
	StartIndex int     `json:"start"`
	Limit      int     `json:"limit"`
	Size       int     `json:"size"`
}
type VersionResponse struct {
	Title   string `json:"title,omitempty"`
	Version struct {
		Number int `json:"number,omitempty"`
		Editor struct {
			Username string `json:"username,omitempty"`
		} `json:"by"`
	} `json:"version"`
}

type searchPagesResponse struct {
	Links struct {
		Next string `json:"next"`
	} `json:"_links"`
	Results []PageInfo `json:"results"`
	Start   int        `json:"start,omitempty"`
	Limit   int        `json:"limit,omitempty"`
	Size    int        `json:"size,omitempty"`
}

type PageInfo struct {
	Status  string       `json:"status,omitempty"`
	Type    string       `json:"type,omitempty"`
	Title   string       `json:"title,omitempty"`
	Id      string       `json:"id,omitempty"`
	Space   *Space       `json:"space,omitempty"`
	Version *PageVersion `json:"version,omitempty"`
	Body    *PageBody    `json:"body,omitempty"`
	Parents []PageInfo   `json:"ancestors,omitempty"`
}

type User struct {
	Type        string `json:"type"`
	Username    string `json:"username"`
	UserKey     string `json:"userKey"`
	DisplayName string `json:"displayName"`
}

type Restrictions struct {
	Read struct {
		RestrictionByOperation
	} `json:"read"`
	Update struct {
		RestrictionByOperation
	} `json:"update"`
}

type RestrictionByOperation struct {
	Operation    string `json:"operation"`
	Restrictions struct {
		User struct {
			Results []struct {
				Type        string `json:"type"`
				Username    string `json:"username"`
				UserKey     string `json:"userKey"`
				DisplayName string `json:"displayName"`
			} `json:"results"`
			Start int `json:"start"`
			Limit int `json:"limit"`
			Size  int `json:"size"`
		} `json:"user"`
		Group struct {
			Results []struct {
				Type string `json:"type"`
				Name string `json:"name"`
			} `json:"results"`
			Start int `json:"start"`
			Limit int `json:"limit"`
			Size  int `json:"size"`
		} `json:"group"`
	} `json:"restrictions"`
}

type AttachmentResponse struct {
	Results []Attachment `json:"results"`
	Start   int          `json:"start,omitempty"`
	Limit   int          `json:"limit,omitempty"`
	Size    int          `json:"size,omitempty"`
}

// ConfluenceTime поддерживает RFC 3339 и смещение без двоеточия из Confluence Server.
type ConfluenceTime struct {
	time.Time
}

func (t *ConfluenceTime) UnmarshalJSON(data []byte) error {
	var value string
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	if value == "" {
		t.Time = time.Time{}
		return nil
	}

	parsed, err := time.Parse(time.RFC3339Nano, value)
	if err != nil {
		parsed, err = time.Parse("2006-01-02T15:04:05-0700", value)
		if err != nil {
			return err
		}
	}
	t.Time = parsed
	return nil
}

type Attachment struct {
	Version struct {
		When ConfluenceTime `json:"when"`
	} `json:"version"`
	Metadata struct {
		MediaType string `json:"mediaType"`
	} `json:"metadata"`
	Extensions struct {
		FileSize int    `json:"fileSize"`
		Comment  string `json:"comment"`
	} `json:"extensions"`
	ID    string `json:"id"`
	Title string `json:"title"`
	Links struct {
		Download string `json:"download"`
	} `json:"_links"`
}

type Webhook struct {
	Timestamp int64  `json:"timestamp"`
	Event     string `json:"event"`
	UserKey   string `json:"userKey"`
	Content   struct {
		ID int64 `json:"id"`
	} `json:"content"`
	Type string `json:"type"`
}
