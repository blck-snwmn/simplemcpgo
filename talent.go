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

// ErrTalentNotFound はタレントが見つからない場合のエラー
var ErrTalentNotFound = fmt.Errorf("talent not found")

// ErrUnitNotFound はユニットが見つからない場合のエラー
var ErrUnitNotFound = fmt.Errorf("unit not found")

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
	return nil, fmt.Errorf("%w: %s", ErrTalentNotFound, name)
}

// FindTalentsByUnit はユニット名から所属タレントを検索する
func (s *TalentStore) FindTalentsByUnit(unitName string) ([]Talent, error) {
	var unitMembers []string
	for _, unit := range s.Units {
		if unit.Name == unitName {
			unitMembers = unit.Members
			break
		}
	}

	if unitMembers == nil {
		return nil, fmt.Errorf("%w: %s", ErrUnitNotFound, unitName)
	}

	var talents []Talent
	for _, talent := range s.Talents {
		for _, member := range unitMembers {
			if talent.Name == member {
				talents = append(talents, talent)
				break
			}
		}
	}

	return talents, nil
}
