package action

import (
	"encoding/json"
	"fmt"
	"roomres/model"
	"roomres/repository"
	"roomres/rrcontext"
	"roomres/utils"
	"time"
)

type PaymentTransactionAction struct {
	Context      *rrcontext.Context
	StripSetting *model.StripSetting

	PaymentTransactionBookingRepository repository.IPaymentTransactionBookingRepository
	ProfileRepository                   repository.IProfileRepository
	BookingRepository                   repository.IBookingRepository
	ItineraryRepository                 repository.IItineraryRepository
}

func NewPaymentTransactionAction(context *rrcontext.Context) *PaymentTransactionAction {
	profileRepository := context.RepositoryFactory.CreateProfileRepository()

	profileId := 1
	if context.Profile != nil && context.Profile.Id > 0 {
		profileId = context.Profile.Id
	}

	profile := profileRepository.Get(profileId, true)
	stripeSecretKey := profile.Variables[repository.StripeApiKeyEnum].Value
	stripePublicKey := profile.Variables[repository.StripePublicApiKyEnum].Value
	return &PaymentTransactionAction{
		Context: context,
		StripSetting: &model.StripSetting{
			PublicKey: stripePublicKey,
			SecretKey: stripeSecretKey,
		},
		BookingRepository:                   context.RepositoryFactory.CreateBookingRepository(),
		ProfileRepository:                   profileRepository,
		ItineraryRepository:                 context.RepositoryFactory.CreateItineraryRepository(),
		PaymentTransactionBookingRepository: context.RepositoryFactory.CreatePaymentTransactionBookingRepository(),
	}
}

func (m *PaymentTransactionAction) Process(fromDate string, toDate string) error {
	//search by 5 days at a time
	startDate, err := time.Parse(utils.LayoutYYYYMMDD, fromDate)
	if err != nil {
		fmt.Printf("FromDate parsing error, Error = %s", err.Error)
		return err
	}
	endDate, err := time.Parse(utils.LayoutYYYYMMDD, toDate)
	if err != nil {
		fmt.Printf("ToDate parsing error, Error = %s", err.Error)
		return err
	}

	sDate := startDate
	for {
		if sDate.After(endDate) {
			break
		}
		eDate := sDate.AddDate(0, 0, 5)
		if eDate.After(endDate) {
			eDate = endDate
			err, txs := m.SearchTransaction(sDate, eDate)
			if err != nil {
				fmt.Printf("SearchTransaction error, Error = %s", err.Error)
				return err
			}

			//download detail transactions
			transactions, err := m.DownloadTransactions(txs)
			if err != nil {
				fmt.Printf("DownloadTransactions error, Error = %s", err.Error)
				return err
			}
			err = m.ImportTransactions(transactions)
			if err != nil {
				fmt.Printf("ImportTransactions error, Error = %s", err.Error)
				return err
			}
			break
		} else {
			err, txs := m.SearchTransaction(sDate, eDate)
			if err != nil {
				fmt.Printf("SearchTransaction error, Error = %s", err.Error)
				return err
			}

			//download detail transactions
			transactions, err := m.DownloadTransactions(txs)
			if err != nil {
				fmt.Printf("DownloadTransactions error, Error = %s", err.Error)
				return err
			}

			err = m.ImportTransactions(transactions)
			if err != nil {
				fmt.Printf("ImportTransactions error, Error = %s", err.Error)
				return err
			}
		}
		sDate = eDate.AddDate(0, 0, 1)
	}

	return nil
}

func (m *PaymentTransactionAction) CreateHttpHeaders() map[string]string {
	return map[string]string{
		"Authorization": "Bearer " + m.StripSetting.SecretKey,
	}
}

