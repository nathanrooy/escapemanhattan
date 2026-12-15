package github

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

const baseBranch = "main"
const apiBase = "https://api.github.com"

type Client struct {
	Token      string
	Repo       string // "owner/repo"
	HTTPClient *http.Client
}

// request for CreateSubmissionPR
type PRRequest struct {
	BranchName    string
	FilePath      string
	FileContent   []byte
	CommitMessage string
	Title         string
	Body          string
}

// result of CreateSubmissionPR
type PRResult struct {
	Number int    `json:"number"`
	URL    string `json:"html_url"`
	Branch string `json:"branch"`
}

func (c *Client) httpClient() *http.Client {
	if c.HTTPClient != nil {
		return c.HTTPClient
	}
	return &http.Client{Timeout: 20 * time.Second}
}

// munge json for github api
func (c *Client) doJSON(ctx context.Context, method, path string, reqBody any, respOut any) error {
	var bodyReader io.Reader
	if reqBody != nil {
		b, err := json.Marshal(reqBody)
		if err != nil {
			return err
		}
		bodyReader = bytes.NewReader(b)
	}

	// start building the request
	req, err := http.NewRequestWithContext(ctx, method, apiBase+path, bodyReader)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+c.Token)
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("X-GitHub-Api-Version", "2022-11-28")
	req.Header.Set("User-Agent", "escapemanhattan-submit")
	if reqBody != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	// execute the request
	resp, err := c.httpClient().Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	// read response body
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 2*1024*1024))
	if err != nil {
		return err
	}

	// fail on non-200
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("github %s %s (HTTP %d): %s", method, path, resp.StatusCode, strings.TrimSpace(string(raw)))
	}

	// unmarshal response
	if respOut != nil && len(raw) > 0 {
		if err := json.Unmarshal(raw, respOut); err != nil {
			return fmt.Errorf("decoding github response: %w", err)
		}
	}
	return nil
}

// create a new branch from main -> commit FileContent at FilePath -> open
// a pull request against main.
func (c *Client) CreateSubmissionPR(ctx context.Context, pr PRRequest) (PRResult, error) {
	if c.Token == "" || c.Repo == "" {
		return PRResult{}, errors.New("GITHUB_TOKEN and GITHUB_REPO must be set")
	}

	// step 1 - get the latest SHA of main
	var refResp struct {
		Object struct {
			SHA string `json:"sha"`
		} `json:"object"`
	}
	if err := c.doJSON(ctx, http.MethodGet, fmt.Sprintf("/repos/%s/git/ref/heads/%s", c.Repo, baseBranch), nil, &refResp); err != nil {
		return PRResult{}, fmt.Errorf("fetch base ref: %w", err)
	}

	// step 2 - create the new branch
	if err := c.doJSON(ctx, http.MethodPost, fmt.Sprintf("/repos/%s/git/refs", c.Repo), map[string]string{
		"ref": "refs/heads/" + pr.BranchName,
		"sha": refResp.Object.SHA,
	}, nil); err != nil {
		return PRResult{}, fmt.Errorf("create branch: %w", err)
	}

	// step 3 - commit submission json to the new branch
	contentPayload := map[string]any{
		"message": pr.CommitMessage,
		"content": base64.StdEncoding.EncodeToString(pr.FileContent),
		"branch":  pr.BranchName,
	}
	if err := c.doJSON(ctx, http.MethodPut, fmt.Sprintf("/repos/%s/contents/%s", c.Repo, pr.FilePath), contentPayload, nil); err != nil {
		return PRResult{}, fmt.Errorf("commit file: %w", err)
	}

	// step 4 - open the pull request
	var created struct {
		Number  int    `json:"number"`
		HTMLURL string `json:"html_url"`
	}
	if err := c.doJSON(ctx, http.MethodPost, fmt.Sprintf("/repos/%s/pulls", c.Repo), map[string]string{
		"title": pr.Title,
		"head":  pr.BranchName,
		"base":  baseBranch,
		"body":  pr.Body,
	}, &created); err != nil {
		return PRResult{}, fmt.Errorf("failed to open pull request: %w", err)
	}

	// success!
	return PRResult{
		Number: created.Number,
		URL:    created.HTMLURL,
		Branch: pr.BranchName,
	}, nil
}
