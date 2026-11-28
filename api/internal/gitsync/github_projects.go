package gitsync

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
)

// GitHub's project boards (Projects, the newer kind) are reached only
// through its GraphQL API. A board linked to the repository is picked by its
// number; its columns are the options of its "Status" field (their ids are
// the column keys), and moving an issue sets that field on the issue's item
// in the board (adding the issue to the board first if it isn't there).
// The token needs the "project" scope (read:project to only read).

// statusField is the field whose options are a GitHub board's columns.
const statusField = "Status"

// graphqlURL is GitHub's GraphQL endpoint: api.github.com/graphql, or
// <host>/api/graphql on GitHub Enterprise.
func (c *Client) graphqlURL() string {
	root := apiRoot(c.base, c.kind)
	if strings.HasSuffix(root, "/api/v3") {
		return strings.TrimSuffix(root, "/api/v3") + "/api/graphql"
	}
	return root + "/graphql"
}

// graphql runs one GraphQL query (or mutation) on GitHub and decodes its
// data into out.
func (c *Client) graphql(ctx context.Context, query string, vars map[string]any, out any) error {
	b, err := json.Marshal(map[string]any{"query": query, "variables": vars})
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, "POST", c.graphqlURL(), bytes.NewReader(b))
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+c.token)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer func() { _ = resp.Body.Close() }()
	data, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if err != nil {
		return err
	}
	var env struct {
		Data   json.RawMessage `json:"data"`
		Errors []struct {
			Type    string `json:"type"`
			Message string `json:"message"`
		} `json:"errors"`
		Message string `json:"message"` // a REST-style error (bad credentials)
	}
	_ = json.Unmarshal(data, &env)
	if resp.StatusCode >= 300 {
		return &APIError{Status: resp.StatusCode, Message: strings.TrimSpace(env.Message)}
	}
	if len(env.Errors) > 0 {
		msg := env.Errors[0].Message
		if env.Errors[0].Type == "INSUFFICIENT_SCOPES" || strings.Contains(msg, "scope") {
			return &APIError{Status: http.StatusForbidden, Message: "the GitHub token needs the \"project\" scope for project boards: " + msg}
		}
		return &APIError{Status: http.StatusBadGateway, Message: msg}
	}
	if out == nil || len(env.Data) == 0 {
		return nil
	}
	return json.Unmarshal(env.Data, out)
}

// ghProjects lists the open boards linked to a repository (ID: the board's
// number).
func (c *Client) ghProjects(ctx context.Context, owner, repo string) ([]Project, error) {
	var out struct {
		Repository struct {
			ProjectsV2 struct {
				Nodes []struct {
					Number int64  `json:"number"`
					Title  string `json:"title"`
					Closed bool   `json:"closed"`
				} `json:"nodes"`
			} `json:"projectsV2"`
		} `json:"repository"`
	}
	const q = `query($owner: String!, $repo: String!) {
  repository(owner: $owner, name: $repo) {
    projectsV2(first: 50) { nodes { number title closed } }
  }
}`
	if err := c.graphql(ctx, q, map[string]any{"owner": owner, "repo": repo}, &out); err != nil {
		return nil, err
	}
	ps := []Project{}
	for _, p := range out.Repository.ProjectsV2.Nodes {
		if !p.Closed {
			ps = append(ps, Project{ID: p.Number, Title: p.Title, State: "open"})
		}
	}
	return ps, nil
}

// ghBoard is a board's id, its Status field's id and options (the columns).
type ghBoard struct {
	ID      string
	FieldID string
	Columns []Column
}

func (c *Client) ghBoard(ctx context.Context, owner, repo string, number int64) (ghBoard, error) {
	var out struct {
		Repository struct {
			ProjectV2 *struct {
				ID    string `json:"id"`
				Field *struct {
					ID      string `json:"id"`
					Options []struct {
						ID   string `json:"id"`
						Name string `json:"name"`
					} `json:"options"`
				} `json:"field"`
			} `json:"projectV2"`
		} `json:"repository"`
	}
	const q = `query($owner: String!, $repo: String!, $number: Int!, $field: String!) {
  repository(owner: $owner, name: $repo) {
    projectV2(number: $number) {
      id
      field(name: $field) { ... on ProjectV2SingleSelectField { id options { id name } } }
    }
  }
}`
	if err := c.graphql(ctx, q, map[string]any{"owner": owner, "repo": repo, "number": number, "field": statusField}, &out); err != nil {
		return ghBoard{}, err
	}
	p := out.Repository.ProjectV2
	if p == nil {
		return ghBoard{}, &APIError{Status: http.StatusNotFound, Message: "that project board isn't linked to the repository"}
	}
	if p.Field == nil || p.Field.ID == "" {
		return ghBoard{}, &APIError{Status: http.StatusBadRequest, Message: "that project board has no \"Status\" field to use as its columns"}
	}
	b := ghBoard{ID: p.ID, FieldID: p.Field.ID}
	for i, o := range p.Field.Options {
		b.Columns = append(b.Columns, Column{ID: int64(i + 1), Key: o.ID, Title: o.Name, Sorting: int64(i)})
	}
	return b, nil
}

