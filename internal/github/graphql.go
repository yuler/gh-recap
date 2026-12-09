package github

import (
	"fmt"
	"time"
)

// GraphQL response types
type gqlRepo struct {
	NameWithOwner string `json:"nameWithOwner"`
	URL           string `json:"url"`
	IsPrivate     bool   `json:"isPrivate"`
}

type gqlPullRequest struct {
	Number       int        `json:"number"`
	Title        string     `json:"title"`
	State        string     `json:"state"`
	URL          string     `json:"url"`
	CreatedAt    time.Time  `json:"createdAt"`
	MergedAt     *time.Time `json:"mergedAt"`
	UpdatedAt    time.Time  `json:"updatedAt"`
	Additions    int        `json:"additions"`
	Deletions    int        `json:"deletions"`
	ChangedFiles int        `json:"changedFiles"`
	Body         string     `json:"body"`
	MergeCommit  *struct {
		OID string `json:"oid"`
	} `json:"mergeCommit"`
	Commits struct {
		TotalCount int `json:"totalCount"`
		Nodes      []struct {
			Commit struct {
				OID             string    `json:"oid"`
				MessageHeadline string    `json:"messageHeadline"`
				CommittedDate   time.Time `json:"committedDate"`
				URL             string    `json:"url"`
			} `json:"commit"`
		} `json:"nodes"`
	} `json:"commits"`
	Files struct {
		Nodes []struct {
			Path string `json:"path"`
		} `json:"nodes"`
	} `json:"files"`
}

type gqlSearchPR struct {
	gqlPullRequest
	Repository gqlRepo `json:"repository"`
}

type gqlContributionsCollection struct {
	CommitContributionsByRepository []struct {
		Repository    gqlRepo `json:"repository"`
		Contributions struct {
			TotalCount int `json:"totalCount"`
		} `json:"contributions"`
	} `json:"commitContributionsByRepository"`
	PullRequestContributionsByRepository []struct {
		Repository    gqlRepo `json:"repository"`
		Contributions struct {
			Nodes []struct {
				PullRequest gqlPullRequest `json:"pullRequest"`
			} `json:"nodes"`
		} `json:"contributions"`
	} `json:"pullRequestContributionsByRepository"`
	PullRequestReviewContributionsByRepository []struct {
		Repository    gqlRepo `json:"repository"`
		Contributions struct {
			Nodes []struct {
				PullRequestReview struct {
					State       string    `json:"state"`
					SubmittedAt time.Time `json:"submittedAt"`
				} `json:"pullRequestReview"`
				PullRequest struct {
					Number int    `json:"number"`
					Title  string `json:"title"`
					URL    string `json:"url"`
					Author *struct {
						Login string `json:"login"`
					} `json:"author"`
				} `json:"pullRequest"`
			} `json:"nodes"`
		} `json:"contributions"`
	} `json:"pullRequestReviewContributionsByRepository"`
	IssueContributionsByRepository []struct {
		Repository    gqlRepo `json:"repository"`
		Contributions struct {
			Nodes []struct {
				Issue struct {
					Number    int       `json:"number"`
					Title     string    `json:"title"`
					State     string    `json:"state"`
					URL       string    `json:"url"`
					CreatedAt time.Time `json:"createdAt"`
				} `json:"issue"`
			} `json:"nodes"`
		} `json:"contributions"`
	} `json:"issueContributionsByRepository"`
}

const pullRequestFields = `
  number title state url createdAt mergedAt updatedAt
  additions deletions changedFiles
  body @include(if: $full)
  mergeCommit { oid }
  commits(first: 100) {
    totalCount
    nodes {
      commit {
        oid
        messageHeadline @include(if: $full)
        committedDate @include(if: $full)
        url @include(if: $full)
      }
    }
  }
  files(first: 100) @include(if: $includeFiles) {
    nodes { path }
  }
`

