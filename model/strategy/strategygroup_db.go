package strategy

import (
	"encoding/json"
	"roomres/repository"
)

type StrategyGroupUserDb struct {
	StrategyGroupUser *repository.StrategyGroupUser

	MarginRules *StrategyGroupMarginRules
	SearchRules *StrategyGroupSearchRules
	Parameters  *StrategyGroupParameters
}

func NewStrategyGroupUserDb(strategyGroupUser *repository.StrategyGroupUser) (*StrategyGroupUserDb, error) {

	strategyGroupParameters, _ := NewStrategyGroupParametersFromJson(strategyGroupUser.ParametersJson)

	if strategyGroupUser.MarginRulesJson == "" || strategyGroupUser.SearchRulesJson == "" {
		return &StrategyGroupUserDb{
			StrategyGroupUser: strategyGroupUser,
			MarginRules:       nil,
			Parameters:        strategyGroupParameters,
		}, nil
	}

	marginRules, err := NewStrategyGroupMarginRulesFromJson(strategyGroupUser.MarginRulesJson)

	if err != nil {
		return &StrategyGroupUserDb{
			StrategyGroupUser: strategyGroupUser,
			MarginRules:       marginRules,
			SearchRules:       nil,
			Parameters:        strategyGroupParameters,
		}, err
	}

	searchRules, err := NewStrategyGroupSearchRulesFromJson(strategyGroupUser.SearchRulesJson)

	return &StrategyGroupUserDb{
		StrategyGroupUser: strategyGroupUser,
		MarginRules:       marginRules,
		SearchRules:       searchRules,
		Parameters:        strategyGroupParameters,
	}, err
}

func NewStrategyGroupMarginRulesFromJson(data string) (*StrategyGroupMarginRules, error) {

	var strategyGroupMarginRules *StrategyGroupMarginRules

	err := json.Unmarshal([]byte(data), &strategyGroupMarginRules)

	return strategyGroupMarginRules, err

}

func NewStrategyGroupSearchRulesFromJson(data string) (*StrategyGroupSearchRules, error) {

	var strategyGroupSearchRules *StrategyGroupSearchRules

	err := json.Unmarshal([]byte(data), &strategyGroupSearchRules)

	return strategyGroupSearchRules, err

}

func NewStrategyGroupParametersFromJson(data string) (*StrategyGroupParameters, error) {

	var strategyGroupParameters *StrategyGroupParameters

	err := json.Unmarshal([]byte(data), &strategyGroupParameters)

	return strategyGroupParameters, err

}
