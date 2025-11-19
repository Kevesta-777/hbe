package strategy

type StrategyGroupMarginRules struct {

	MarginRules []*StrategyGroupMarginRule `json:"marginRules"`
}

type StrategyGroupMarginRule struct {
	ProviderId      int     `json:"providerId"`
	BaseMarginVarPp float32 `json:"baseMarginVarPp"`
}

func(m *StrategyGroupMarginRules) FindRule(providerId int) *StrategyGroupMarginRule {

	for _, rule := range m.MarginRules {

		if rule.ProviderId == providerId {
			return rule
		}
	}

	return nil
}

/*
{
	"marginRules" : [
		{"providerId" : 14, "baseMarginVarPp": 0.0}
	]
}
*/
