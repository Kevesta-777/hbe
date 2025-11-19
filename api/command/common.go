package command

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	activeCampaignModel "roomres/api/command/model"
	"roomres/api/config"
	. "roomres/utils"
	//. "github.com/ahmetb/go-linq"
)

func getCustomFields(config *config.Config) ([]*activeCampaignModel.CustomField, error) {
	result := []*activeCampaignModel.CustomField{}
	//retrieve custom fields
	httpClient := NewIntegrationHttp(config.ActiveCompaignSetting.FieldEndpoint, map[string]string{
		"Api-Token": config.ActiveCompaignSetting.ApiToken,
	})

	httpResponse := httpClient.SendRequest(
		&IntegrationHttpRequest{
			Method:        "GET",
			UrlParameters: "",
		})

	if httpResponse.Err != nil {
		fmt.Printf("Error=%+v\n", httpResponse.Err)
		return nil, httpResponse.Err
	}

	//fmt.Printf("response = %s\n", httpResponse.ResponseBody)

	var response activeCampaignModel.CustomFieldResponse

	err := json.Unmarshal([]byte(httpResponse.ResponseBody), &response)
	if err != nil {
		fmt.Printf("Error = %s\n", err)
		return nil, err
	}

	result = append(result, response.Fields...)
	total := ConvertStringToInt(response.Meta.Total)
	if total > len(result) {
		//need to fetch remains
		limit := total - len(result)
		offset := len(result)
		url := fmt.Sprintf("%s?limit=%d&offset=%d", config.ActiveCompaignSetting.FieldEndpoint, limit, offset)
		httpClient := NewIntegrationHttp(url, map[string]string{
			"Api-Token": config.ActiveCompaignSetting.ApiToken,
		})

		httpResponse = httpClient.SendRequest(
			&IntegrationHttpRequest{
				Method:        "GET",
				UrlParameters: "",
			})

		if httpResponse.Err != nil {
			fmt.Printf("Error=%+v\n", httpResponse.Err)
			return nil, httpResponse.Err
		}

		var response2 activeCampaignModel.CustomFieldResponse
		err = json.Unmarshal([]byte(httpResponse.ResponseBody), &response2)
		if err != nil {
			fmt.Printf("Error = %s\n", err)
			return nil, err
		}

		result = append(result, response2.Fields...)
	}

	return result, nil
}

func updateField(config *config.Config, field *activeCampaignModel.CustomField) error {
	httpClient := NewIntegrationHttp(config.ActiveCompaignSetting.FieldEndpoint+"/"+field.Id, map[string]string{
		"Api-Token":    config.ActiveCompaignSetting.ApiToken,
		"Content-Type": "application/json",
	})

	requestData, err := json.Marshal(activeCampaignModel.CustomFieldRequest{
		Field: field,
	})
	if err != nil {
		fmt.Printf("Error=%+v\n", err)
		return err
	}

	httpResponse := httpClient.SendRequest(
		&IntegrationHttpRequest{
			Method:               "PUT",
			RequestBody:          requestData,
			RequestBodySpecified: true,
		})

	if httpResponse.Err != nil {
		fmt.Printf("Error=%+v\n", httpResponse.Err)
		return httpResponse.Err
	}

	fmt.Printf("field Updated = %s\n", requestData)

	return nil
}

func createField(config *config.Config, field *activeCampaignModel.CustomField) (*activeCampaignModel.CustomField, error) {
	httpClient := NewIntegrationHttp(config.ActiveCompaignSetting.FieldEndpoint, map[string]string{
		"Api-Token":    config.ActiveCompaignSetting.ApiToken,
		"Content-Type": "application/json",
	})

	requestData, err := json.Marshal(activeCampaignModel.CustomFieldRequest{
		Field: field,
	})
	httpResponse, err := httpClient.Send(requestData)

	if err != nil {
		fmt.Printf("Error=%+v\n", err)
		return nil, err
	}

	fmt.Printf("create response = %s\n", httpResponse)

	var response activeCampaignModel.CustomFieldRequest

	err = json.Unmarshal(httpResponse, &response)
	if err == nil && response.Field != nil {
		return response.Field, nil
	}

	return nil, err
}

