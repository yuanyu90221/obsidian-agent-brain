package vault

import (
	"bytes"
	"fmt"

	"gopkg.in/yaml.v3"
)

// Frontmatter 對齊 note-metadata-schema spec 定義的欄位。
type Frontmatter struct {
	ID      string   `yaml:"id"`
	Title   string   `yaml:"title"`
	Date    string   `yaml:"date"`
	Type    string   `yaml:"type"`
	Status  string   `yaml:"status"`
	Tags    []string `yaml:"tags"`
	Related []string `yaml:"related"`
	Aliases []string `yaml:"aliases"`
}

// Note 代表一篇已解析的筆記。
type Note struct {
	FilePath    string
	Frontmatter Frontmatter
	Body        string
	RawContent  string
}

const frontmatterDelimiter = "---"

// ParseRawNote 切分 YAML Frontmatter 區塊與 Markdown 正文，並將 Frontmatter 解析為結構化資料。
// 本函數僅做結構化解析，不驗證欄位語意層級的合法性。
func ParseRawNote(filePath string, rawContent []byte) (*Note, error) {
	frontmatterYAML, body, err := splitFrontmatter(rawContent)
	if err != nil {
		return nil, err
	}

	var fm Frontmatter
	if err := yaml.Unmarshal(frontmatterYAML, &fm); err != nil {
		return nil, fmt.Errorf("解析 Frontmatter YAML 失敗: %w", err)
	}

	return &Note{
		FilePath:    filePath,
		Frontmatter: fm,
		Body:        body,
		RawContent:  string(rawContent),
	}, nil
}

// splitFrontmatter 切出開頭以 "---" 包夾的 YAML 區塊與其後的正文。
func splitFrontmatter(rawContent []byte) (frontmatter []byte, body string, err error) {
	content := string(rawContent)

	if !bytes.HasPrefix(rawContent, []byte(frontmatterDelimiter)) {
		return nil, "", fmt.Errorf("缺少 Frontmatter：檔案開頭必須是 %q", frontmatterDelimiter)
	}

	rest := content[len(frontmatterDelimiter):]
	closingIndex := bytes.Index([]byte(rest), []byte("\n"+frontmatterDelimiter))
	if closingIndex == -1 {
		return nil, "", fmt.Errorf("缺少 Frontmatter：找不到結尾的 %q", frontmatterDelimiter)
	}

	frontmatterBlock := rest[:closingIndex]
	remainder := rest[closingIndex+len("\n"+frontmatterDelimiter):]
	remainder = trimLeadingNewline(remainder)

	return []byte(frontmatterBlock), remainder, nil
}

func trimLeadingNewline(s string) string {
	for len(s) > 0 && (s[0] == '\n' || s[0] == '\r') {
		s = s[1:]
	}
	return s
}
