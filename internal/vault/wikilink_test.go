package vault_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/yuanyu90221/obsidian-agent-brain/internal/vault"
)

func TestExtractWikilinks_ParagraphSingleAndMultiple(t *testing.T) {
	source := []byte("參考 [[A]] 與 [[B]] 的說明。\n")
	root := vault.ParseBodyAST(source)

	targets := vault.ExtractWikilinks(root, source)

	assert.Equal(t, []string{"A", "B"}, targets)
}

func TestExtractWikilinks_AliasSyntaxOnlyReturnsTarget(t *testing.T) {
	source := []byte("參考 [[Target|Alias]] 的說明。\n")
	root := vault.ParseBodyAST(source)

	targets := vault.ExtractWikilinks(root, source)

	assert.Equal(t, []string{"Target"}, targets)
	assert.NotContains(t, targets, "Alias")
}

func TestExtractWikilinks_FencedCodeBlockContentIgnored(t *testing.T) {
	source := []byte("```\n[[FakeLink]]\n```\n\n[[RealLink]]\n")
	root := vault.ParseBodyAST(source)

	targets := vault.ExtractWikilinks(root, source)

	assert.Equal(t, []string{"RealLink"}, targets)
}

func TestExtractWikilinks_InlineCodeSpanContentIgnored(t *testing.T) {
	source := []byte("這只是範例語法 `[[not a real link]]`，真正的連結是 [[RealLink]]。\n")
	root := vault.ParseBodyAST(source)

	targets := vault.ExtractWikilinks(root, source)

	assert.Equal(t, []string{"RealLink"}, targets)
}

func TestExtractWikilinks_DuplicateTargetsDeduplicated(t *testing.T) {
	source := []byte("[[A]] 出現一次，[[A]] 又出現一次，然後是 [[B]]。\n")
	root := vault.ParseBodyAST(source)

	targets := vault.ExtractWikilinks(root, source)

	assert.Equal(t, []string{"A", "B"}, targets)
}

func TestExtractWikilinks_ListItemNestedParagraph(t *testing.T) {
	source := []byte("- 第一項 [[A]]\n- 第二項 [[B]]\n")
	root := vault.ParseBodyAST(source)

	targets := vault.ExtractWikilinks(root, source)

	assert.Equal(t, []string{"A", "B"}, targets)
}
