package confluence

import (
	"context"
	"fmt"
	"net/http"
)

// GetPageById reads a page's storage content, title and version in one request.
// The returned content can be changed and saved with UpdatePageByIdWithVersion.
func (c *confluence) GetPageById(ctx context.Context, id string) (PageInfo, error) {
	if id == "" {
		return PageInfo{}, fmt.Errorf("GetPageById: id cannot be empty")
	}
	var page PageInfo
	err := c.request().
		BaseURL(fmt.Sprintf("%s/%s", c.baseUrl, id)).
		Method(http.MethodGet).
		Param("expand", "body.storage,version").
		ToJSON(&page).
		AddValidator(validateStatus).
		Fetch(ctx)
	if err != nil {
		return PageInfo{}, fmt.Errorf("GetPageById: page %s: %w", id, err)
	}
	if page.Body == nil {
		return PageInfo{}, fmt.Errorf("GetPageById: page %s has no body", id)
	}
	if page.Version == nil || page.Version.Number <= 0 {
		return PageInfo{}, fmt.Errorf("GetPageById: page %s has no valid version", id)
	}
	return page, nil
}

// UpdatePageByIdWithVersion replaces storage content using the version read
// alongside that content. It sends version+1 without fetching a newer version.
// On ErrConflict, read the page again and reapply the changes before retrying.
func (c *confluence) UpdatePageByIdWithVersion(ctx context.Context, id, title, content string, version int) error {
	if id == "" || title == "" || version <= 0 {
		return fmt.Errorf("UpdatePageByIdWithVersion: id, title and a positive version are required")
	}
	page := PageInfo{
		Id:      id,
		Type:    "page",
		Title:   title,
		Version: &PageVersion{Number: version + 1},
		Body:    &PageBody{Storage: PageStorage{Value: content, Representation: "storage"}},
	}
	if err := c.updatePage(ctx, id, page); err != nil {
		return fmt.Errorf("UpdatePageByIdWithVersion: page %s version %d: %w", id, version, err)
	}
	return nil
}
