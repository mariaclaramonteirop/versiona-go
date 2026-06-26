package core

import "time"

type Commit struct {
	ID        string            `json:"id"`
	ParentID  string            `json:"parent_id,omitempty"`
	Message   string            `json:"message"`
	CreatedAt time.Time         `json:"created_at"`
	Files     map[string]string `json:"files"`
}
