package confluence

import (
	"bytes"
	"context"
	"crypto/md5"
	"encoding/hex"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/carlmjohnson/requests"
)

// NewConfluence creates a client authenticated with a personal access token.
// baseURL is the content endpoint, for example https://host/rest/api/content.
func NewConfluence(baseURL, token string) ApiConfluence {
	return &confluence{token: token, baseUrl: strings.TrimRight(baseURL, "/")}
}

func (c *confluence) GetPagesByName(ctx context.Context, name, spaceKey string) ([]PageInfo, error) {
	var resp searchPagesResponse
	err := c.request().
		BaseURL(c.baseUrl).
		Method(http.MethodGet).
		Param("title", name).
		Param("spaceKey", spaceKey).
		Param("type", "page").
		Param("expand", "space").
		ContentType("application/json").
		ToJSON(&resp).
		AddValidator(validateStatus).
		Fetch(ctx)
	if err != nil {
		return resp.Results, fmt.Errorf("GetPagesByName — get confluence page by name %s in space %s err: %w", name, spaceKey, err)
	}
	return resp.Results, nil
}

func (c *confluence) GetChildPageByName(ctx context.Context, parentPageId, name string) (PageInfo, bool, error) {
	if parentPageId == "" {
		return PageInfo{}, false, fmt.Errorf("parentPageId cannot be empty")
	}
	if name == "" {
		return PageInfo{}, false, fmt.Errorf("name cannot be empty")
	}

	children, err := c.GetChildrenById(ctx, parentPageId, 500)
	if err != nil {
		return PageInfo{}, false, fmt.Errorf("GetChildPageByName — get children for pageId %s err: %w", parentPageId, err)
	}

	for _, child := range children {
		if child.Title == name {
			return child, true, nil
		}
	}

	return PageInfo{}, false, nil
}

