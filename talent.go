package main

import (
	"embed"
	"encoding/json"
	"fmt"
)

//go:embed data/*.json
var talentFS embed.FS

// Talent はタレント情報を表す
type Talent struct {
	Name  string `json:"name"`
	Group string `json:"group"`
}

// Unit はユニット情報を表す
type Unit struct {
	Name    string   `json:"name"`
	Members []string `json:"members"`
}

// TalentStore はタレントとユニットの情報を管理する
type TalentStore struct {
	Talents []Talent
	Units   []Unit
}

// NewTalentStore は新しいTalentStoreを作成する
func NewTalentStore() (*TalentStore, error) {
	// タレント情報の読み込み
	talentsData, err := talentFS.ReadFile("data/talents.json")
	if err != nil {
		return nil, fmt.Errorf("failed to read talents data: %w", err)
	}

	var talents []Talent
	if err := json.Unmarshal(talentsData, &talents); err != nil {
		return nil, fmt.Errorf("failed to unmarshal talents data: %w", err)
	}

	// ユニット情報の読み込み
	unitsData, err := talentFS.ReadFile("data/units.json")
	if err != nil {
		return nil, fmt.Errorf("failed to read units data: %w", err)
	}

	var units []Unit
	if err := json.Unmarshal(unitsData, &units); err != nil {
		return nil, fmt.Errorf("failed to unmarshal units data: %w", err)
	}

	return &TalentStore{
		Talents: talents,
		Units:   units,
	}, nil
}

// FindTalentByName は名前からタレントを検索する
func (s *TalentStore) FindTalentByName(name string) (*Talent, error) {
	for _, talent := range s.Talents {
		if talent.Name == name {
			return &talent, nil
		}
	}
	return nil, fmt.Errorf("talent not found: %s", name)
}

// FindTalentsByUnit はユニット名から所属タレントを検索する
func (s *TalentStore) FindTalentsByUnit(unitName string) ([]Talent, error) {
	// ユニットの検索
	var unit *Unit
	for _, u := range s.Units {
		if u.Name == unitName {
			unit = &u
			break
		}
	}
	if unit == nil {
		return nil, fmt.Errorf("unit not found: %s", unitName)
	}

	// ユニットに所属するタレントの検索
	var talents []Talent
	for _, memberName := range unit.Members {
		for _, talent := range s.Talents {
			if talent.Name == memberName {
				talents = append(talents, talent)
				break
			}
		}
	}

	return talents, nil
}
