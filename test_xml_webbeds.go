package main

import (
	"encoding/xml"
	"fmt"
	"log"
	"math"
	"strconv"

	. "github.com/ahmetb/go-linq"
)

var sample string = `
	<preBookResult>
	<CancellationPolicies>	
		<CancellationPolicy> 
			<deadline xsi:nil="true" />      
			<percentage>50</percentage>  
			<text>In case of cancellation you will be charged with 50% of the total booking value.</text>    
		</CancellationPolicy>
		<CancellationPolicy>      
			<deadline>168</deadline>      
			<percentage>75</percentage>      
			<text>Cancellation made less than 7 days (12:00) prior to the arrival will be charged with 75% of the total booking value.</text>    
		</CancellationPolicy>    
		<CancellationPolicy>      
			<deadline>72</deadline>      
			<percentage>100</percentage>      
			<text>Cancellation made less than 3 days (12:00) prior to the arrival will be charged with 100% of the total booking value.</text>    
		</CancellationPolicy>   
	</CancellationPolicies>
	</preBookResult>
`

var sample1 string = `
		<CancellationPolicy> 
			<deadline xsi:nil="true" />      
			<percentage>50</percentage>  
			<text>In case of cancellation you will be charged with 50% of the total booking value.</text>    
		</CancellationPolicy>    
`

type CancellationPolicy struct {
	Deadline   string `xml:"deadline"`
	Percentage string `xml:"percentage"`
	Text       string `xml:"text"`
}

type Sample struct {
	XMLName              xml.Name              `xml:"preBookResult"`
	CancellationPolicies []*CancellationPolicy `xml:"CancellationPolicies>CancellationPolicy"`
}

func main() {

	var sampleObj Sample

	errResponse := xml.Unmarshal(
		[]byte(sample),
		&sampleObj)

	if errResponse != nil {
		log.Panic(errResponse)
	}

	SortCxl([]*CancellationPolicy{})

	SortCxl(sampleObj.CancellationPolicies)

	fmt.Printf(">>%v<< \n", sampleObj.CancellationPolicies[0])
}

func SortCxl(cxlPol []*CancellationPolicy) {

	From(cxlPol).OrderByDescending(func(t interface{}) interface{} {

		return func() int {

			if t.(*CancellationPolicy).Deadline == "" {
				return math.MaxInt32
			}

			day, _ := strconv.Atoi(t.(*CancellationPolicy).Deadline)
			return day
		}()

	}).ToSlice(&cxlPol)
}
