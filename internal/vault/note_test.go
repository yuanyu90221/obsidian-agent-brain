package vault_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/yuanyu90221/obsidian-agent-brain/internal/vault"
)

func TestParseRawNote_Error(t *testing.T) {
	tests := []struct {
		name        string
		filePath    string
		rawContent  string
		errContains string
	}{
		{
			name:        "missing frontmatter",
			filePath:    "vault/00_Inbox/no-frontmatter.md",
			rawContent:  "# Note without frontmatter\n\nBody starts right away.\n",
			errContains: "缺少 Frontmatter",
		},
		{
			name:     "invalid yaml",
			filePath: "vault/00_Inbox/bad-yaml.md",
			rawContent: `---
id: 20260816-100000
title: [this is invalid YAML
---

Body.
`,
			errContains: "解析 Frontmatter YAML 失敗",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			note, err := vault.ParseRawNote(tt.filePath, []byte(tt.rawContent))

			assert.Error(t, err)
			assert.Contains(t, err.Error(), tt.errContains)
			assert.Nil(t, note)
		})
	}
}

func TestParseRawNote_Success(t *testing.T) {
	tests := []struct {
		name                 string
		filePath             string
		rawContent           string
		expectedID           string
		expectedTitle        string
		expectedDate         string
		expectedType         string
		expectedStatus       string
		expectedTags         []string
		expectedRelated      []string
		expectedAliases      []string
		expectedBodyContains string
	}{
		{
			name:     "valid frontmatter with optional fields",
			filePath: "vault/00_Inbox/example.md",
			rawContent: `---
id: 20260816-100000
title: Example Note
date: 2026-08-16
type: inbox-draft
status: seed
tags: ["example"]
related: ["[[Other Note]]"]
aliases: ["Example"]
---

# Example Note

Body content.
`,
			expectedID:           "20260816-100000",
			expectedTitle:        "Example Note",
			expectedDate:         "2026-08-16",
			expectedType:         "inbox-draft",
			expectedStatus:       "seed",
			expectedTags:         []string{"example"},
			expectedRelated:      []string{"[[Other Note]]"},
			expectedAliases:      []string{"Example"},
			expectedBodyContains: "# Example Note",
		},
		{
			name:     "optional fields absent default to empty slices",
			filePath: "vault/00_Inbox/minimal.md",
			rawContent: `---
id: 20260816-110000
title: Minimal Note
date: 2026-08-16
type: inbox-draft
status: seed
---

Body.
`,
			expectedID:     "20260816-110000",
			expectedTitle:  "Minimal Note",
			expectedDate:   "2026-08-16",
			expectedType:   "inbox-draft",
			expectedStatus: "seed",
		},
		{
			name:     "does not validate field semantics",
			filePath: "vault/00_Inbox/invalid-type.md",
			rawContent: `---
id: 20260816-120000
title: Uncontrolled Vocabulary Note
date: 2026-08-16
type: not-a-real-type
status: not-a-real-status
---

Body.
`,
			expectedID:     "20260816-120000",
			expectedTitle:  "Uncontrolled Vocabulary Note",
			expectedDate:   "2026-08-16",
			expectedType:   "not-a-real-type",
			expectedStatus: "not-a-real-status",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			note, err := vault.ParseRawNote(tt.filePath, []byte(tt.rawContent))

			assert.NoError(t, err)
			assert.Equal(t, tt.filePath, note.FilePath)
			assert.Equal(t, tt.expectedID, note.Frontmatter.ID)
			assert.Equal(t, tt.expectedTitle, note.Frontmatter.Title)
			assert.Equal(t, tt.expectedDate, note.Frontmatter.Date)
			assert.Equal(t, tt.expectedType, note.Frontmatter.Type)
			assert.Equal(t, tt.expectedStatus, note.Frontmatter.Status)
			assert.Equal(t, tt.expectedTags, note.Frontmatter.Tags)
			assert.Equal(t, tt.expectedRelated, note.Frontmatter.Related)
			assert.Equal(t, tt.expectedAliases, note.Frontmatter.Aliases)
			if tt.expectedBodyContains != "" {
				assert.Contains(t, note.Body, tt.expectedBodyContains)
			}
		})
	}
}
