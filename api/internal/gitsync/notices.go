package gitsync

import (
	"fmt"
	"strings"
	"time"

	"github.com/joaoteixeira10/orbit/api/internal/inbox"
	"github.com/joaoteixeira10/orbit/api/internal/models"
)

// What a sync brings in, told to people: a new issue to the workspace's
// members (the "Issues from git" kind, bell only unless they choose more),
// and an issue newly assigned to someone on the forge to them (the
// "Assigned to you" kind, as an assignment made in Orbit); each also a line
// in the workspace's Activity. Not on a list's first sync (its existing
// issues aren't news), and only for issues opened after the list was
// linked.

// noticeCtx is what one sync's notices need, read once.
type noticeCtx struct {
	ws      models.Workspace
	forge   string            // GitHub, Gitea, GitLab
	members map[string]bool   // workspace member ids
	muted   map[string]bool   // members who muted the workspace
	names   map[string]string // member id → display name
}

func (e *Engine) noticeContext(link models.GitLink, kind string) *noticeCtx {
	if e.Inbox == nil || link.SyncedAt == nil {
		return nil // no inbox (tests, tools), or the list's first sync
	}
	n := &noticeCtx{members: map[string]bool{}, muted: map[string]bool{}, names: map[string]string{}}
	e.db.Select("id", "name").First(&n.ws, "id = ?", link.WorkspaceID)
	switch kind {
	case KindGitHub:
		n.forge = "GitHub"
	case KindGitLab:
		n.forge = "GitLab"
	default:
		n.forge = "Gitea"
	}
	var ms []models.WorkspaceMember
	e.db.Where("workspace_id = ?", link.WorkspaceID).Find(&ms)
	ids := make([]string, 0, len(ms))
	for _, m := range ms {
		n.members[m.UserID], n.muted[m.UserID] = true, m.Muted
		ids = append(ids, m.UserID)
	}
	var us []models.User
	e.db.Select("id", "username", "display_name").Where("id IN ?", ids).Find(&us)
	for _, u := range us {
		n.names[u.ID] = u.DisplayName
		if n.names[u.ID] == "" {
			n.names[u.ID] = u.Username
		}
	}
	return n
}

func taskLinkOf(t models.Task) string {
	return fmt.Sprintf("/w/%s/tasks/%s?task=%s", t.WorkspaceID, t.ListID, t.ID)
}

// noticeIssue tells what one pulled issue brought: opened (a new task) and
// people newly assigned on the forge (not in before). author is the member
// who opened it ("" when it's no member).
func (e *Engine) noticeIssue(n *noticeCtx, link models.GitLink, t models.Task, is Issue, fresh bool, before []string, author string) {
	if n == nil || t.CompletedAt != nil {
		return
	}
	login := ""
	if is.User != nil {
		login = is.User.Login
	}
	// assigned on the forge: those among the task's assignees now who weren't
	had := map[string]bool{author: author != ""}
	for _, id := range before {
		had[id] = true
	}
	var assigned []string
	for _, id := range t.AssigneeList() {
		if !had[id] && n.members[id] {
			assigned = append(assigned, id)
			e.Inbox.Notify(inbox.Message{
				UserID: id, Kind: inbox.Assigned, Verb: "git_assigned", WorkspaceID: t.WorkspaceID,
				Params: map[string]any{"forge": n.forge, "title": t.Title, "ws": n.ws.Name, "task": t.ID},
				Link:   taskLinkOf(t),
			})
		}
	}
	// opened: a new task for an issue opened after the list was linked
	if !fresh || is.CreatedAt.IsZero() || is.CreatedAt.Before(link.CreatedAt.Add(-time.Minute)) {
		return
	}
	who := login
	if author != "" {
		who = n.names[author]
	}
	if who == "" {
		who = n.forge
	}
	title := fmt.Sprintf("#%d %s", is.Number, t.Title)
	feedTitle := title
	if author == "" && login != "" {
		feedTitle = title + " (@" + login + ")"
	}
	e.db.Create(&models.Activity{WorkspaceID: t.WorkspaceID, ActorID: author, Verb: "issue_opened", Title: truncate(feedTitle, 300), Link: taskLinkOf(t)})
	skip := map[string]bool{author: true}
	for _, id := range assigned {
		skip[id] = true // told of it as assigned
	}
	for id := range n.members {
		if skip[id] || n.muted[id] {
			continue
		}
		e.Inbox.Notify(inbox.Message{
			UserID: id, Kind: inbox.Git, Verb: "git_issue", WorkspaceID: t.WorkspaceID, ActorID: author,
			Params: map[string]any{"actor": who, "forge": n.forge, "title": title, "repo": link.Owner + "/" + link.Repo, "ws": n.ws.Name, "task": t.ID},
			Link:   taskLinkOf(t), Group: strings.Join([]string{"git", link.ID}, ":"),
		})
	}
}
