// SPDX-License-Identifier: GPL-3.0-or-later
// Copyright (C) 2026 Piekasz (GitHub: Piekario). Author attribution must be kept: see NOTICE.

package shareupload

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestSendPostsTheFileUnchangedWithTheNote(t *testing.T) {
	var got struct {
		Dump json.RawMessage `json:"dump"`
		Note string          `json:"note"`
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("User-Agent") != "wow-mcp/test" {
			t.Errorf("user agent %q", r.Header.Get("User-Agent"))
		}
		_ = json.NewDecoder(r.Body).Decode(&got)
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(`{"issue":"https://github.com/o/r/issues/7","number":7}`))
	}))
	defer server.Close()

	receipt, err := New(server.URL, "wow-mcp/test").Send(context.Background(), []byte(`{"format":"x"}`), "hello")
	if err != nil {
		t.Fatal(err)
	}
	if receipt.Issue != "https://github.com/o/r/issues/7" || receipt.Duplicate {
		t.Errorf("receipt %+v", receipt)
	}
	if string(got.Dump) != `{"format":"x"}` || got.Note != "hello" {
		t.Errorf("sent %s with note %q", got.Dump, got.Note)
	}
}

func TestSendReportsWhyTheEndpointRefused(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnprocessableEntity)
		_, _ = w.Write([]byte(`{"error":"the dump does not pass the privacy check","problems":["note.text still holds free text"]}`))
	}))
	defer server.Close()

	_, err := New(server.URL, "t").Send(context.Background(), []byte(`{}`), "")
	if err == nil || !strings.Contains(err.Error(), "note.text still holds free text") {
		t.Errorf("error %v", err)
	}
	if _, err := New(server.URL, "t").Send(context.Background(), []byte(`not json`), ""); err == nil {
		t.Error("invalid JSON was sent")
	}
}
