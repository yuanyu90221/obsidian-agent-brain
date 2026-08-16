// Package capture 提供從一段捕捉文字建構、序列化並寫入 vault.Note 的邏輯，
// 目標是讓「捕捉一個念頭」成為一次指令呼叫，不需要手動處理 Frontmatter、檔名或目錄位置。
package capture

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/yuanyu90221/obsidian-agent-brain/internal/vault"
	"gopkg.in/yaml.v3"
)

const (
	maxTitleRunes = 50
	inboxDirName  = "00_Inbox"
)

var unsafeCharReplacer = strings.NewReplacer(
	"/", "-",
	"\\", "-",
	":", "-",
	"*", "-",
	"?", "-",
	"\"", "-",
	"<", "-",
	">", "-",
	"|", "-",
)

// DeriveTitle 將捕捉文字截短至 maxTitleRunes 個 rune、置換檔案系統不安全字元並修剪前後空白，
// 產出同時作為 Frontmatter.Title、檔名與正文 H1 的唯一字串。
func DeriveTitle(content string) string {
	runes := []rune(content)
	if len(runes) > maxTitleRunes {
		runes = runes[:maxTitleRunes]
	}

	sanitized := unsafeCharReplacer.Replace(string(runes))
	return strings.TrimSpace(sanitized)
}

// BuildNote 以捕捉文字與時間點建構一篇符合 note-metadata-schema 規範的 vault.Note。
func BuildNote(content string, now time.Time) (*vault.Note, error) {
	if strings.TrimSpace(content) == "" {
		return nil, errors.New("捕捉內容不可為空")
	}

	title := DeriveTitle(content)

	note := &vault.Note{
		FilePath: title + ".md",
		Frontmatter: vault.Frontmatter{
			ID:      now.Format("20060102-150405"),
			Title:   title,
			Date:    now.Format("2006-01-02"),
			Type:    "inbox-draft",
			Status:  "seed",
			Tags:    []string{},
			Related: []string{},
			Aliases: []string{},
		},
		Body: content,
	}

	return note, nil
}

// Render 將 note 序列化為完整的 Markdown 檔案內容：YAML Frontmatter、唯一 H1，再接續正文。
func Render(note *vault.Note) []byte {
	yamlBytes, err := yaml.Marshal(note.Frontmatter)
	if err != nil {
		// Frontmatter 為固定型別，欄位皆可序列化，正常執行路徑不會失敗。
		panic(fmt.Sprintf("序列化 Frontmatter 失敗: %v", err))
	}

	var buf strings.Builder
	buf.WriteString(frontmatterDelimiter)
	buf.WriteString("\n")
	buf.Write(yamlBytes)
	buf.WriteString(frontmatterDelimiter)
	buf.WriteString("\n\n")
	buf.WriteString("# ")
	buf.WriteString(note.Frontmatter.Title)
	buf.WriteString("\n\n")
	buf.WriteString(note.Body)
	buf.WriteString("\n")

	return []byte(buf.String())
}

const frontmatterDelimiter = "---"

// Write 將 note 序列化後寫入 <vaultRoot>/00_Inbox/<note.FilePath>，若目標檔案已存在則拒絕覆寫。
// 成功時回傳寫入檔案的路徑。
func Write(vaultRoot string, note *vault.Note) (string, error) {
	inboxDir := filepath.Join(vaultRoot, inboxDirName)
	if err := os.MkdirAll(inboxDir, 0o755); err != nil {
		return "", fmt.Errorf("建立 %s 目錄失敗: %w", inboxDir, err)
	}

	targetPath := filepath.Join(inboxDir, note.FilePath)

	file, err := os.OpenFile(targetPath, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
	if err != nil {
		if os.IsExist(err) {
			return "", fmt.Errorf("筆記已存在，拒絕覆寫: %s", targetPath)
		}
		return "", fmt.Errorf("建立筆記檔案失敗: %w", err)
	}
	defer file.Close()

	if _, err := file.Write(Render(note)); err != nil {
		return "", fmt.Errorf("寫入筆記內容失敗: %w", err)
	}

	return targetPath, nil
}