// ghPositions is where each of the repository's issues (and pull requests)
// on a board is: its number → the Status option's id ("" without one).
func (c *Client) ghPositions(ctx context.Context, owner, repo string, number int64) (map[int64]string, error) {
	const q = `query($owner: String!, $repo: String!, $number: Int!, $field: String!, $after: String) {
  repository(owner: $owner, name: $repo) {
    projectV2(number: $number) {
      items(first: 100, after: $after) {
        pageInfo { hasNextPage endCursor }
        nodes {
          fieldValueByName(name: $field) { ... on ProjectV2ItemFieldSingleSelectValue { optionId } }
          content {
            ... on Issue { number repository { nameWithOwner } }
            ... on PullRequest { number repository { nameWithOwner } }
          }
        }
      }
    }
  }
}`
	pos := map[int64]string{}
	var after any
	for page := 0; page < 50; page++ {
		var out struct {
			Repository struct {
				ProjectV2 *struct {
					Items struct {
						PageInfo struct {
							HasNextPage bool   `json:"hasNextPage"`
							EndCursor   string `json:"endCursor"`
						} `json:"pageInfo"`
						Nodes []struct {
							FieldValueByName *struct {
								OptionID string `json:"optionId"`
							} `json:"fieldValueByName"`
							Content *struct {
								Number     int64 `json:"number"`
								Repository struct {
									NameWithOwner string `json:"nameWithOwner"`
								} `json:"repository"`
							} `json:"content"`
						} `json:"nodes"`
					} `json:"items"`
				} `json:"projectV2"`
			} `json:"repository"`
		}
		vars := map[string]any{"owner": owner, "repo": repo, "number": number, "field": statusField, "after": after}
		if err := c.graphql(ctx, q, vars, &out); err != nil {
			return nil, err
		}
		p := out.Repository.ProjectV2
		if p == nil {
			return nil, &APIError{Status: http.StatusNotFound, Message: "that project board isn't linked to the repository"}
		}
		for _, n := range p.Items.Nodes {
			// a board can hold other repositories' issues and draft notes: only this one's
			if n.Content == nil || n.Content.Number == 0 || !strings.EqualFold(n.Content.Repository.NameWithOwner, owner+"/"+repo) {
				continue
			}
			opt := ""
			if n.FieldValueByName != nil {
				opt = n.FieldValueByName.OptionID
			}
			pos[n.Content.Number] = opt
		}
		if !p.Items.PageInfo.HasNextPage {
			break
		}
		after = p.Items.PageInfo.EndCursor
	}
	return pos, nil
}

// ghMove sets an issue's Status on a board to the option (column key),
// adding the issue to the board when it isn't on it.
func (c *Client) ghMove(ctx context.Context, owner, repo string, number, issueNumber int64, option string) error {
	b, err := c.ghBoard(ctx, owner, repo, number)
	if err != nil {
		return err
	}
	var out struct {
		Repository struct {
			IssueOrPullRequest *struct {
				ID           string `json:"id"`
				ProjectItems struct {
					Nodes []struct {
						ID      string `json:"id"`
						Project struct {
							ID string `json:"id"`
						} `json:"project"`
					} `json:"nodes"`
				} `json:"projectItems"`
			} `json:"issueOrPullRequest"`
		} `json:"repository"`
	}
	const q = `query($owner: String!, $repo: String!, $issue: Int!) {
  repository(owner: $owner, name: $repo) {
    issueOrPullRequest(number: $issue) {
      ... on Issue { id projectItems(first: 50) { nodes { id project { id } } } }
      ... on PullRequest { id projectItems(first: 50) { nodes { id project { id } } } }
    }
  }
}`
	if err := c.graphql(ctx, q, map[string]any{"owner": owner, "repo": repo, "issue": issueNumber}, &out); err != nil {
		return err
	}
	is := out.Repository.IssueOrPullRequest
	if is == nil || is.ID == "" {
		return &APIError{Status: http.StatusNotFound, Message: "issue #" + strconv.FormatInt(issueNumber, 10) + " not found"}
	}
	item := ""
	for _, n := range is.ProjectItems.Nodes {
		if n.Project.ID == b.ID {
			item = n.ID
		}
	}
	if item == "" {
		var added struct {
			AddProjectV2ItemByID struct {
				Item struct {
					ID string `json:"id"`
				} `json:"item"`
			} `json:"addProjectV2ItemById"`
		}
		const m = `mutation($project: ID!, $content: ID!) {
  addProjectV2ItemById(input: {projectId: $project, contentId: $content}) { item { id } }
}`
		if err := c.graphql(ctx, m, map[string]any{"project": b.ID, "content": is.ID}, &added); err != nil {
			return err
		}
		if item = added.AddProjectV2ItemByID.Item.ID; item == "" {
			return errors.New("github: the issue couldn't be added to the board")
		}
	}
	const m = `mutation($project: ID!, $item: ID!, $field: ID!, $option: String!) {
  updateProjectV2ItemFieldValue(input: {projectId: $project, itemId: $item, fieldId: $field, value: {singleSelectOptionId: $option}}) { projectV2Item { id } }
}`
	if err := c.graphql(ctx, m, map[string]any{"project": b.ID, "item": item, "field": b.FieldID, "option": option}, nil); err != nil {
		return fmt.Errorf("github: moving #%d on the board: %w", issueNumber, err)
	}
	return nil
}