func (m *PaymentTransactionAction) DownloadTransactions(transactions []*model.StripeTransactionSimple) ([]*model.StripeTransaction, error) {
	result := []*model.StripeTransaction{}
	for _, tx := range transactions {
		httpClient := utils.NewIntegrationHttp("https://api.stripe.com/v1/balance_transactions/"+tx.TransactionId, m.CreateHttpHeaders())

		var urlParameters string
		urlParameters = "?expand[]=source"

		httpResponse := httpClient.SendRequest(
			&utils.IntegrationHttpRequest{
				Method:        "GET",
				UrlParameters: urlParameters,
			})
		fmt.Printf("Balance Detail Responsee - %s\n", string(httpResponse.ResponseBody))

		var response model.StripeTransaction
		errResponse := json.Unmarshal(httpResponse.ResponseBody, &response)

		if errResponse != nil {
			fmt.Println("Error in unmarshal", errResponse.Error())
			return nil, errResponse
		}
		result = append(result, &response)
	}
	return result, nil
}

func (m *PaymentTransactionAction) ImportTransactions(transactions []*model.StripeTransaction) error {
	for _, tx := range transactions {
		detail, _ := json.Marshal(tx)
		//save into db
		m.PaymentTransactionBookingRepository.Save(&repository.PaymentTransactionBooking{
			TransactionId:       tx.TransactionId,
			PaymentRef:          tx.Source.PaymentRef,
			MetaBookingId:       tx.Source.Metadata.BookingId,
			CreatedAt:           time.Unix(tx.Source.Created, 0),
			AvailableAt:         time.Unix(tx.AvailableOn, 0),
			Amount:              tx.Amount,
			Fee:                 tx.Fee,
			NetAmount:           tx.Net,
			RefundAmount:        tx.Source.AmountRefunded,
			ExchangeRate:        tx.ExchangeRate,
			Currency:            tx.Currency,
			Description:         tx.Source.Description,
			Customer:            tx.Source.Customer,
			TransactionStatus:   tx.Status,
			PaymentStatus:       tx.Source.Status,
			Type:                tx.Type,
			FailureCode:         tx.Source.FailureCode,
			FailureMessage:      tx.Source.FailureMessage,
			Paid:                tx.Source.Paid,
			Refunded:            tx.Source.Refunded,
			ReceiptUrl:          tx.Source.ReceiptUrl,
			StatementDescriptor: tx.Source.StatementDescriptor,
			Detail:              string(detail),
		})
	}
	return nil
}

func (m *PaymentTransactionAction) SearchTransaction(fromDate time.Time, toDate time.Time) (error, []*model.StripeTransactionSimple) {
	results := []*model.StripeTransactionSimple{}
	var startingAfter string = ""
	for {
		httpClient := utils.NewIntegrationHttp("https://api.stripe.com/v1/balance_transactions", m.CreateHttpHeaders())

		var urlParameters string
		urlParameters = fmt.Sprintf("?limit=100&created[gt]=%d&created[lt]=%d&type=charge",
			fromDate.Unix(), toDate.Unix())

		if startingAfter != "" {
			urlParameters += "&starting_after=" + startingAfter
		}
		fmt.Printf("SendSearchRequest - %s\n", urlParameters)

		httpResponse := httpClient.SendRequest(
			&utils.IntegrationHttpRequest{
				Method:        "GET",
				UrlParameters: urlParameters,
			})
		fmt.Printf("SendSearchRequest Responsee - %s\n", string(httpResponse.ResponseBody))

		var response model.StripeTransactions
		errResponse := json.Unmarshal(httpResponse.ResponseBody, &response)

		if errResponse != nil {
			fmt.Println("Error in unmarshal", errResponse.Error())
			return errResponse, nil
		}
		fmt.Printf("transactions=%d\n", len(response.Transactions))

		for _, tx := range response.Transactions {
			results = append(results, tx)
		}

		if response.HasMore {
			startingAfter = response.Transactions[len(response.Transactions)-1].TransactionId
		} else {
			break
		}
	}

	return nil, results
}

func (m *PaymentTransactionAction) BookingMatch() error {
	return m.PaymentTransactionBookingRepository.BookingMatch()
}
