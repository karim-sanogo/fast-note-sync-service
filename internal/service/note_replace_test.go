// Package service_test contains black-box tests for the service layer.
// Package service_test 服务层的黑盒测试
package service_test

import (
	"context"
	"testing"

	"github.com/haierkeys/fast-note-sync-service/internal/domain"
	domainmocks "github.com/haierkeys/fast-note-sync-service/internal/domain/mocks"
	"github.com/haierkeys/fast-note-sync-service/internal/dto"
	servicemocks "github.com/haierkeys/fast-note-sync-service/internal/service/mocks"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

// Regression: an empty find (or a regex that matches "") must be rejected before any
// lookup. Before the fix, the MCP tool note_replace passed "" through and
// strings.ReplaceAll inserted the replacement between every character of the note.
// 回归测试：空查找内容（或可匹配空串的正则）必须在任何查询之前被拒绝。
func TestNoteService_ReplaceContent_RejectsFindMatchingEmptyString(t *testing.T) {
	svc := newNoteSvc(t, nil, nil, nil, nil)

	cases := []struct {
		name  string
		find  string
		regex bool
	}{
		{"empty plain", "", false},
		{"empty regex", "", true},
		{"regex star", "a*", true},
		{"regex optional", "(x)?", true},
		{"regex anchor", "^", true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			res, err := svc.ReplaceContent(context.Background(), 1, &dto.NoteReplaceRequest{
				Vault: "v", Path: "n.md", Find: c.find, Replace: "X", Regex: c.regex, All: true,
			})
			require.Error(t, err)
			require.Nil(t, res)
		})
	}
}

// Regression: a regex with zero-width matches in the note (\b) must be rejected
// and the note must stay untouched.
// 回归测试：在笔记中产生零宽匹配的正则（\b）必须被拒绝，笔记保持不变。
func TestNoteService_ReplaceContent_RejectsZeroWidthRegexMatch(t *testing.T) {
	noteRepo := new(domainmocks.MockNoteRepository)
	vaultSvc := new(servicemocks.MockVaultService)
	vaultSvc.On("MustGetID", mock.Anything, int64(1), "v").Return(int64(7), nil)
	noteRepo.On("GetByPathHash", mock.Anything, mock.Anything, int64(7), int64(1)).
		Return(&domain.Note{ID: 1, VaultID: 7, Path: "n.md", Content: "Hallo Welt"}, nil)

	svc := newNoteSvc(t, noteRepo, nil, vaultSvc, nil)
	res, err := svc.ReplaceContent(context.Background(), 1, &dto.NoteReplaceRequest{
		Vault: "v", Path: "n.md", Find: `\b`, Replace: "X", Regex: true, All: true,
	})
	require.Error(t, err)
	require.Nil(t, res)
	noteRepo.AssertNotCalled(t, "Update", mock.Anything, mock.Anything, mock.Anything)
}
