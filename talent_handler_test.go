package main

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTalentFindHandler_Handle(t *testing.T) {
	t.Parallel()

	store := createTestTalentStore(t)
	handler := NewTalentFindHandler(store)

	// テストケース1: 正常系
	t.Run("valid params", func(t *testing.T) {
		t.Parallel()

		params := json.RawMessage(`{"name": "さくらみこ"}`)
		result, err := handler.Handle(params)
		assert.NoError(t, err)

		response, ok := result.(ToolCallResponse)
		assert.True(t, ok, "Expected result to be ToolCallResponse, got %T", result)
		require.Len(t, response.Content, 1)
		assert.Equal(t, "text", response.Content[0].Typ)
		assert.Contains(t, response.Content[0].Text, "さくらみこ")
		assert.Contains(t, response.Content[0].Text, "ホロライブ")
	})

	// テストケース2: 存在しないタレント
	t.Run("non-existing talent", func(t *testing.T) {
		t.Parallel()

		params := json.RawMessage(`{"name": "存在しないタレント"}`)
		result, err := handler.Handle(params)
		assert.NoError(t, err)

		response, ok := result.(ToolCallResponse)
		assert.True(t, ok, "Expected result to be ToolCallResponse, got %T", result)
		require.Len(t, response.Content, 1)
		assert.Equal(t, "text", response.Content[0].Typ)
		assert.Contains(t, response.Content[0].Text, "見つかりませんでした")
		assert.Contains(t, response.Content[0].Text, "存在しないタレント")
	})

	// テストケース3: 不正なJSON
	t.Run("invalid json", func(t *testing.T) {
		t.Parallel()

		params := json.RawMessage(`{invalid json`)
		result, err := handler.Handle(params)
		assert.Error(t, err)
		assert.Nil(t, result)
	})
}

func TestUnitMembersHandler_Handle(t *testing.T) {
	t.Parallel()

	store := createTestTalentStore(t)
	handler := NewUnitMembersHandler(store)

	// テストケース1: 正常系
	t.Run("valid params", func(t *testing.T) {
		t.Parallel()

		params := json.RawMessage(`{"unit_name": "ホロライブ"}`)
		result, err := handler.Handle(params)
		assert.NoError(t, err)

		response, ok := result.(ToolCallResponse)
		assert.True(t, ok, "Expected result to be ToolCallResponse, got %T", result)
		require.Len(t, response.Content, 1)
		assert.Equal(t, "text", response.Content[0].Typ)
		assert.Contains(t, response.Content[0].Text, "ホロライブ")
		assert.Contains(t, response.Content[0].Text, "さくらみこ")
		assert.Contains(t, response.Content[0].Text, "白上フブキ")
	})

	// テストケース2: 存在しないユニット
	t.Run("non-existing unit", func(t *testing.T) {
		t.Parallel()

		params := json.RawMessage(`{"unit_name": "存在しないユニット"}`)
		result, err := handler.Handle(params)
		assert.NoError(t, err)

		response, ok := result.(ToolCallResponse)
		assert.True(t, ok, "Expected result to be ToolCallResponse, got %T", result)
		require.Len(t, response.Content, 1)
		assert.Equal(t, "text", response.Content[0].Typ)
		assert.Contains(t, response.Content[0].Text, "見つかりませんでした")
		assert.Contains(t, response.Content[0].Text, "存在しないユニット")
	})

	// テストケース3: 不正なJSON
	t.Run("invalid json", func(t *testing.T) {
		t.Parallel()

		params := json.RawMessage(`{invalid json`)
		result, err := handler.Handle(params)
		assert.Error(t, err)
		assert.Nil(t, result)
	})
}
