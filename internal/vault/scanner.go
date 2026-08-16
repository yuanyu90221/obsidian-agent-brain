package vault

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// ScanError 記錄單一檔案解析失敗的資訊。
type ScanError struct {
	FilePath string
	Err      error
}

func (e ScanError) Error() string {
	return e.FilePath + ": " + e.Err.Error()
}

// Scan 以 filepath.WalkDir 循序遍歷 root 目錄，跳過隱藏目錄與非 .md 檔案，
// 對每個 .md 檔案呼叫 ParseRawNote。單一檔案解析失敗會被收集為 ScanError，
// 不會中斷其餘檔案的掃描。
func Scan(root string) ([]*Note, []ScanError, error) {
	var notes []*Note
	var scanErrors []ScanError

	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		if d.IsDir() {
			if path != root && strings.HasPrefix(d.Name(), ".") {
				return filepath.SkipDir
			}
			return nil
		}

		if filepath.Ext(d.Name()) != ".md" {
			return nil
		}

		rawContent, readErr := os.ReadFile(path)
		if readErr != nil {
			scanErrors = append(scanErrors, ScanError{FilePath: path, Err: readErr})
			return nil
		}

		note, parseErr := ParseRawNote(path, rawContent)
		if parseErr != nil {
			scanErrors = append(scanErrors, ScanError{FilePath: path, Err: parseErr})
			return nil
		}

		notes = append(notes, note)
		return nil
	})
	if err != nil {
		return nil, nil, err
	}

	return notes, scanErrors, nil
}
