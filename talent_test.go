package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// テスト用のデータファイルを作成する
func setupTestDataFiles(t *testing.T) (string, func()) {
	// テスト用の一時ディレクトリを作成
	tempDir := t.TempDir()
	dataDir := filepath.Join(tempDir, "data")
	err := os.MkdirAll(dataDir, 0755)
	require.NoError(t, err)

	// タレント情報のJSONファイルを作成
	talentsJSON := `[
		{
			"name": "さくらみこ",
			"group": "ホロライブ"
		},
		{
			"name": "白上フブキ",
			"group": "ホロライブ"
		}
	]`
	err = os.WriteFile(filepath.Join(dataDir, "talents.json"), []byte(talentsJSON), 0644)
	require.NoError(t, err)

	// ユニット情報のJSONファイルを作成
	unitsJSON := `[
		{
			"name": "ホロライブ",
			"members": ["さくらみこ", "白上フブキ"]
		},
		{
			"name": "ホロライブゲーマーズ",
			"members": ["白上フブキ"]
		}
	]`
	err = os.WriteFile(filepath.Join(dataDir, "units.json"), []byte(unitsJSON), 0644)
	require.NoError(t, err)

	// クリーンアップ関数を返す
	return tempDir, func() {
		os.RemoveAll(tempDir)
	}
}

// テスト用のTalentStoreを作成する
func createTestTalentStore(t *testing.T) *TalentStore {
	store := &TalentStore{
		Talents: []Talent{
			{Name: "さくらみこ", Group: "ホロライブ"},
			{Name: "白上フブキ", Group: "ホロライブ"},
		},
		Units: []Unit{
			{Name: "ホロライブ", Members: []string{"さくらみこ", "白上フブキ"}},
			{Name: "ホロライブゲーマーズ", Members: []string{"白上フブキ"}},
		},
	}
	return store
}

func TestFindTalentByName(t *testing.T) {
	t.Parallel()

	store := createTestTalentStore(t)

	// テストケース1: 存在するタレント
	t.Run("existing talent", func(t *testing.T) {
		t.Parallel()

		talent, err := store.FindTalentByName("さくらみこ")
		assert.NoError(t, err)
		assert.NotNil(t, talent)
		assert.Equal(t, "さくらみこ", talent.Name)
		assert.Equal(t, "ホロライブ", talent.Group)
	})

	// テストケース2: 存在しないタレント
	t.Run("non-existing talent", func(t *testing.T) {
		t.Parallel()

		talent, err := store.FindTalentByName("存在しないタレント")
		assert.Error(t, err)
		assert.Nil(t, talent)
		assert.Contains(t, err.Error(), "talent not found")
	})
}

func TestFindTalentsByUnit(t *testing.T) {
	t.Parallel()

	store := createTestTalentStore(t)

	// テストケース1: 存在するユニット
	t.Run("existing unit", func(t *testing.T) {
		t.Parallel()

		talents, err := store.FindTalentsByUnit("ホロライブ")
		assert.NoError(t, err)
		assert.Len(t, talents, 2)
		assert.Equal(t, "さくらみこ", talents[0].Name)
		assert.Equal(t, "白上フブキ", talents[1].Name)
	})

	// テストケース2: 存在するユニット（メンバー1人）
	t.Run("existing unit with one member", func(t *testing.T) {
		t.Parallel()

		talents, err := store.FindTalentsByUnit("ホロライブゲーマーズ")
		assert.NoError(t, err)
		assert.Len(t, talents, 1)
		assert.Equal(t, "白上フブキ", talents[0].Name)
	})

	// テストケース3: 存在しないユニット
	t.Run("non-existing unit", func(t *testing.T) {
		t.Parallel()

		talents, err := store.FindTalentsByUnit("存在しないユニット")
		assert.Error(t, err)
		assert.Nil(t, talents)
		assert.Contains(t, err.Error(), "unit not found")
	})
}
