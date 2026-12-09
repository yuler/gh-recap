package model

import "time"

// SchemaVersion is the current --json contract version. Bump only on breaking
// JSON changes; Agents should read this field before relying on new shapes.
const SchemaVersion = 1

// Recap is the top-level structured output of gh-recap.
type Recap struct {
	SchemaVersion int            `json:"schema_version"`
	User          string         `json:"user"`
	From          time.Time      `json:"from"`
	To            time.Time      `json:"to"`
	Timezone      string         `json:"timezone"`
	Summary       Summary        `json:"summary"`
	Repos         []RepoActivity `json:"repos"`
	Warnings      []string       `json:"warnings,omitempty"`
}

// Summary holds aggregate counters across all repositories.
type Summary struct {
	ActiveRepos   int `json:"active_repos"`
	PRsAuthored   int `json:"prs_authored"`
	PRsMerged     int `json:"prs_merged"`
	PRsReviewed   int `json:"prs_reviewed"`
	PRCommits     int `json:"pr_commits"`
	DirectCommits int `json:"direct_commits"`
	Issues        int `json:"issues"`
	Releases      int `json:"releases"`
	Additions     int `json:"additions"`
	Deletions     int `json:"deletions"`
}

// RepoActivity groups all activities belonging to a single repository.
type RepoActivity struct {
	NameWithOwner string           `json:"repo"`
	URL           string           `json:"url"`
	IsPrivate     bool             `json:"is_private"`
	PullRequests  []PullRequest    `json:"pull_requests,omitempty"`
	Reviews       []ReviewActivity `json:"reviews,omitempty"`
	DirectCommits []Commit         `json:"direct_commits,omitempty"`
	Issues        []Issue          `json:"issues,omitempty"`
	Releases      []Release        `json:"releases,omitempty"`
}

// PullRequest represents an authored or merged PR within the time window.
type PullRequest struct {
	Number       int        `json:"number"`
	Title        string     `json:"title"`
	State        string     `json:"state"`
	URL          string     `json:"url"`
	CreatedAt    time.Time  `json:"created_at"`
	MergedAt     *time.Time `json:"merged_at,omitempty"`
	UpdatedAt    time.Time  `json:"updated_at"`
	Additions    int        `json:"additions"`
	Deletions    int        `json:"deletions"`
	ChangedFiles int        `json:"changed_files"`
	CommitCount  int        `json:"commit_count"`
	Body         string     `json:"body,omitempty"`
	Commits      []Commit   `json:"commits,omitempty"`
	Files        []string   `json:"files,omitempty"`
}

// ReviewActivity represents a PR review submitted by the user.
type ReviewActivity struct {
	PRNumber    int       `json:"pr_number"`
	PRTitle     string    `json:"pr_title"`
	PRURL       string    `json:"pr_url"`
	PRAuthor    string    `json:"pr_author,omitempty"`
	State       string    `json:"state"`
	SubmittedAt time.Time `json:"submitted_at"`
}

// Commit represents a git commit (either inside a PR or pushed directly).
type Commit struct {
	SHA         string    `json:"sha"`
	Message     string    `json:"message"`
	URL         string    `json:"url,omitempty"`
	CommittedAt time.Time `json:"committed_at"`
	Additions   int       `json:"additions,omitempty"`
	Deletions   int       `json:"deletions,omitempty"`
	Files       []string  `json:"files,omitempty"`
}

// Issue represents an issue created by the user.
type Issue struct {
	Number    int       `json:"number"`
	Title     string    `json:"title"`
	State     string    `json:"state"`
	URL       string    `json:"url"`
	CreatedAt time.Time `json:"created_at"`
}

// Release represents a GitHub release published in an active repository.
type Release struct {
	TagName      string    `json:"tag_name"`
	Name         string    `json:"name,omitempty"`
	URL          string    `json:"url"`
	PublishedAt  time.Time `json:"published_at"`
	IsPrerelease bool      `json:"is_prerelease,omitempty"`
}

// ShortSHA returns the 7-character abbreviated commit SHA.
func (c Commit) ShortSHA() string {
	if len(c.SHA) > 7 {
		return c.SHA[:7]
	}
	return c.SHA
}

// ComputeSummary populates Summary counters from Repos.
func (r *Recap) ComputeSummary() {
	var s Summary
	s.ActiveRepos = len(r.Repos)
	for _, repo := range r.Repos {
		s.PRsAuthored += len(repo.PullRequests)
		for _, pr := range repo.PullRequests {
			if pr.State == "MERGED" {
				s.PRsMerged++
			}
			if pr.CommitCount > 0 {
				s.PRCommits += pr.CommitCount
			} else {
				s.PRCommits += len(pr.Commits)
			}
			s.Additions += pr.Additions
			s.Deletions += pr.Deletions
		}
		s.PRsReviewed += len(repo.Reviews)
		s.DirectCommits += len(repo.DirectCommits)
		for _, c := range repo.DirectCommits {
			s.Additions += c.Additions
			s.Deletions += c.Deletions
		}
		s.Issues += len(repo.Issues)
		s.Releases += len(repo.Releases)
	}
	r.Summary = s
}
