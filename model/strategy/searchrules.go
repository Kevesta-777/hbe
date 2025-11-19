package strategy

type StrategyGroupSearchRules struct {

	//SearchRules []*StrategyGroupMarginRule `json:"searchRules"`

	Container *StrategyGroupSearchRuleContainer `json:"container"`
}

type StrategyGroupSearchRuleContainer struct {
	ShareClassicRules float32 `json:"shareClassicRules"`
	ShareSearchRules  float32 `json:"shareSearchRules"`

	LeadPriceRule       *SearchLeadPriceRule       `json:"leadPriceRule"`
	StarRatingRule      *SearchStarRatingRule      `json:"starRatingRule"`
	SupplierRule        *SearchSupplierRule        `json:"supplierRule"`
	TimesBookedRule     *SearchTimesBookedRule     `json:"timesBookedRule"`
	RevenueRule         *SearchRevenueRule         `json:"revenueRule"`
	NumAgentsBookedRule *SearchNumAgentsBookedRule `json:"numAgentsBookedRule"`
	NumTimesDraftRule   *SearchNumTimesDraftRule   `json:"numTimesDraftRule"`
}

type SearchLeadPriceRule struct {
	Share    float32 `json:"share"`
	PriceMin float32 `json:"priceMin"`
	PriceMax float32 `json:"priceMax"`
}

type SearchStarRatingRule struct {
	Share           float32            `json:"share"`
	StarRatingShare []*StarRatingShare `json:"starRatingShare"`
}

type StarRatingShare struct {
	StarRating float32 `json:"star"`
	Share      float32 `json:"share"`
}

type SearchSupplierRule struct {
	Share         float32         `json:"share"`
	SupplierShare []*SupplerShare `json:"supplierShare"`
}

type SupplerShare struct {
	ProviderId int     `json:"providerId"`
	Share      float32 `json:"share"`
}

type SearchTimesBookedRule struct {
	Share float32 `json:"share"`
}

type SearchRevenueRule struct {
	Share float32 `json:"share"`
}

type SearchNumAgentsBookedRule struct {
	Share float32 `json:"share"`
}

type SearchNumTimesDraftRule struct {
	Share float32 `json:"share"`
}

/*

{
	"container": {

		"shareClassicRules" : 100,
		"shareSearchRules" : 0,

		"leadPriceRule" : {
			"share" : 0,
			"priceMin" : 20,
			"priceMax" : 300
		},

		"starRatingRule" : {
			"share" : 15,
			"starRatingShare" : [{"star":0.0, "share": 10}, {"star":0.5, "share": 0}, {"star":1.0, "share": 0}, {"star":1.5, "share": 5}, {"star":2.0, "share": 10}, {"star":2.5, "share": 15}, {"star":3.0, "share": 25}, {"star":3.5, "share": 45}, {"star":4.0, "share": 90}, {"star":4.5, "share": 100}, {"star":5.0, "share": 80}]
		},

		"supplierRule" : {
			"share" : 25,
			"supplierShare" : [{"providerId":9, "share":60}, {"providerId":14, "share":60}]
		},

		"timesBookedRule" : {
			"share" : 25
		},

		"revenueRule" : {
			"share" : 20
		},

		"numAgentsBookedRule" : {
			"share" : 10
		},

		"numTimesDraftRule" : {
			"share" : 5
		}
	}
}


1 & 3

{
	"container": {

		"shareClassicRules" : 60,
		"shareSearchRules" : 40,

		"leadPriceRule" : {
			"share" : 0,
			"priceMin" : 20,
			"priceMax" : 300
		},

		"starRatingRule" : {
			"share" : 15,
			"starRatingShare" : [{"star":0.0, "share": 10}, {"star":0.5, "share": 0}, {"star":1.0, "share": 0}, {"star":1.5, "share": 5}, {"star":2.0, "share": 10}, {"star":2.5, "share": 15}, {"star":3.0, "share": 25}, {"star":3.5, "share": 45}, {"star":4.0, "share": 90}, {"star":4.5, "share": 100}, {"star":5.0, "share": 80}]
		},

		"supplierRule" : {
			"share" : 30,
			"supplierShare" : [{"providerId":9, "share":60}, {"providerId":14, "share":60}]
		},

		"timesBookedRule" : {
			"share" : 20
		},

		"revenueRule" : {
			"share" : 20
		},

		"numAgentsBookedRule" : {
			"share" : 10
		},

		"numTimesDraftRule" : {
			"share" : 5
		}
	}
}


control & 2

{
	"container": {

		"shareClassicRules" : 67,
		"shareSearchRules" : 33,

		"leadPriceRule" : {
			"share" : 0,
			"priceMin" : 20,
			"priceMax" : 300
		},

		"starRatingRule" : {
			"share" : 20,
			"starRatingShare" : [{"star":0.0, "share": 10}, {"star":0.5, "share": 0}, {"star":1.0, "share": 0}, {"star":1.5, "share": 5}, {"star":2.0, "share": 10}, {"star":2.5, "share": 15}, {"star":3.0, "share": 25}, {"star":3.5, "share": 45}, {"star":4.0, "share": 90}, {"star":4.5, "share": 100}, {"star":5.0, "share": 80}]
		},

		"supplierRule" : {
			"share" : 0,
			"supplierShare" : [{"providerId":9, "share":60}, {"providerId":14, "share":60}]
		},

		"timesBookedRule" : {
			"share" : 33.33
		},

		"revenueRule" : {
			"share" : 26.67
		},

		"numAgentsBookedRule" : {
			"share" : 13.33
		},

		"numTimesDraftRule" : {
			"share" : 6.67
		}
	}
}

*/
