package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
)

// TalentFindHandler は名前からタレントを検索するハンドラー
type TalentFindHandler struct {
	store *TalentStore
}

// NewTalentFindHandler は新しいTalentFindHandlerを作成する
func NewTalentFindHandler(store *TalentStore) *TalentFindHandler {
	return &TalentFindHandler{
		store: store,
	}
}

// TalentFindParams は talent/find メソッドのパラメータを表す
type TalentFindParams struct {
	Name string `json:"name"`
}

// Handle は talent/find メソッドを処理する
func (h *TalentFindHandler) Handle(params json.RawMessage) (interface{}, error) {
	var findParams TalentFindParams
	if err := json.Unmarshal(params, &findParams); err != nil {
		slog.Error("Failed to unmarshal talent find params", "error", err)
		return nil, err
	}

	talent, err := h.store.FindTalentByName(findParams.Name)
	if err != nil {
		slog.Error("Failed to find talent", "error", err, "name", findParams.Name)

		if errors.Is(err, ErrTalentNotFound) {
			return ToolCallResponse{
				Content: []TextContent{
					{
						Typ:  "text",
						Text: fmt.Sprintf("タレント「%s」は見つかりませんでした。", findParams.Name),
					},
				},
			}, nil
		}

		return nil, err
	}

	result := fmt.Sprintf("タレント情報: 名前=%s, グループ=%s", talent.Name, talent.Group)
	return ToolCallResponse{
		Content: []TextContent{
			{
				Typ:  "text",
				Text: result,
			},
		},
	}, nil
}

// UnitMembersHandler はユニット名から所属タレントを検索するハンドラー
type UnitMembersHandler struct {
	store *TalentStore
}

// NewUnitMembersHandler は新しいUnitMembersHandlerを作成する
func NewUnitMembersHandler(store *TalentStore) *UnitMembersHandler {
	return &UnitMembersHandler{
		store: store,
	}
}

// UnitMembersParams は unit/members メソッドのパラメータを表す
type UnitMembersParams struct {
	UnitName string `json:"unit_name"`
}

// Handle は unit/members メソッドを処理する
func (h *UnitMembersHandler) Handle(params json.RawMessage) (interface{}, error) {
	var membersParams UnitMembersParams
	if err := json.Unmarshal(params, &membersParams); err != nil {
		slog.Error("Failed to unmarshal unit members params", "error", err)
		return nil, err
	}

	talents, err := h.store.FindTalentsByUnit(membersParams.UnitName)
	if err != nil {
		slog.Error("Failed to find talents by unit", "error", err, "unit_name", membersParams.UnitName)

		if errors.Is(err, ErrUnitNotFound) {
			return ToolCallResponse{
				Content: []TextContent{
					{
						Typ:  "text",
						Text: fmt.Sprintf("ユニット「%s」は見つかりませんでした。", membersParams.UnitName),
					},
				},
			}, nil
		}

		return nil, err
	}

	if len(talents) == 0 {
		return ToolCallResponse{
			Content: []TextContent{
				{
					Typ:  "text",
					Text: fmt.Sprintf("ユニット「%s」に所属するタレントは見つかりませんでした。", membersParams.UnitName),
				},
			},
		}, nil
	}

	var result string
	result = fmt.Sprintf("ユニット「%s」の所属タレント:\n", membersParams.UnitName)
	for i, talent := range talents {
		result += fmt.Sprintf("%d. %s (グループ: %s)\n", i+1, talent.Name, talent.Group)
	}

	return ToolCallResponse{
		Content: []TextContent{
			{
				Typ:  "text",
				Text: result,
			},
		},
	}, nil
}