func getCustomFieldValues(config *config.Config) ([]*activeCampaignModel.CustomFieldValue, error) {
	result := []*activeCampaignModel.CustomFieldValue{}
	//retrieve custom fields
	httpClient := NewIntegrationHttp(config.ActiveCompaignSetting.FieldValueEndpoint, map[string]string{
		"Api-Token": config.ActiveCompaignSetting.ApiToken,
	})

	httpResponse := httpClient.SendRequest(
		&IntegrationHttpRequest{
			Method: "GET",
			//UrlParameters: "",
			UrlParameters: fmt.Sprintf("?limit=%d&offset=%d", 100, 0),
		})

	//fmt.Printf("response1 = %s\n", httpResponse.ResponseBody)
	if httpResponse.Err != nil {
		fmt.Printf("Error=%+v\n", httpResponse.Err)
		return nil, httpResponse.Err
	}

	var response activeCampaignModel.CustomFieldValueResponse

	err := json.Unmarshal([]byte(httpResponse.ResponseBody), &response)
	if err != nil {
		fmt.Printf("Error1 = %s\n", err)
		fmt.Println("ErrorGetValuesResponse1=", httpResponse.ResponseBody)
		return nil, err
	}

	totalCount := 0
	result = append(result, response.FieldValues...)
	totalCount += len(response.FieldValues)
	total := ConvertStringToInt(response.Meta.Total)

	fmt.Printf("returned : %d / %d / %d  \n", len(response.FieldValues), totalCount, total)

	errorsInRowMax := 3
	errorsInRow := 0

	for {
		if total <= totalCount {
			break
		}

		//need to fetch remains
		//limit := total - len(result)
		limit := 100
		offset := len(result)
		urlParam := fmt.Sprintf("?limit=%d&offset=%d", limit, offset)
		httpClient := NewIntegrationHttp(config.ActiveCompaignSetting.FieldValueEndpoint, map[string]string{
			"Api-Token": config.ActiveCompaignSetting.ApiToken,
		})

		fmt.Printf("requested : limit=%d&offset=%d \n", limit, offset)

		httpResponse = httpClient.SendRequest(
			&IntegrationHttpRequest{
				Method:        "GET",
				UrlParameters: urlParam,
			})

		if httpResponse.Err != nil {
			fmt.Printf("Error=%+v\n", httpResponse.Err)
			return nil, httpResponse.Err
		}
		var response2 activeCampaignModel.CustomFieldValueResponse
		//fmt.Printf("response = %s\n", httpResponse.ResponseBody)
		err = json.Unmarshal([]byte(httpResponse.ResponseBody), &response2)
		if err != nil {
			fmt.Printf("Error2 = %s\n", err)
			fmt.Println("ErrorGetValuesResponse2=", httpResponse.ResponseBody)

			errorsInRow++

			if errorsInRow < errorsInRowMax {
				time.Sleep(time.Millisecond * 1000)
				continue
			}

			return nil, err
		}

		result = append(result, response2.FieldValues...)
		totalCount += len(response2.FieldValues)

		fmt.Printf("returned : %d / %d / %d  \n", len(response2.FieldValues), totalCount, total)

		if len(response2.FieldValues) == 0 {
			break
		}

		errorsInRow = 0
		time.Sleep(time.Millisecond * 10)
	}

	return result, nil
}

func updateFieldValue(config *config.Config, fieldValue *activeCampaignModel.CustomFieldValue) error {
	httpClient := NewIntegrationHttp(config.ActiveCompaignSetting.FieldValueEndpoint+"/"+fieldValue.Id, map[string]string{
		"Api-Token":    config.ActiveCompaignSetting.ApiToken,
		"Content-Type": "application/json",
	})

	requestData, err := json.Marshal(activeCampaignModel.CustomFieldValueRequest{
		FieldValue: fieldValue,
	})
	if err != nil {
		fmt.Printf("Error=%+v\n", err)
		return err
	}

	httpResponse := httpClient.SendRequest(
		&IntegrationHttpRequest{
			Method:               "PUT",
			RequestBody:          requestData,
			RequestBodySpecified: true,
		})

	if httpResponse.Err != nil {
		fmt.Printf("Error=%+v\n", httpResponse.Err)
		return httpResponse.Err
	}

	fmt.Printf("field value Updated = %s\n", requestData)

	return nil
	// _, err = httpClient.Send(requestData)

	// if err != nil {
	// 	fmt.Printf("Error=%+v\n", err)
	// 	return err
	// }

	// fmt.Printf("field value Updated = %s\n", requestData)

	// return nil
}

