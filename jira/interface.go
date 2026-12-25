package jira

import "context"

type ApiJira interface {
	SearchTasks(ctx context.Context, query string, pageSize, offset int, fields ...string) (SearchResponse, error)
	SearchAllTasks(ctx context.Context, query string, fields ...string) ([]IssueJira, error)
	GetIssueById(ctx context.Context, issueId string, fields ...string) (IssueJira, error)

	GetIssueComments(ctx context.Context, issueKey string) ([]IssueComment, error)
	GetIssueWatchers(ctx context.Context, issueKey string) ([]JiraUser, error)
	GetIssueChangelog(ctx context.Context, issueId string) ([]ChangeLog, error)
	GetProjectVersions(ctx context.Context, projectKey string) ([]ProjectVersion, error)
	GetUserByKey(ctx context.Context, userKey string) (JiraUser, error)
	GetUserByUsername(ctx context.Context, username string) (JiraUser, error)
	SearchUsers(ctx context.Context, username string, maxResults int) ([]JiraUser, error)
	GetFields(ctx context.Context) ([]IssueField, error)
	GetIssueTypeMeta(ctx context.Context, projectKey, issueTypeId string) (*IssueTypeMeta, error)

	GetJiraProjects(ctx context.Context) ([]JiraProject, error)
	GetJiraProjectComponents(ctx context.Context, projectKey string) ([]JiraComponent, error)

	CreateIssueFromMap(ctx context.Context, req map[string]any) (CreatedIssueResponse, error)
	CreateIssue(ctx context.Context, req FieldsIssue) (CreatedIssueResponse, error)

	UpdateIssueFromMap(ctx context.Context, issueKey string, req map[string]any) error
	UpdateIssue(ctx context.Context, issueKey string, req FieldsIssue) error
	UpdateIssueAssignee(ctx context.Context, issueKey string, assigneeName string) error

	AddLabel(ctx context.Context, issueKey string, label string) error

	CommentIssue(ctx context.Context, issueKey, comment string) error
	CommentIssueWithVisibility(ctx context.Context, issueKey, comment string, visibility CommentVisibility) error

	// TransitionIssue is a low-level transition method by transition ID.
	TransitionIssue(ctx context.Context, issueKey, transitionID string) error
	// TransitionIssueWithComment is a low-level transition method that adds a comment in the same Jira request.
	TransitionIssueWithComment(ctx context.Context, issueKey, transitionID, comment string) error
	// TransitionToStatus is a high-level transition method by target status ID.
	TransitionToStatus(ctx context.Context, issueKey, targetStatusId string) error

	GetKanbanBoard(ctx context.Context, boardId int) (KanbanBoard, error)
}
