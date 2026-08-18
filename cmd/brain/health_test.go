package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
)

func writeFixtureNote(t *testing.T, dir, name, title, body string) {
	t.Helper()
	content := "---\ntitle: " + title + "\n---\n" + body
	err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644)
	assert.NoError(t, err)
}

func TestHealthCmd_BrokenLinkExitsNonZero(t *testing.T) {
	dir := t.TempDir()
	writeFixtureNote(t, dir, "source.md", "Source Note", "參考 [[Missing Note]]。\n")

	cmd := newHealthCmd(dir)
	var out bytes.Buffer
	cmd.SetOut(&out)

	err := cmd.RunE(cmd, nil)

	assert.Error(t, err)
}

func TestHealthCmd_NoBrokenLinksExitsZeroEvenWithOrphan(t *testing.T) {
	dir := t.TempDir()
	writeFixtureNote(t, dir, "lonely.md", "Lonely Note", "")

	cmd := newHealthCmd(dir)
	var out bytes.Buffer
	cmd.SetOut(&out)

	err := cmd.RunE(cmd, nil)

	assert.NoError(t, err)
	assert.Contains(t, out.String(), "Lonely Note")
}
