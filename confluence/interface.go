package confluence

import "context"

type ApiConfluence interface {
	GetPageById(ctx context.Context, id string) (PageInfo, error)
	GetContentById(ctx context.Context, id string) (string, error)
	GetVersionById(ctx context.Context, id string) (VersionResponse, error)
	GetPagesByName(ctx context.Context, name, spaceKey string) ([]PageInfo, error)
	GetPagesByIncludedName(ctx context.Context, name, spaceKey string) ([]PageInfo, error)
	GetPagesByText(ctx context.Context, text, spaceKey string, limit int) ([]PageInfo, error)
	GetChildPageByName(ctx context.Context, parentPageId, name string) (PageInfo, bool, error)

	GetUserByUsername(ctx context.Context, username string) (*User, error)
	GetUserByKey(ctx context.Context, key string) (*User, error)

	GetChildrenById(ctx context.Context, id string, limit int) ([]PageInfo, error)
	GetDescendantsWithContent(ctx context.Context, id string) ([]PageInfo, error)
	GetChildrenByIdRecursive(ctx context.Context, id string, limit int) ([]PageInfo, error)

	CreatePage(ctx context.Context, name, spaceKey, content string, parentPageId string) (string, error)
	CreatePageWithHash(ctx context.Context, name, spaceKey, content, parentPageId string) (string, error)

	AddLabelById(ctx context.Context, id, label string) error
	GetLabelsById(ctx context.Context, id string) ([]string, error)

	UpdatePageById(ctx context.Context, id string, content string, reCreate bool) error
	UpdatePageByIdWithVersion(ctx context.Context, id, title, content string, version int) error
	UpdatePageByIdWithCheck(ctx context.Context, id string, content string, reCreate bool) error
	UpdatePageTitle(ctx context.Context, id, title string) error
	UpdatePageParentById(ctx context.Context, id, parentId string) error

	SetRestrictionUser(ctx context.Context, id, username, action string) error
	SetRestrictionGroup(ctx context.Context, id, groupName, action string) error
	SetRestrictionsForHFLabsOnly(ctx context.Context, id string) error

	GetRestrictionsById(ctx context.Context, id string) (Restrictions, error)
	GetRestrictionByOperationById(ctx context.Context, id, operation string) (RestrictionByOperation, error)

	GetAttachments(ctx context.Context, pageID string) ([]Attachment, error)
	DownloadAttachment(ctx context.Context, attachment Attachment) ([]byte, error)
	CreateAttachment(ctx context.Context, pageID, title string, data []byte) error
	UpdateAttachment(ctx context.Context, pageID, attachmentID, title string, data []byte) error
	CopyAttachments(ctx context.Context, sourcePageID, targetPageID string) error
}
