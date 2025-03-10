package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
)

// TalentFindHandler is a handler for searching talents by name
type TalentFindHandler struct {
	store *TalentStore
}

// NewTalentFindHandler creates a new TalentFindHandler
func NewTalentFindHandler(store *TalentStore) *TalentFindHandler {
	return &TalentFindHandler{
		store: store,
	}
}

// TalentFindParams represents parameters for the talent/find method
type TalentFindParams struct {
	Name string `json:"name"`
}

// Handle processes the talent/find method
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
						Text: fmt.Sprintf("Talent \"%s\" not found.", findParams.Name),
					},
				},
			}, nil
		}

		return nil, err
	}

	result := fmt.Sprintf("Talent information: Name=%s, Group=%s", talent.Name, talent.Group)
	return ToolCallResponse{
		Content: []TextContent{
			{
				Typ:  "text",
				Text: result,
			},
		},
	}, nil
}

// UnitMembersHandler is a handler for searching talents by unit name
type UnitMembersHandler struct {
	store *TalentStore
}

// NewUnitMembersHandler creates a new UnitMembersHandler
func NewUnitMembersHandler(store *TalentStore) *UnitMembersHandler {
	return &UnitMembersHandler{
		store: store,
	}
}

// UnitMembersParams represents parameters for the unit/members method
type UnitMembersParams struct {
	UnitName string `json:"unit_name"`
}

// Handle processes the unit/members method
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
						Text: fmt.Sprintf("Unit \"%s\" not found.", membersParams.UnitName),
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
					Text: fmt.Sprintf("No talents found in unit \"%s\".", membersParams.UnitName),
				},
			},
		}, nil
	}

	var result string
	result = fmt.Sprintf("Talents in unit \"%s\":\n", membersParams.UnitName)
	for i, talent := range talents {
		result += fmt.Sprintf("%d. %s (Group: %s)\n", i+1, talent.Name, talent.Group)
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
