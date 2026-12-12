// Copyright 2026 The Forgejo Authors. All rights reserved.
// SPDX-License-Identifier: GPL-3.0-or-later

package integration

import (
	"fmt"
	"io"
	"net/http"
	"testing"

	actions_model "forgejo.org/models/actions"
	repo_model "forgejo.org/models/repo"
	"forgejo.org/models/unittest"
	"forgejo.org/modules/storage"
	api "forgejo.org/modules/structs"
	"forgejo.org/tests"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAPIDownloadReleaseAttachmentWithTaskToken(t *testing.T) {
	defer tests.PrepareTestEnv(t)()
	tests.PrepareAttachmentsStorage(t)

	repo := unittest.AssertExistsAndLoadBean(t, &repo_model.Repository{ID: 2})
	require.True(t, repo.IsPrivate)
	attach := unittest.AssertExistsAndLoadBean(t, &repo_model.Attachment{UUID: "a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a22"})
	asset := fmt.Sprintf("/api/v1/repos/user2/repo2/releases/%d/assets/%d", attach.ReleaseID, attach.ID)

	task := unittest.AssertExistsAndLoadBean(t, &actions_model.ActionTask{ID: 47})
	task.RepoID = repo.ID
	task.OwnerID = repo.OwnerID
	task.GenerateToken()
	require.NoError(t, actions_model.UpdateTask(t.Context(), task))

	t.Run("json by default", func(t *testing.T) {
		resp := MakeRequest(t, NewRequest(t, "GET", asset).AddTokenAuth(task.Token), http.StatusOK)
		var got api.Attachment
		DecodeJSON(t, resp, &got)
		assert.Equal(t, "README.md", got.Name)
	})
	t.Run("bytes on octet-stream", func(t *testing.T) {
		req := NewRequest(t, "GET", asset).SetHeader("Authorization", "Bearer "+task.Token).SetHeader("Accept", "application/octet-stream")
		resp := MakeRequest(t, req, http.StatusOK)
		file, err := storage.Attachments.Open(attach.RelativePath())
		require.NoError(t, err)
		defer file.Close()
		stored, err := io.ReadAll(file)
		require.NoError(t, err)
		assert.Equal(t, stored, resp.Body.Bytes())
		assert.NotContains(t, resp.Header().Get("Content-Type"), "json")
	})
	t.Run("anonymous", func(t *testing.T) {
		req := NewRequest(t, "GET", asset)
		req.Header.Set("Accept", "application/octet-stream")
		MakeRequest(t, req, http.StatusNotFound)
	})
	t.Run("task of another repo", func(t *testing.T) {
		task.RepoID = 4
		require.NoError(t, actions_model.UpdateTask(t.Context(), task))
		req := NewRequest(t, "GET", asset).SetHeader("Authorization", "Bearer "+task.Token).SetHeader("Accept", "application/octet-stream")
		MakeRequest(t, req, http.StatusNotFound)
	})
}
