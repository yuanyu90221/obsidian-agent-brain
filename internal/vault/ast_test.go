package vault_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/yuanyu90221/obsidian-agent-brain/internal/vault"
	"github.com/yuin/goldmark/ast"
)

func collectKinds(root ast.Node) []ast.NodeKind {
	var kinds []ast.NodeKind
	_ = ast.Walk(root, func(n ast.Node, entering bool) (ast.WalkStatus, error) {
		if entering {
			kinds = append(kinds, n.Kind())
		}
		return ast.WalkContinue, nil
	})
	return kinds
}

func containsKind(kinds []ast.NodeKind, target ast.NodeKind) bool {
	for _, k := range kinds {
		if k == target {
			return true
		}
	}
	return false
}

func TestParseBodyAST_HeadingAndParagraph(t *testing.T) {
	source := []byte("# 標題\n\n一般文字段落。\n")

	root := vault.ParseBodyAST(source)

	kinds := collectKinds(root)
	assert.True(t, containsKind(kinds, ast.KindHeading), "應包含 ast.KindHeading 節點")
	assert.True(t, containsKind(kinds, ast.KindParagraph), "應包含 ast.KindParagraph 節點")

	heading, ok := root.FirstChild().(*ast.Heading)
	require.True(t, ok, "第一個節點應為 *ast.Heading")
	headingText, ok := heading.FirstChild().(*ast.Text)
	require.True(t, ok, "標題的第一個子節點應為 *ast.Text")
	assert.Equal(t, "標題", string(headingText.Segment.Value(source)))
}

func TestParseBodyAST_ListWithNestedCodeBlock(t *testing.T) {
	source := []byte("- item one\n\n  ```\n  code inside list\n  ```\n")

	root := vault.ParseBodyAST(source)

	kinds := collectKinds(root)
	assert.True(t, containsKind(kinds, ast.KindList), "應包含 ast.KindList 節點")
	assert.True(t, containsKind(kinds, ast.KindListItem), "應包含 ast.KindListItem 節點")
	assert.True(t, containsKind(kinds, ast.KindFencedCodeBlock), "AST Walk 應能走訪到清單項目內巢狀的 ast.KindFencedCodeBlock 節點")
}

func TestParseBodyAST_FencedCodeBlockNotMisparsedAsHeadingOrWikilink(t *testing.T) {
	source := []byte("```\n# 看起來像標題\n[[看起來像 Wikilink]]\n```\n")

	root := vault.ParseBodyAST(source)

	kinds := collectKinds(root)
	assert.False(t, containsKind(kinds, ast.KindHeading), "程式碼區塊內容不應被拆解成 ast.KindHeading 節點")
	assert.False(t, containsKind(kinds, ast.KindParagraph), "程式碼區塊內容不應被拆解成一般段落文字節點")

	codeBlock, ok := root.FirstChild().(*ast.FencedCodeBlock)
	require.True(t, ok, "應解析為單一的 *ast.FencedCodeBlock 節點")
	content := string(codeBlock.Lines().Value(source))
	assert.Contains(t, content, "# 看起來像標題")
	assert.Contains(t, content, "[[看起來像 Wikilink]]")
}

func TestParseRawNote_PopulatesBodyASTAndBodySource(t *testing.T) {
	rawContent := []byte(`---
id: 20260816-130000
title: AST Note
date: 2026-08-16
type: inbox-draft
status: seed
---

# AST Note

一般文字段落。
`)

	note, err := vault.ParseRawNote("vault/00_Inbox/ast-note.md", rawContent)
	require.NoError(t, err)
	require.NotNil(t, note.BodyAST)
	assert.Equal(t, []byte(note.Body), note.BodySource)

	heading, ok := note.BodyAST.FirstChild().(*ast.Heading)
	require.True(t, ok, "第一個節點應為 *ast.Heading")
	headingText, ok := heading.FirstChild().(*ast.Text)
	require.True(t, ok)
	assert.Equal(t, "AST Note", string(headingText.Segment.Value(note.BodySource)))
}
