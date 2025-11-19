package model

type FbInterQuoteResponse struct {
	PageHtml string `json:"pageHtml"`
}

func (m *FbInterQuoteResponse) GetPageHtml() string {

	if m == nil {
		return ""
	}

	return m.PageHtml
}