func createFieldValue(config *config.Config, fieldValue *activeCampaignModel.CustomFieldValue) (*activeCampaignModel.CustomFieldValue, error) {
	httpClient := NewIntegrationHttp(config.ActiveCompaignSetting.FieldValueEndpoint, map[string]string{
		"Api-Token":    config.ActiveCompaignSetting.ApiToken,
		"Content-Type": "application/json",
	})

	requestData, err := json.Marshal(activeCampaignModel.CustomFieldValueRequest{
		FieldValue: fieldValue,
	})
	httpResponse, err := httpClient.Send(requestData)

	if err != nil {
		fmt.Printf("Error=%+v\n", err)
		return nil, err
	}

	//fmt.Printf("create response = %s\n", httpResponse)

	var response activeCampaignModel.CustomFieldValueRequest

	err = json.Unmarshal(httpResponse, &response)
	if err == nil && response.FieldValue != nil {
		return response.FieldValue, nil
	}

	return nil, err
}

func getAllContacts(config *config.Config) (map[string]*activeCampaignModel.Contact, error) {
	httpClient := NewIntegrationHttp(config.ActiveCompaignSetting.ContactEndpoint, map[string]string{
		"Api-Token": config.ActiveCompaignSetting.ApiToken,
	})

	httpResponse := httpClient.SendRequest(
		&IntegrationHttpRequest{
			Method:        "GET",
			UrlParameters: "",
		})

	if httpResponse.Err != nil {
		fmt.Printf("Error=%+v\n", httpResponse.Err)
		return nil, httpResponse.Err
	}

	//fmt.Printf("response = %s\n", httpResponse.ResponseBody)

	var response activeCampaignModel.ContactResponse

	err := json.Unmarshal([]byte(httpResponse.ResponseBody), &response)
	if err != nil {
		fmt.Printf("Error=%+v response=%s\n", err, string(httpResponse.ResponseBody))
		return nil, err
	}

	totalCount := 0

	contacts := map[string]*activeCampaignModel.Contact{}
	for _, contact := range response.Contacts {
		contacts[strings.ToLower(contact.Email)] = contact
		totalCount++
	}

	total := ConvertStringToInt(response.Meta.Total)
	for {
		if total <= totalCount {
			break
		}
		//need to fetch remains
		limit := total - totalCount
		offset := totalCount
		urlParam := fmt.Sprintf("?limit=%d&offset=%d", limit, offset)
		httpClient := NewIntegrationHttp(config.ActiveCompaignSetting.ContactEndpoint, map[string]string{
			"Api-Token": config.ActiveCompaignSetting.ApiToken,
		})

		httpResponse = httpClient.SendRequest(
			&IntegrationHttpRequest{
				Method:        "GET",
				UrlParameters: urlParam,
			})

		if httpResponse.Err != nil {
			fmt.Printf("Error=%+v\n", httpResponse.Err)
			return nil, httpResponse.Err
		}

		var response2 activeCampaignModel.ContactResponse
		err = json.Unmarshal([]byte(httpResponse.ResponseBody), &response2)
		if err != nil {
			fmt.Printf("Error = %s\n", err)
			return nil, err
		}

		for _, contact := range response2.Contacts {
			contacts[strings.ToLower(contact.Email)] = contact
			totalCount++
		}
	}

	fmt.Printf("Contact count = %d/%d\n", totalCount, total)

	return contacts, nil
}

func updateContact(config *config.Config, contact *activeCampaignModel.Contact) error {
	httpClient := NewIntegrationHttp(config.ActiveCompaignSetting.ContactEndpoint+"/"+contact.Id, map[string]string{
		"Api-Token":    config.ActiveCompaignSetting.ApiToken,
		"Content-Type": "application/json",
	})

	requestData, err := json.Marshal(activeCampaignModel.ContactRequest{
		Contact: contact,
	})
	if err != nil {
		fmt.Printf("Error=%+v\n", err)
		return err
	}

	httpResponse := httpClient.SendRequest(
		&IntegrationHttpRequest{
			Method:               "PUT",
			RequestBody:          requestData,
			RequestBodySpecified: true,
		})

	if httpResponse.Err != nil {
		fmt.Printf("Error=%+v\n", httpResponse.Err)
		return httpResponse.Err
	}

	//fmt.Printf("Contact Updated = %s\n", requestData)

	return nil
}

func createContact(config *config.Config, contact *activeCampaignModel.Contact) (int, error) {
	httpClient := NewIntegrationHttp(config.ActiveCompaignSetting.ContactEndpoint, map[string]string{
		"Api-Token":    config.ActiveCompaignSetting.ApiToken,
		"Content-Type": "application/json",
	})

	requestData, err := json.Marshal(activeCampaignModel.ContactRequest{
		Contact: contact,
	})
	httpResponse, err := httpClient.Send(requestData)

	if err != nil {
		fmt.Printf("Error=%+v\n", err)
		return 0, err
	}

	fmt.Printf("create request=%s, response = %s\n", requestData, httpResponse)

	var response activeCampaignModel.ContactRequest

	err = json.Unmarshal(httpResponse, &response)
	if err == nil && response.Contact != nil {
		contactId := ConvertStringToInt(response.Contact.Id)
		return contactId, nil
	}

	return 0, err
}

