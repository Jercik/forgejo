// Copyright 2022 The Gitea Authors. All rights reserved.
// SPDX-License-Identifier: MIT

package integration

import (
	"fmt"
	"net/http"
	"testing"

	auth_model "forgejo.org/models/auth"
	repo_model "forgejo.org/models/repo"
	"forgejo.org/models/unittest"
	user_model "forgejo.org/models/user"
	api "forgejo.org/modules/structs"
	"forgejo.org/tests"

	"github.com/stretchr/testify/assert"
)

func TestAPICreateHook(t *testing.T) {
	defer tests.PrepareTestEnv(t)()

	repo := unittest.AssertExistsAndLoadBean(t, &repo_model.Repository{ID: 37})
	owner := unittest.AssertExistsAndLoadBean(t, &user_model.User{ID: repo.OwnerID})

	// user1 is an admin user
	session := loginUser(t, "user1")
	token := getTokenForLoggedInUser(t, session, auth_model.AccessTokenScopeWriteRepository)
	req := NewRequestWithJSON(t, "POST", fmt.Sprintf("/api/v1/repos/%s/%s/%s", owner.Name, repo.Name, "hooks"), api.CreateHookOption{
		Type: "gitea",
		Config: api.CreateHookOptionConfig{
			"content_type": "json",
			"url":          "http://example.com/",
		},
		AuthorizationHeader: "Bearer s3cr3t",
	}).AddTokenAuth(token)
	resp := MakeRequest(t, req, http.StatusCreated)

	var apiHook *api.Hook
	DecodeJSON(t, resp, &apiHook)
	assert.Equal(t, "http://example.com/", apiHook.Config["url"])
	assert.Equal(t, "http://example.com/", apiHook.URL)
	assert.Equal(t, "Bearer s3cr3t", apiHook.AuthorizationHeader)

	url := fmt.Sprintf("/api/v1/repos/%s/%s/hooks/%d", owner.Name, repo.Name, apiHook.ID)
	edit := func(events []string) {
		t.Helper()
		req := NewRequestWithJSON(t, "PATCH", url, api.EditHookOption{Events: events}).AddTokenAuth(token)
		resp := MakeRequest(t, req, http.StatusOK)
		var updated api.Hook
		DecodeJSON(t, resp, &updated)
		assert.ElementsMatch(t, events, updated.Events)
	}
	edit([]string{"package", "action_run_failure", "workflow_job_running", "workflow_run_success", "issue_label"})
	req = NewRequestWithJSON(t, "PATCH", url, map[string]bool{"active": true}).AddTokenAuth(token)
	MakeRequest(t, req, http.StatusOK)
	resp = MakeRequest(t, NewRequest(t, "GET", url).AddTokenAuth(token), http.StatusOK)
	var stored api.Hook
	DecodeJSON(t, resp, &stored)
	assert.ElementsMatch(t, []string{"package", "action_run_failure", "workflow_job_running", "workflow_run_success", "issue_label"}, stored.Events)
	edit([]string{"push"})
}
