package dida

import (
	"bufio"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"os"
	"roomres/hbemodels/models"
	"roomres/model/hotelprovidercontent"
	"roomres/repository"
	"strings"
	"time"
	"unicode"
)

type HotelPolicy struct {
	Id          string `json:"Id"`
	Description string `json:"Description"`
}

func isEmptyOrWhitespace(s string) bool {
	for _, char := range s {
		if !unicode.IsSpace(char) {
			return false
		}
	}
	return true
}

func (m *DidaClientAction) ProcessPolicyContentFile(fileName string) {
	// Open the CSV file for reading
	file, err := os.Open(fileName)
	if err != nil {
		fmt.Printf("Error opening file: %v\n", err)
		return
	}
	defer file.Close()

	// Create a CSV reader with UTF-8 encoding
	reader := csv.NewReader(bufio.NewReader(file))
	reader.Comma = '|'
	reader.LazyQuotes = true

	// Read the header row to identify the column indices
	header, err := reader.Read()
	if err != nil {
		fmt.Printf("Error reading CSV header: %v\n", err)
		return
	}

	// Find the indices of the columns you want to check
	hotelIDIndex := -1
	descriptionIndex := -1
	typeIndex := -1

	for i, column := range header {
		if strings.Contains(column, "HotelID") {
			hotelIDIndex = i
		}
		if column == "Description" {
			descriptionIndex = i
		}
		if column == "Type" {
			typeIndex = i
		}
	}

	if hotelIDIndex == -1 || descriptionIndex == -1 {
		fmt.Println("Required columns not found in CSV header.")
	}

	var currentHotelID string
	var currentDescriptions []string

	cnt := 0
	for {
		record, err := reader.Read()
		if err != nil /* || cnt > 10 */ {

			fmt.Println("End of the file", cnt, err)

			if strings.Contains(err.Error(), "wrong number of fields") {
				continue
			}

			cnt = 0

			break // Reached the end of the file
		}

		hotelID := record[hotelIDIndex]
		description := strings.TrimSpace(record[descriptionIndex]) // Trim spaces
		typeName := strings.ToLower(record[typeIndex])

		fmt.Println("all hotel", hotelID, cnt)

		if hotelID == "200812" {
			fmt.Println("all hotel - FOUND", hotelID, cnt, typeName, description)
		}

		// Check if the hotel ID has changed or it's the first record
		if currentHotelID != hotelID {
			// If a hotel was being processed and there are non-empty descriptions,
			// concatenate descriptions and call ImportHotelPolicyContent
			if currentHotelID != "" && len(currentDescriptions) > 0 {
				// Filter out empty descriptions
				filteredDescriptions := []string{}
				for _, desc := range currentDescriptions {
					if desc != "" {
						filteredDescriptions = append(filteredDescriptions, desc)
					}
				}

				if len(filteredDescriptions) > 0 {
					hotelPolicy := &HotelPolicy{
						Id:          currentHotelID,
						Description: strings.Join(filteredDescriptions, "<br/>"),
					}

					m.ImportHotelPolicyContent(hotelPolicy)

					fmt.Println("hotel import", currentHotelID, cnt)
				}

				currentDescriptions = []string{} // Reset descriptions
			}

			// Initialize the current hotel and ID
			currentHotelID = hotelID
		}

		// Append the description to the currentDescriptions slice
		if typeName == "general" && description != "" {
			currentDescriptions = append(currentDescriptions, description)

			fmt.Println("general desc hotel", currentHotelID, cnt)
		}
		cnt++

		if cnt%100 == 0 {
			fmt.Println("hotel", currentHotelID, cnt)
		}
	}

	// After the loop, call ImportHotelPolicyContent for the last hotel if there are descriptions
	if currentHotelID != "" && len(currentDescriptions) > 0 {
		// Filter out empty descriptions
		filteredDescriptions := []string{}
		for _, desc := range currentDescriptions {
			if desc != "" {
				filteredDescriptions = append(filteredDescriptions, desc)
			}
		}

		if len(filteredDescriptions) > 0 {
			hotelPolicy := &HotelPolicy{
				Id:          currentHotelID,
				Description: strings.Join(filteredDescriptions, "<br/>"),
			}
			m.ImportHotelPolicyContent(hotelPolicy)
		}
	}
}

func (m *DidaClientAction) ImportHotelPolicyContent(hotel *HotelPolicy) {

	policy := &hotelprovidercontent.Policy{
		CombinedNotes: hotel.Description,
	}

	itemData, _ := json.Marshal(policy)

	hotelRef := fmt.Sprintf("%s%s", "dida_", hotel.Id)

	item := &repository.HotelProviderContent{
		ProviderId:      models.Dida,
		HotelRef:        hotelRef,
		ContentItemEnum: repository.ContentItemEnum_HotelPolicies,
		ContentItemData: string(itemData),
		UpdatedAt:       time.Now().UTC(),
	}

	var current = m.HotelProviderContentRepository.GetByProviderHotelRefItemEnum(models.Dida, hotelRef, repository.ContentItemEnum_HotelPolicies)

	if current == nil {
		m.HotelProviderContentRepository.Create(item)
	} else {

		current.ContentItemData = item.ContentItemData
		current.UpdatedAt = item.UpdatedAt
		m.HotelProviderContentRepository.UpdateData(current)
	}

}