func getOrganizations(config *config.Config) (map[string]*activeCampaignModel.Organization, error) {
	httpClient := NewIntegrationHttp(config.ActiveCompaignSetting.OrgEndpoint, map[string]string{
		"Api-Token": config.ActiveCompaignSetting.ApiToken,
	})

	httpResponse := httpClient.SendRequest(
		&IntegrationHttpRequest{
			Method:        "GET",
			UrlParameters: "",
		})

	if httpResponse.Err != nil {
		fmt.Printf("Error=%+v\n", httpResponse.Err)
		return nil, httpResponse.Err
	}

	//fmt.Printf("response = %s\n", httpResponse.ResponseBody)

	var response activeCampaignModel.OrganizationResponse

	err := json.Unmarshal([]byte(httpResponse.ResponseBody), &response)
	if err != nil {
		fmt.Printf("Error=%+v\n", err)
		return nil, err
	}

	totalCount := 0

	orgs := map[string]*activeCampaignModel.Organization{}
	for _, org := range response.Organizations {
		orgs[org.Id] = org
		totalCount++
	}

	total := ConvertStringToInt(response.Meta.Total)
	for {
		if total <= totalCount {
			break
		}
		//need to fetch remains
		limit := total - totalCount
		offset := totalCount
		urlParam := fmt.Sprintf("?limit=%d&offset=%d", limit, offset)
		httpClient := NewIntegrationHttp(config.ActiveCompaignSetting.OrgEndpoint, map[string]string{
			"Api-Token": config.ActiveCompaignSetting.ApiToken,
		})

		httpResponse = httpClient.SendRequest(
			&IntegrationHttpRequest{
				Method:        "GET",
				UrlParameters: urlParam,
			})

		if httpResponse.Err != nil {
			fmt.Printf("Error=%+v\n", httpResponse.Err)
			return nil, httpResponse.Err
		}

		var response2 activeCampaignModel.OrganizationResponse
		err = json.Unmarshal([]byte(httpResponse.ResponseBody), &response2)
		if err != nil {
			fmt.Printf("Error = %s\n", err)
			return nil, err
		}

		for _, org := range response2.Organizations {
			orgs[org.Id] = org
			totalCount++
		}
	}

	fmt.Printf("Organization count = %d/%d\n", totalCount, total)

	return orgs, nil
}

func updateOrganization(config *config.Config, org *activeCampaignModel.Organization) error {
	httpClient := NewIntegrationHttp(config.ActiveCompaignSetting.OrgEndpoint+"/"+org.Id, map[string]string{
		"Api-Token":    config.ActiveCompaignSetting.ApiToken,
		"Content-Type": "application/json",
	})

	requestData, err := json.Marshal(activeCampaignModel.OrganizationRequest{
		Organization: org,
	})
	if err != nil {
		fmt.Printf("Error=%+v\n", err)
		return err
	}

	httpResponse := httpClient.SendRequest(
		&IntegrationHttpRequest{
			Method:        "PUT",
			UrlParameters: "",
			RequestBody:   requestData,
		})

	if httpResponse.Err != nil {
		fmt.Printf("Error=%+v\n", httpResponse.Err)
		return httpResponse.Err
	}

	fmt.Printf("Organization Updated = %s\n", requestData)

	return nil
}

func createOrganization(config *config.Config, org *activeCampaignModel.Organization) (int, error) {
	httpClient := NewIntegrationHttp(config.ActiveCompaignSetting.OrgEndpoint, map[string]string{
		"Api-Token":    config.ActiveCompaignSetting.ApiToken,
		"Content-Type": "application/json",
	})

	requestData, err := json.Marshal(activeCampaignModel.OrganizationRequest{
		Organization: org,
	})
	httpResponse, err := httpClient.Send(requestData)

	if err != nil {
		fmt.Printf("Error=%+v\n", err)
		return 0, err
	}

	fmt.Printf("create response = %s\n", httpResponse)

	var response activeCampaignModel.OrganizationRequest

	err = json.Unmarshal(httpResponse, &response)
	if err == nil && response.Organization != nil {
		orgId := response.Organization.Id
		//update agent
		return ConvertStringToInt(orgId), nil
	}

	return 0, err
}