const contributionsQuery = `
query($login: String!, $from: DateTime!, $to: DateTime!, $includeFiles: Boolean!, $full: Boolean!) {
  user(login: $login) {
    contributionsCollection(from: $from, to: $to) {
      commitContributionsByRepository(maxRepositories: 100) {
        repository { nameWithOwner url isPrivate }
        contributions { totalCount }
      }
      pullRequestContributionsByRepository(maxRepositories: 100) {
        repository { nameWithOwner url isPrivate }
        contributions(first: 100) {
          nodes {
            pullRequest {` + pullRequestFields + `}
          }
        }
      }
      pullRequestReviewContributionsByRepository(maxRepositories: 100) {
        repository { nameWithOwner url isPrivate }
        contributions(first: 100) {
          nodes {
            pullRequestReview { state submittedAt }
            pullRequest { number title url author { login } }
          }
        }
      }
      issueContributionsByRepository(maxRepositories: 100) {
        repository { nameWithOwner url isPrivate }
        contributions(first: 100) {
          nodes {
            issue { number title state url createdAt }
          }
        }
      }
    }
  }
}
`

// contributionTimestamp keeps the offset of t. contributionsCollection reads the
// calendar date off the timestamp string and drops the clock. Formatting in UTC
// turns local midnight into the previous UTC date for zones ahead of UTC, so the
// window starts a day early (yesterday evening shows up in today's recap).
func contributionTimestamp(t time.Time) string {
	return t.Format(time.RFC3339)
}

func (c *Collector) fetchContributions(login string, from, to time.Time, includeFiles, full bool) (*gqlContributionsCollection, error) {
	vars := map[string]interface{}{
		"login":        login,
		"from":         contributionTimestamp(from),
		"to":           contributionTimestamp(to),
		"includeFiles": includeFiles,
		"full":         full,
	}
	var resp struct {
		User struct {
			ContributionsCollection gqlContributionsCollection `json:"contributionsCollection"`
		} `json:"user"`
	}
	if err := c.gql.Do(contributionsQuery, vars, &resp); err != nil {
		return nil, err
	}
	return &resp.User.ContributionsCollection, nil
}

const mergedPRsSearchQuery = `
query($q: String!, $after: String, $includeFiles: Boolean!, $full: Boolean!) {
  search(query: $q, type: ISSUE, first: 50, after: $after) {
    pageInfo {
      hasNextPage
      endCursor
    }
    nodes {
      ... on PullRequest {
        repository { nameWithOwner url isPrivate }` + pullRequestFields + `
      }
    }
  }
}
`

const maxMergedPRPages = 10

func (c *Collector) fetchMergedPRs(login string, from, to time.Time, includeFiles, full, publicOnly bool) ([]gqlSearchPR, bool, error) {
	q := fmt.Sprintf("is:pr author:%s merged:%s..%s",
		login,
		from.UTC().Format(time.RFC3339),
		to.UTC().Format(time.RFC3339),
	)
	if publicOnly {
		q += " is:public"
	}

	var (
		out    []gqlSearchPR
		after  *string
		capped bool
	)
	for page := 0; page < maxMergedPRPages; page++ {
		vars := map[string]interface{}{
			"q":            q,
			"after":        after,
			"includeFiles": includeFiles,
			"full":         full,
		}
		var resp struct {
			Search struct {
				PageInfo struct {
					HasNextPage bool   `json:"hasNextPage"`
					EndCursor   string `json:"endCursor"`
				} `json:"pageInfo"`
				Nodes []gqlSearchPR `json:"nodes"`
			} `json:"search"`
		}
		if err := c.gql.Do(mergedPRsSearchQuery, vars, &resp); err != nil {
			return out, capped, err
		}
		for _, n := range resp.Search.Nodes {
			if n.Number > 0 && n.Repository.NameWithOwner != "" {
				out = append(out, n)
			}
		}
		if !resp.Search.PageInfo.HasNextPage || resp.Search.PageInfo.EndCursor == "" {
			break
		}
		if page == maxMergedPRPages-1 {
			capped = true
			break
		}
		cursor := resp.Search.PageInfo.EndCursor
		after = &cursor
	}
	return out, capped, nil
}
