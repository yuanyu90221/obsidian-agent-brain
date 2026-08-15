package brainroot_test

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestVaultParaFoldersExist(t *testing.T) {
	tests := []struct {
		name   string
		folder string
	}{
		{name: "Inbox", folder: "vault/00_Inbox"},
		{name: "Projects", folder: "vault/10_Projects"},
		{name: "Areas", folder: "vault/20_Areas"},
		{name: "Resources", folder: "vault/30_Resources"},
		{name: "Archives", folder: "vault/40_Archives"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			info, err := os.Stat(tt.folder)
			if !assert.NoError(t, err, "資料夾應存在: %s", tt.folder) {
				return
			}
			assert.True(t, info.IsDir(), "%s 應為資料夾", tt.folder)
		})
	}
}