func (c *confluence) GetPagesByIncludedName(ctx context.Context, name, spaceKey string) ([]PageInfo, error) {
	escape := strings.NewReplacer(`\`, `\\`, `"`, `\"`)
	cqlQuery := fmt.Sprintf(`type="page" AND title~"%s"`, escape.Replace(name))
	if spaceKey != "" {
		cqlQuery = fmt.Sprintf(`space="%s" AND %s`, escape.Replace(spaceKey), cqlQuery)
	}
	var resp searchPagesResponse
	err := c.request().
		BaseURL(fmt.Sprintf("%s/search", c.baseUrl)).
		Method(http.MethodGet).
		Param("cql", cqlQuery).
		Param("expand", "space").
		ContentType("application/json").
		ToJSON(&resp).
		AddValidator(validateStatus).
		Fetch(ctx)
	if err != nil {
		return resp.Results, fmt.Errorf("GetPagesByIncludedName — get confluence page by include name %s in space %s err: %w", name, spaceKey, err)
	}
	return resp.Results, nil
}

func (c *confluence) GetContentById(ctx context.Context, id string) (string, error) {
	var resp PageInfo
	err := c.request().
		BaseURL(fmt.Sprintf("%s/%s", c.baseUrl, id)).
		Method(http.MethodGet).
		Param("expand", "body.storage").
		ToJSON(&resp).
		AddValidator(validateStatus).
		Fetch(ctx)
	if err != nil {
		return "", fmt.Errorf("GetContentById — get confluence pageId %s err: %w", id, err)
	}
	if resp.Body == nil {
		return "", fmt.Errorf("GetContentById — get confluence pageId %s body is empty", id)
	}
	return resp.Body.Storage.Value, err
}

func (c *confluence) GetVersionById(ctx context.Context, id string) (VersionResponse, error) {
	var resp VersionResponse
	err := c.request().
		BaseURL(fmt.Sprintf("%s/%s", c.baseUrl, id)).
		Method(http.MethodGet).
		Param("expand", "version").
		ContentType("application/json").
		ToJSON(&resp).
		AddValidator(validateStatus).
		Fetch(ctx)

	if err != nil {
		return resp, fmt.Errorf("GetLastVersionInfoById — get confluence pageId %s err: %w", id, err)
	}
	return resp, nil
}

func (c *confluence) GetUserByUsername(ctx context.Context, username string) (*User, error) {
	if username == "" {
		return nil, fmt.Errorf("username cannot be empty")
	}
	return c.getUser(ctx, "username", username)
}

func (c *confluence) GetUserByKey(ctx context.Context, key string) (*User, error) {
	if key == "" {
		return nil, fmt.Errorf("key cannot be empty")
	}
	return c.getUser(ctx, "key", key)
}

func (c *confluence) getUser(ctx context.Context, paramName, paramValue string) (*User, error) {
	var u User
	// baseUrl обычно используем https://confluence.ru/rest/api/content
	baseUrl := strings.Replace(c.baseUrl, "/content", "/user", 1)
	err := c.request().
		BaseURL(baseUrl).
		Method(http.MethodGet).
		Param(paramName, paramValue).
		ContentType("application/json").
		ToJSON(&u).
		AddValidator(validateStatus).
		Fetch(ctx)
	if err != nil {
		return nil, fmt.Errorf("getUser(%s=%s) err: %w", paramName, paramValue, err)
	}
	return &u, nil
}

func (c *confluence) CreatePage(ctx context.Context, name, spaceKey, content, parentPageId string) (string, error) {
	req := PageInfo{
		Type:    "page",
		Title:   name,
		Space:   &Space{Key: spaceKey},
		Parents: []PageInfo{{Type: "page", Id: parentPageId}},
		Body:    &PageBody{Storage: PageStorage{Value: content, Representation: "storage"}},
	}
	err := c.request().
		BaseURL(c.baseUrl).
		Method(http.MethodPost).
		ContentType("application/json").
		BodyJSON(req).
		ToJSON(&req).
		AddValidator(validateStatus).
		Fetch(ctx)
	if err != nil {
		return "", fmt.Errorf("CreatePage — create confluence page `%s` in space `%s` with content `%s` err: %w", name, spaceKey, content, err)
	}
	return req.Id, nil
}

func (c *confluence) CreatePageWithHash(ctx context.Context, name, spaceKey, content, parentPageId string) (string, error) {
	hash := md5.Sum([]byte(content))
	hashcode := hex.EncodeToString(hash[:])
	content = fmt.Sprintf(HideHash, hashcode) + "\n" + content
	return c.CreatePage(ctx, name, spaceKey, content, parentPageId)
}

func (c *confluence) UpdatePageById(ctx context.Context, id string, content string, reCreate bool) error {
	versionInfo, err := c.GetVersionById(ctx, id)
	if err != nil {
		return err
	}

	req := PageInfo{
		Type:    "page",
		Title:   versionInfo.Title,
		Id:      id,
		Version: &PageVersion{Number: versionInfo.Version.Number + 1},
		Body:    &PageBody{PageStorage{Value: content, Representation: "storage"}},
	}
	oldContent, err := c.GetContentById(ctx, id)
	if err != nil {
		return err
	}
	// Проверяем есть ли "линия" на странице, чтобы сохранить контент до или после неё
	if !reCreate && strings.Contains(oldContent, CheckLine) {
		partsContent := strings.Split(oldContent, CheckLine)
		switch len(partsContent) {
		case 2:
			contentToSave := partsContent[1]
			req.Body.Storage.Value = content + CheckLine + contentToSave
		case 3:
			contentToSaveStart, contentToSaveEnd := partsContent[0], partsContent[2]
			req.Body.Storage.Value = contentToSaveStart + CheckLine + content + CheckLine + contentToSaveEnd
		}
	}
	err = c.updatePage(ctx, id, req)
	if err != nil {
		return fmt.Errorf("UpdatePageById — update confluence pageId %s, content %s err: %w", id, content, err)
	}
	return nil
}

func (c *confluence) UpdatePageByIdWithCheck(ctx context.Context, id string, content string, reCreate bool) error {
	hash := md5.Sum([]byte(content))
	hashcode := hex.EncodeToString(hash[:])
	versionInfo, err := c.GetVersionById(ctx, id)
	if err != nil {
		return err
	}
	currentContent, err := c.GetContentById(ctx, id)
	if err != nil {
		return err
	}
	currentHash := extractHashcodeFromContent(currentContent)
	if hashcode == currentHash && versionInfo.Version.Editor.Username == "automation" {
		return nil
	}
	content = fmt.Sprintf(HideHash, hashcode) + "\n" + content
	return c.UpdatePageById(ctx, id, content, reCreate)
}

func (c *confluence) UpdatePageTitle(ctx context.Context, id, title string) error {
	versionInfo, err := c.GetVersionById(ctx, id)
	if err != nil {
		return err
	}
	req := PageInfo{
		Id:      id,
		Type:    "page",
		Title:   title,
		Version: &PageVersion{Number: versionInfo.Version.Number + 1},
	}
	return c.updatePage(ctx, id, req)
}

func (c *confluence) updatePage(ctx context.Context, id string, req PageInfo) error {
	return c.request().
		BaseURL(fmt.Sprintf("%s/%s", c.baseUrl, id)).
		Method(http.MethodPut).
		ContentType("application/json").
		BodyJSON(req).
		AddValidator(validateStatus).
		Fetch(ctx)
}

func (c *confluence) UpdatePageParentById(ctx context.Context, id, parentPageId string) error {
	versionInfo, err := c.GetVersionById(ctx, id)
	if err != nil {
		return err
	}
	req := PageInfo{
		Id:      id,
		Type:    "page",
		Title:   versionInfo.Title,
		Version: &PageVersion{Number: versionInfo.Version.Number + 1},
		Parents: []PageInfo{{Type: "page", Id: parentPageId}},
	}
	err = c.updatePage(ctx, id, req)
	if err != nil {
		return fmt.Errorf("UpdatePageParentById — update confluence pageId %s, newParentId %s err: %w", id, parentPageId, err)
	}
	return nil
}

func (c *confluence) AddLabelById(ctx context.Context, id, label string) error {
	req := Label{Prefix: "global", Name: label}
	err := c.request().
		BaseURL(fmt.Sprintf("%s/%s/label", c.baseUrl, id)).
		Method(http.MethodPost).
		ContentType("application/json").
		BodyJSON(req).
		AddValidator(validateStatus).
		Fetch(ctx)
	if err != nil {
		return fmt.Errorf("AddLabelToPage — update confluence pageId %s, label %s err: %w", id, label, err)
	}
	return nil
}

func (c *confluence) GetLabelsById(ctx context.Context, id string) ([]string, error) {
	var resp labelResponse
	err := c.request().
		BaseURL(fmt.Sprintf("%s/%s/label", c.baseUrl, id)).
		Method(http.MethodGet).
		ContentType("application/json").
		ToJSON(&resp).
		AddValidator(validateStatus).
		Fetch(ctx)
	if err != nil {
		return nil, fmt.Errorf("GetLabels — get confluence pageId %s labels err: %w", id, err)
	}
	var labels []string
	for _, label := range resp.Results {
		labels = append(labels, label.Name)
	}
	return labels, nil
}

// GetDescendantsWithContent возвращает страницы всех уровней с содержимым в формате storage.
func (c *confluence) GetDescendantsWithContent(ctx context.Context, id string) ([]PageInfo, error) {
	var pages []PageInfo
	for start := 0; ; {
		var resp searchPagesResponse
		err := c.request().
			BaseURL(c.baseUrl+"/search").
			Param("cql", "ancestor="+id).
			Param("expand", "body.storage").
			Param("limit", "25").
			Param("start", strconv.Itoa(start)).
			ToJSON(&resp).
			AddValidator(validateStatus).
			Fetch(ctx)
		if err != nil {
			return nil, fmt.Errorf("GetDescendantsWithContent pageId %s start %d: %w", id, start, err)
		}
		if resp.Results == nil {
			return nil, fmt.Errorf("GetDescendantsWithContent pageId %s: missing results at %d", id, start)
		}
		pages = append(pages, resp.Results...)
		if resp.Links.Next == "" {
			return pages, nil
		}
		if resp.Limit <= 0 || len(resp.Results) == 0 {
			return nil, fmt.Errorf("GetDescendantsWithContent pageId %s: invalid pagination at %d", id, start)
		}
		start += resp.Limit
	}
}

func (c *confluence) GetChildrenById(ctx context.Context, id string, limit int) ([]PageInfo, error) {
	var resp searchPagesResponse
	err := c.request().
		BaseURL(fmt.Sprintf("%s/%s/child/page", c.baseUrl, id)).
		Method(http.MethodGet).
		Param("limit", strconv.Itoa(limit)).
		ContentType("application/json").
		ToJSON(&resp).
		AddValidator(validateStatus).
		Fetch(ctx)
	if err != nil {
		return nil, fmt.Errorf("GetChildrenById — get confluence pageId %s children err: %w", id, err)
	}
	return resp.Results, nil
}

func (c *confluence) GetChildrenByIdRecursive(ctx context.Context, id string, limit int) ([]PageInfo, error) {
	var children []PageInfo
	childrenFirstLevel, err := c.GetChildrenById(ctx, id, limit)
	if err != nil {
		return nil, fmt.Errorf("GetChildrenByIdRecursive — get confluence pageId %s children first level err: %w", id, err)
	}
	for _, child := range childrenFirstLevel {
		childrenNextLevel, err := c.GetChildrenById(ctx, child.Id, limit)
		if err != nil {
			return nil, fmt.Errorf("GetChildrenByIdRecursive — get confluence pageId %s children next level err: %w", id, err)
		}
		children = append(children, child)
		if len(childrenNextLevel) == 0 {
			continue
		}
		recursiveChildren, err := c.GetChildrenByIdRecursive(ctx, child.Id, limit)
		if err != nil {
			return nil, fmt.Errorf("GetChildrenByIdRecursive — get confluence pageId %s children recursive level err: %w", id, err)
		}
		children = append(children, recursiveChildren...)
	}
	return children, nil
}

func (c *confluence) SetRestrictionUser(ctx context.Context, id, username, action string) error {
	// метод работает только в экспериментальном апи, поэтому делаем подмену
	baseUrl := strings.Replace(c.baseUrl, "/api/", "/experimental/", 1)
	err := c.request().
		BaseURL(fmt.Sprintf("%s/%s/restriction/byOperation/%s/user", baseUrl, id, action)).
		Method(http.MethodPut).
		Param("userName", username).
		ContentType("application/json").
		AddValidator(validateStatus).
		Fetch(ctx)
	if err != nil {
		return fmt.Errorf("SetRestrictionUser — set restriction '%s' with user '%s' on pageId %s err: %w", action, username, id, err)
	}
	return nil
}

func (c *confluence) SetRestrictionGroup(ctx context.Context, id, groupName, action string) error {
	// метод работает только в экспериментальном апи, поэтому делаем подмену
	baseUrl := strings.Replace(c.baseUrl, "/api/", "/experimental/", 1)
	err := c.request().
		BaseURL(fmt.Sprintf("%s/%s/restriction/byOperation/%s/group/%s", baseUrl, id, action, groupName)).
		Method(http.MethodPut).
		ContentType("application/json").
		AddValidator(validateStatus).
		Fetch(ctx)
	if err != nil {
		return fmt.Errorf("SetRestrictionGroup — set restriction '%s' with group '%s' on pageId %s err: %w", action, groupName, id, err)
	}
	return nil
}

func (c *confluence) SetRestrictionsForHFLabsOnly(ctx context.Context, id string) error {
	username, err := c.currentUsername(ctx)
	if err != nil {
		return err
	}
	err = c.SetRestrictionUser(ctx, id, username, "update")
	if err != nil {
		return err
	}
	err = c.SetRestrictionUser(ctx, id, username, "read")
	if err != nil {
		return err
	}
	err = c.SetRestrictionGroup(ctx, id, "hfl-conf-worker", "update")
	if err != nil {
		return err
	}
	err = c.SetRestrictionGroup(ctx, id, "hfl-conf-worker", "read")
	if err != nil {
		return err
	}
	return nil
}

func (c *confluence) GetRestrictionsById(ctx context.Context, id string) (Restrictions, error) {
	var restrictions Restrictions
	err := c.request().
		BaseURL(fmt.Sprintf("%s/%s/restriction/byOperation", c.baseUrl, id)).
		Method(http.MethodGet).
		ContentType("application/json").
		ToJSON(&restrictions).
		AddValidator(validateStatus).
		Fetch(ctx)
	if err != nil {
		return restrictions, fmt.Errorf("GetRestrictionsById — get confluence pageId %s restrictions err: %w", id, err)
	}
	return restrictions, nil
}

func (c *confluence) GetRestrictionByOperationById(ctx context.Context, id, operation string) (RestrictionByOperation, error) {
	var restrictions RestrictionByOperation
	err := c.request().
		BaseURL(fmt.Sprintf("%s/%s/restriction/byOperation/%s", c.baseUrl, id, operation)).
		Method(http.MethodGet).
		ContentType("application/json").
		ToJSON(&restrictions).
		AddValidator(validateStatus).
		Fetch(ctx)
	if err != nil {
		return restrictions, fmt.Errorf("GetRestrictionByOperationById — get confluence pageId %s restrictions err: %w", id, err)
	}
	return restrictions, nil
}

func (c *confluence) GetAttachments(ctx context.Context, pageID string) ([]Attachment, error) {
	const limit = 100

	var attachments []Attachment
	for start := 0; ; {
		var resp AttachmentResponse
		err := c.request().
			BaseURL(fmt.Sprintf("%s/%s/child/attachment", c.baseUrl, pageID)).
			Param("expand", "version").
			Method(http.MethodGet).
			Param("start", strconv.Itoa(start)).
			Param("limit", strconv.Itoa(limit)).
			ToJSON(&resp).
			AddValidator(validateStatus).
			Fetch(ctx)
		if err != nil {
			return nil, fmt.Errorf("GetAttachments pageId %s: %w", pageID, err)
		}
		attachments = append(attachments, resp.Results...)

		pageSize := resp.Size
		if pageSize == 0 {
			break
		}

		pageLimit := resp.Limit
		if pageLimit <= 0 {
			pageLimit = limit
		}
		if pageSize < pageLimit {
			break
		}
		start += pageSize
	}
	return attachments, nil
}

func (c *confluence) DownloadAttachment(ctx context.Context, attachment Attachment) ([]byte, error) {
	downloadURL, err := c.attachmentDownloadURL(attachment)
	if err != nil {
		return nil, fmt.Errorf("DownloadAttachment attachmentId %s title %s: %w", attachment.ID, attachment.Title, err)
	}

	var buf bytes.Buffer
	err = c.request().
		BaseURL(downloadURL).
		Method(http.MethodGet).
		ToBytesBuffer(&buf).
		AddValidator(validateStatus).
		Fetch(ctx)
	if err != nil {
		return nil, fmt.Errorf("DownloadAttachment attachmentId %s title %s: %w", attachment.ID, attachment.Title, err)
	}
	return buf.Bytes(), nil
}

func (c *confluence) CopyAttachments(ctx context.Context, sourcePageID, targetPageID string) error {
	sourceAttachments, err := c.GetAttachments(ctx, sourcePageID)
	if err != nil {
		return fmt.Errorf("CopyAttachments sourcePageId %s targetPageId %s: %w", sourcePageID, targetPageID, err)
	}
	targetAttachments, err := c.GetAttachments(ctx, targetPageID)
	if err != nil {
		return fmt.Errorf("CopyAttachments sourcePageId %s targetPageId %s: %w", sourcePageID, targetPageID, err)
	}

	targetByTitle := make(map[string]Attachment, len(targetAttachments))
	for _, attachment := range targetAttachments {
		targetByTitle[attachment.Title] = attachment
	}

	for _, attachment := range sourceAttachments {
		data, err := c.DownloadAttachment(ctx, attachment)
		if err != nil {
			return fmt.Errorf("CopyAttachments download sourcePageId %s attachmentId %s title %s: %w", sourcePageID, attachment.ID, attachment.Title, err)
		}

		if targetAttachment, ok := targetByTitle[attachment.Title]; ok {
			err = c.UpdateAttachment(ctx, targetPageID, targetAttachment.ID, attachment.Title, data)
		} else {
			err = c.CreateAttachment(ctx, targetPageID, attachment.Title, data)
		}
		if err != nil {
			return fmt.Errorf("CopyAttachments upload targetPageId %s title %s: %w", targetPageID, attachment.Title, err)
		}
	}
	return nil
}

func (c *confluence) attachmentDownloadURL(attachment Attachment) (string, error) {
	if attachment.Links.Download == "" {
		return "", fmt.Errorf("download link is empty")
	}

	baseURL, err := url.Parse(c.baseUrl)
	if err != nil {
		return "", err
	}
	downloadURL, err := url.Parse(attachment.Links.Download)
	if err != nil {
		return "", err
	}
	// Не отправляем токен Confluence на сторонний адрес из ссылки на вложение.
	resolved := baseURL.ResolveReference(downloadURL)
	if resolved.Scheme != baseURL.Scheme || !strings.EqualFold(resolved.Host, baseURL.Host) {
		return "", fmt.Errorf("attachment download URL has a different origin")
	}
	return resolved.String(), nil
}

func (c *confluence) CreateAttachment(ctx context.Context, pageID, title string, data []byte) error {
	return c.uploadAttachment(ctx, fmt.Sprintf("%s/%s/child/attachment", c.baseUrl, pageID), title, data)
}

func (c *confluence) UpdateAttachment(ctx context.Context, pageID, attachmentID, title string, data []byte) error {
	return c.uploadAttachment(ctx, fmt.Sprintf("%s/%s/child/attachment/%s/data", c.baseUrl, pageID, attachmentID), title, data)
}

func (c *confluence) uploadAttachment(ctx context.Context, uploadURL, title string, data []byte) error {
	return c.request().
		BaseURL(uploadURL).
		Method(http.MethodPost).
		Header("X-Atlassian-Token", "no-check").
		Config(requests.BodyMultipart("", func(multi *multipart.Writer) error {
			file, err := multi.CreateFormFile("file", title)
			if err != nil {
				return err
			}
			_, err = io.Copy(file, bytes.NewReader(data))
			return err
		})).
		AddValidator(validateStatus).
		Fetch(ctx)
}

// GetPagesByText ищет в контенте и заголовке. Пустой ключ пространства ищет среди всех
func (c *confluence) GetPagesByText(ctx context.Context, text, spaceKey string, limit int) ([]PageInfo, error) {
	if limit <= 0 {
		return nil, fmt.Errorf("GetPagesByText: limit must be positive")
	}
	escape := strings.NewReplacer(`\`, `\\`, `"`, `\"`)
	cql := fmt.Sprintf(`type="page" AND text~"%s"`, escape.Replace(text))
	if spaceKey != "" {
		cql = fmt.Sprintf(`space="%s" AND %s`, escape.Replace(spaceKey), cql)
	}
	var resp searchPagesResponse
	err := c.request().
		BaseURL(fmt.Sprintf("%s/search", c.baseUrl)).
		Method(http.MethodGet).
		Param("cql", cql).
		Param("expand", "space").
		Param("limit", strconv.Itoa(limit)).
		ContentType("application/json").
		ToJSON(&resp).
		AddValidator(validateStatus).
		Fetch(ctx)
	if err != nil {
		return nil, fmt.Errorf("GetPagesByText: search confluence pages: %w", err)
	}
	return resp.Results[:min(len(resp.Results), limit)], nil
}
