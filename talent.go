package main

import (
	"embed"
	"encoding/json"
	"fmt"
)

//go:embed data/*.json
var talentFS embed.FS

// Talent represents talent information
type Talent struct {
	Name  string `json:"name"`
	Group string `json:"group"`
}

// Unit represents unit information
type Unit struct {
	Name    string   `json:"name"`
	Members []string `json:"members"`
}

// TalentStore manages talent and unit information
type TalentStore struct {
	Talents []Talent
	Units   []Unit
}

// ErrTalentNotFound is the error when a talent is not found
var ErrTalentNotFound = fmt.Errorf("talent not found")

// ErrUnitNotFound is the error when a unit is not found
var ErrUnitNotFound = fmt.Errorf("unit not found")

// NewTalentStore creates a new TalentStore
func NewTalentStore() (*TalentStore, error) {
	// Load talent information
	talentsData, err := talentFS.ReadFile("data/talents.json")
	if err != nil {
		return nil, fmt.Errorf("failed to read talents data: %w", err)
	}

	var talents []Talent
	if err := json.Unmarshal(talentsData, &talents); err != nil {
		return nil, fmt.Errorf("failed to unmarshal talents data: %w", err)
	}

	// Load unit information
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

// FindTalentByName searches for a talent by name
func (s *TalentStore) FindTalentByName(name string) (*Talent, error) {
	for _, talent := range s.Talents {
		if talent.Name == name {
			return &talent, nil
		}
	}
	return nil, fmt.Errorf("%w: %s", ErrTalentNotFound, name)
}

// FindTalentsByUnit searches for talents belonging to a unit by unit name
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
