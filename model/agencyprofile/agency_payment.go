package agencyprofile

type AgencyAgentsForPaymentRequest struct {
	AgencyId int `json:"agencyId"`
	UserId   int `json:"userId"`
}

type AgencyAgentsForPaymentResponse struct {
	AgencyId int `json:"agencyId"`
	UserId   int `json:"userId"`

	Agents []*Agent `json:"agents"`
}

type Agent struct {
	Id        int    `json:"id"`
	FirstName string `json:"firstname"`
	LastName  string `json:"lastname"`
}

type PaymentMethodRequest struct {
	AgencyId int `json:"agencyId"`
	UserId   int `json:"userId"`
}

type PaymentMethodResponse struct {
	PaymentMethods []*PaymentMethod `json:"paymentMethods"`
}

type PaymentMethod struct {
	Id          int    `json:"id"`
	AgencyId    int    `json:"agency_id"`
	CardDigits  string `json:"card_digits"`
	CardType    string `json:"card_type"`
	CreatedAt   string `json:"created_at"`
	Default     bool   `json:"default"`
	Description string `json:"description"`
	ExpMonth    string `json:"exp_month"`
	ExpYear     string `json:"exp_year"`
	Provider    string `json:"provider"`
	Users       []int  `json:"users"`
}

type PaymentMethodCreateRequest struct {
	AgencyId int `json:"agencyId"`
	UserId   int `json:"userId"`

	CCName      string `json:"ccName"`
	Description string `json:"description"`
	StripeToken string `json:"stripeToken"`
}

type PaymentMethodCreateResponse struct {
	PaymentMethod *PaymentMethod `json:"paymentMethod"`
}

type PaymentMethodRenameRequest struct {
	AgencyId int `json:"agencyId"`
	UserId   int `json:"userId"`

	PaymentMethodId int    `json:"paymentMethodId"`
	Description     string `json:"description"`
}

type PaymentMethodRenameResponse struct {
}

type PaymentMethodDisableRequest struct {
	AgencyId int `json:"agencyId"`
	UserId   int `json:"userId"`

	PaymentMethodId int `json:"paymentMethodId"`
}

type PaymentMethodDisableResponse struct {
}

const (
	PaymentMethodUserPermissionRequest_ADD    = 1
	PaymentMethodUserPermissionRequest_DELETE = 2
)

type PaymentMethodUserPermissionRequest struct {
	AgencyId int `json:"agencyId"`
	UserId   int `json:"userId"`

	PaymentMethodId   int `json:"paymentMethodId"`
	PermissionUserId  int `json:"permissionUserId"`
	PermissionRequest int `json:"permissionRequest"`
}

type PaymentMethodUserPermissionResponse struct {
}
