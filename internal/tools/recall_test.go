package tools

import (
	"context"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	ipcv1 "github.com/xDarkicex/mcp-libravdb-server/internal/ipcv1"
)

func TestRecall_WithGating(t *testing.T) {
	fake, client, cleanup := setupTest(t)
	defer cleanup()

	fake.SearchResults = []*ipcv1.SearchResult{
		{Id: "id-1", Score: 0.9, Text: "result one", Version: 1},
	}

	session := startServer(t, client)

	result, err := session.CallTool(context.Background(), &mcp.CallToolParams{
		Name:      "memory_recall",
		Arguments: map[string]any{"query": "test query", "collection": "test"},
	})
	require.NoError(t, err)
	assert.False(t, result.IsError)
}

func TestRecall_KindFilter(t *testing.T) {
	fake, client, cleanup := setupTest(t)
	defer cleanup()

	fake.SearchResults = []*ipcv1.SearchResult{
		{Id: "id-1", Score: 0.9, Text: "decision record", MetadataJson: []byte(`{"memory_kind":"decision"}`)},
		{Id: "id-2", Score: 0.8, Text: "fact record", MetadataJson: []byte(`{"memory_kind":"fact"}`)},
	}

	session := startServer(t, client)

	result, err := session.CallTool(context.Background(), &mcp.CallToolParams{
		Name:      "memory_recall",
		Arguments: map[string]any{"query": "test", "collection": "test", "kind": "decision"},
	})
	require.NoError(t, err)
	assert.False(t, result.IsError)
}

func TestRecall_BackendError(t *testing.T) {
	fake, client, cleanup := setupTest(t)
	defer cleanup()
	fake.Error = assert.AnError

	session := startServer(t, client)
	result, err := session.CallTool(context.Background(), &mcp.CallToolParams{
		Name: "memory_recall", Arguments: map[string]any{"query": "test", "collection": "test"},
	})
	require.NoError(t, err)
	assert.True(t, result.IsError)
}

func TestKindMatches_InvalidJSON(t *testing.T) {
	if kindMatches([]byte("not json"), "decision") {
		t.Fatal("invalid JSON should not match")
	}
}

func TestKindMatches_EmptyKind(t *testing.T) {
	if !kindMatches(nil, "") {
		t.Fatal("empty kind should match everything")
	}
}

func TestKindMatches_WrongKind(t *testing.T) {
	if kindMatches([]byte(`{"memory_kind":"fact"}`), "decision") {
		t.Fatal("wrong kind should not match")
	}
}

func TestRecall_Degraded(t *testing.T) {
	_, _, cleanup := setupTest(t)
	defer cleanup()

	session := startServer(t, nil)
	result, err := session.CallTool(context.Background(), &mcp.CallToolParams{
		Name:      "memory_recall",
		Arguments: map[string]any{"query": "test", "collection": "test"},
	})
	require.NoError(t, err)
	assert.True(t, result.IsError)
}

func TestRecall_NegativeLimit(t *testing.T) {
	fake, client, cleanup := setupTest(t)
	defer cleanup()

	session := startServer(t, client)
	result, err := session.CallTool(context.Background(), &mcp.CallToolParams{
		Name:      "memory_recall",
		Arguments: map[string]any{"query": "test", "collection": "test", "limit": -5},
	})
	require.NoError(t, err)
	assert.False(t, result.IsError)
	assert.Equal(t, int32(40), fake.LastSearch.K)
}

func TestRecall_MissingCollection(t *testing.T) {
	_, client, cleanup := setupTest(t)
	defer cleanup()

	session := startServer(t, client)
	result, err := session.CallTool(context.Background(), &mcp.CallToolParams{
		Name:      "memory_recall",
		Arguments: map[string]any{"query": "test", "collection": ""},
	})
	require.NoError(t, err)
	assert.True(t, result.IsError)
}
