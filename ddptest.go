package main

import (
	"encoding/xml"
	"fmt"
	"log"
	agoda "roomres/providers/agoda"
	roomresutils "roomres/utils"
)

func main() {

	hotelIds := roomresutils.SerializeArrayInt([]int{1, 13, 15, 54, 45, 47, 64, 65})

	availabilityRequest := &agoda.AvailabilityRequest{
		SiteId:     "qqqq",
		ApiKey:     "3333",
		Async:      "false",
		WaitTime:   12,
		Xmlns:      "http://dewdwd",
		XmlnsXsi:   "http://dewdwd111",
		Type:       6,
		Ids:        []int{1, 13, 15, 54, 45, 47, 64, 65},
		IdsElement: hotelIds,
		Radius:     0,
		Latitude:   0,
		Longitude:  0,
		CheckIn:    "2017-06-21",
		CheckOut:   "2017-06-25",
		Rooms:      1,
		Adults:     2,
		Children:   0,
		Language:   "en-au",
		Currency:   "AUD"}

	fmt.Printf("%v\n", availabilityRequest.Ids)

	serializer := roomresutils.NewSerializer(true)

	//availabilityRequestString, err := xml.MarshalIndent(availabilityRequest, "", "\t")
	availabilityRequestString, err := serializer.Serialize(availabilityRequest)

	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf(string(availabilityRequestString))

	var response *agoda.AvailabilityResponse

	errResponse := xml.Unmarshal([]byte(AgodaResponseSample), &response)

	if errResponse != nil {
		log.Fatal(errResponse)
	}

	fmt.Printf("%v\n", response)

	agodaClient := agoda.NewAgodaClient("", "", "", 2, 2)

	agodaClient.SearchRequest(availabilityRequest)

}

const AgodaResponseSample string = `
<?xml version="1.0" encoding="utf-8"?>
<AvailabilityLongResponseV2 searchid="649040800873551066" status="200" xmlns="http://xml.agoda.com" xmlns:tns="http://xml.agoda.com" xmlns:xs="http://www.w3.org/2001/XMLSchema" xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance">
    <Hotels>
        <Hotel>
            <Id>1</Id>
            <CheapestRoom exclusive="515.32" tax="54.71" fees="45.99" inclusive="616.02"/>
            <PaxSettings submit="one" infantage="2" childage="2"/>
            <Rooms>
                <Room id="3090639" promotionid="135292007" name="Deluxe" lineitemid="1" rateplan="B2B" ratetype="B2B" currency="AUD" model="Merchant" ratecategoryid="174270" blockid="208a3389-2b8a-c822-bd78-f277413ef22e">
                    <StandardTranslation>Deluxe</StandardTranslation>
                    <Benefits>
                        <Benefit id="1">
                            <Name>Breakfast</Name>
                            <Translation>Breakfast</Translation>
                        </Benefit>
                    </Benefits>
                    <MaxRoomOccupancy normalbedding="2" extrabeds="0"/>
                    <RemainingRooms>10</RemainingRooms>
                    <RateInfo>
                        <Rate exclusive="128.83" tax="13.68" fees="11.50" inclusive="154.01"/>
                        <Promotion savings="58.55" text="Limited Time Offer. Super Hot Deal"/>
                        <Included>Breakfast</Included>
                    </RateInfo>
                    <Cancellation>
                        <PolicyText language="en-us">Any cancellation received within 5 days prior to the arrival date will incur the first night's charge.</PolicyText>
                        <PolicyTranslated language="en-au">Any cancellation received within 5 days prior to the arrival date will incur the first night's charge.</PolicyTranslated>
                        <PolicyParameters>
                            <PolicyParameter days="5" charge="N">1</PolicyParameter>
                            <PolicyParameter days="0" charge="N">1</PolicyParameter>
                        </PolicyParameters>
                        <PolicyDates>
                            <PolicyDate before="2017-06-16">
                                <Rate exclusive="0.00" tax="0.00" fees="0.00" inclusive="0.00"/>
                            </PolicyDate>
                            <PolicyDate before="2017-06-21">
                                <Rate exclusive="126.40" tax="13.42" fees="11.28" inclusive="151.10"/>
                            </PolicyDate>
                            <PolicyDate after="2017-06-21">
                                <Rate exclusive="126.40" tax="13.42" fees="11.28" inclusive="151.10"/>
                            </PolicyDate>
                        </PolicyDates>
                    </Cancellation>
                </Room>
                <Room id="3090710" promotionid="135292007" name="Premier Seaside" lineitemid="2" rateplan="B2B" ratetype="B2B" currency="AUD" model="Merchant" ratecategoryid="174270" blockid="c2532ba3-dcc2-d6ea-13e7-374f47a62427">
                    <StandardTranslation>Premier Seaside</StandardTranslation>
                    <Benefits>
                        <Benefit id="1">
                            <Name>Breakfast</Name>
                            <Translation>Breakfast</Translation>
                        </Benefit>
                    </Benefits>
                    <MaxRoomOccupancy normalbedding="2" extrabeds="0"/>
                    <RemainingRooms>4</RemainingRooms>
                    <RateInfo>
                        <Rate exclusive="171.21" tax="18.17" fees="15.28" inclusive="204.66"/>
                        <Promotion savings="77.82" text="Limited Time Offer. Super Hot Deal"/>
                        <Included>Breakfast</Included>
                    </RateInfo>
                    <Cancellation>
                        <PolicyText language="en-us">Any cancellation received within 5 days prior to the arrival date will incur the first night's charge.</PolicyText>
                        <PolicyTranslated language="en-au">Any cancellation received within 5 days prior to the arrival date will incur the first night's charge.</PolicyTranslated>
                        <PolicyParameters>
                            <PolicyParameter days="5" charge="N">1</PolicyParameter>
                            <PolicyParameter days="0" charge="N">1</PolicyParameter>
                        </PolicyParameters>
                        <PolicyDates>
                            <PolicyDate before="2017-06-16">
                                <Rate exclusive="0.00" tax="0.00" fees="0.00" inclusive="0.00"/>
                            </PolicyDate>
                            <PolicyDate before="2017-06-21">
                                <Rate exclusive="167.98" tax="17.83" fees="14.99" inclusive="200.80"/>
                            </PolicyDate>
                            <PolicyDate after="2017-06-21">
                                <Rate exclusive="167.98" tax="17.83" fees="14.99" inclusive="200.80"/>
                            </PolicyDate>
                        </PolicyDates>
                    </Cancellation>
                </Room>
                <Room id="3090644" promotionid="135292007" name="Deluxe Cottage" lineitemid="3" rateplan="B2B" ratetype="B2B" currency="AUD" model="Merchant" ratecategoryid="174270" blockid="95ba5b13-ff5d-5dae-06e4-9dc78a54e359">
                    <StandardTranslation>Deluxe Cottage</StandardTranslation>
                    <Benefits>
                        <Benefit id="1">
                            <Name>Breakfast</Name>
                            <Translation>Breakfast</Translation>
                        </Benefit>
                    </Benefits>
                    <MaxRoomOccupancy normalbedding="2" extrabeds="0"/>
                    <RemainingRooms>10</RemainingRooms>
                    <RateInfo>
                        <Rate exclusive="137.31" tax="14.58" fees="12.25" inclusive="164.14"/>
                        <Promotion savings="62.41" text="Limited Time Offer. Super Hot Deal"/>
                        <Included>Breakfast</Included>
                    </RateInfo>
                    <Cancellation>
                        <PolicyText language="en-us">Any cancellation received within 5 days prior to the arrival date will incur the first night's charge.</PolicyText>
                        <PolicyTranslated language="en-au">Any cancellation received within 5 days prior to the arrival date will incur the first night's charge.</PolicyTranslated>
                        <PolicyParameters>
                            <PolicyParameter days="5" charge="N">1</PolicyParameter>
                            <PolicyParameter days="0" charge="N">1</PolicyParameter>
                        </PolicyParameters>
                        <PolicyDates>
                            <PolicyDate before="2017-06-16">
                                <Rate exclusive="0.00" tax="0.00" fees="0.00" inclusive="0.00"/>
                            </PolicyDate>
                            <PolicyDate before="2017-06-21">
                                <Rate exclusive="134.72" tax="14.30" fees="12.02" inclusive="161.04"/>
                            </PolicyDate>
                            <PolicyDate after="2017-06-21">
                                <Rate exclusive="134.72" tax="14.30" fees="12.02" inclusive="161.04"/>
                            </PolicyDate>
                        </PolicyDates>
                    </Cancellation>
                </Room>
                <Room id="3090648" promotionid="135292007" name="Premier" lineitemid="4" rateplan="B2B" ratetype="B2B" currency="AUD" model="Merchant" ratecategoryid="174270" blockid="e896dd5b-4110-6945-ff25-885d338b4716">
                    <StandardTranslation>Premier</StandardTranslation>
                    <Benefits>
                        <Benefit id="1">
                            <Name>Breakfast</Name>
                            <Translation>Breakfast</Translation>
                        </Benefit>
                    </Benefits>
                    <MaxRoomOccupancy normalbedding="2" extrabeds="0"/>
                    <RemainingRooms>30</RemainingRooms>
                    <RateInfo>
                        <Rate exclusive="154.26" tax="16.38" fees="13.76" inclusive="184.40"/>
                        <Promotion savings="70.11" text="Limited Time Offer. Super Hot Deal"/>
                        <Included>Breakfast</Included>
                    </RateInfo>
                    <Cancellation>
                        <PolicyText language="en-us">Any cancellation received within 5 days prior to the arrival date will incur the first night's charge.</PolicyText>
                        <PolicyTranslated language="en-au">Any cancellation received within 5 days prior to the arrival date will incur the first night's charge.</PolicyTranslated>
                        <PolicyParameters>
                            <PolicyParameter days="5" charge="N">1</PolicyParameter>
                            <PolicyParameter days="0" charge="N">1</PolicyParameter>
                        </PolicyParameters>
                        <PolicyDates>
                            <PolicyDate before="2017-06-16">
                                <Rate exclusive="0.00" tax="0.00" fees="0.00" inclusive="0.00"/>
                            </PolicyDate>
                            <PolicyDate before="2017-06-21">
                                <Rate exclusive="151.35" tax="16.07" fees="13.50" inclusive="180.92"/>
                            </PolicyDate>
                            <PolicyDate after="2017-06-21">
                                <Rate exclusive="151.35" tax="16.07" fees="13.50" inclusive="180.92"/>
                            </PolicyDate>
                        </PolicyDates>
                    </Cancellation>
                </Room>
            </Rooms>
        </Hotel>
        <Hotel>
            <Id>15</Id>
            <CheapestRoom exclusive="1714.72" tax="369.56" fees="0.00" inclusive="2084.28"/>
            <PaxSettings submit="one" infantage="2" childage="2"/>
            <Rooms>
                <Room id="10538884" name="Classic Twin Room" lineitemid="5" rateplan="B2B" ratetype="B2B" currency="AUD" model="Merchant" ratecategoryid="0" blockid="e34a1e39-2086-4f38-9253-6180de210a62">
                    <StandardTranslation>Classic Twin Room</StandardTranslation>
                    <MaxRoomOccupancy normalbedding="2" extrabeds="0"/>
                    <RemainingRooms>32</RemainingRooms>
                    <RateInfo>
                        <Rate exclusive="458.65" tax="98.85" fees="0.00" inclusive="557.50"/>
                        <Included></Included>
                        <Excluded></Excluded>
                    </RateInfo>
                    <Cancellation>
                        <PolicyText language="en-us">Any cancellation received within 1 day prior to the arrival date will incur the first night's charge.</PolicyText>
                        <PolicyTranslated language="en-au">Any cancellation received within 1 day prior to the arrival date will incur the first night's charge.</PolicyTranslated>
                        <PolicyParameters>
                            <PolicyParameter days="1" charge="N">1</PolicyParameter>
                            <PolicyParameter days="0" charge="N">1</PolicyParameter>
                        </PolicyParameters>
                        <PolicyDates>
                            <PolicyDate before="2017-06-20">
                                <Rate exclusive="0.00" tax="0.00" fees="0.00" inclusive="0.00"/>
                            </PolicyDate>
                            <PolicyDate before="2017-06-21">
                                <Rate exclusive="458.65" tax="98.85" fees="0.00" inclusive="557.50"/>
                            </PolicyDate>
                            <PolicyDate after="2017-06-21">
                                <Rate exclusive="458.65" tax="98.85" fees="0.00" inclusive="557.50"/>
                            </PolicyDate>
                        </PolicyDates>
                    </Cancellation>
                </Room>
                <Room id="10540654" name="Classic Twin Room" lineitemid="6" rateplan="B2B" ratetype="B2B" currency="AUD" model="Merchant" ratecategoryid="0" blockid="20730a0f-c5bb-103e-0ea2-f8af1c0be7f0">
                    <StandardTranslation>Classic Twin Room</StandardTranslation>
                    <Benefits>
                        <Benefit id="1">
                            <Name>Breakfast</Name>
                            <Translation>Breakfast</Translation>
                        </Benefit>
                    </Benefits>
                    <MaxRoomOccupancy normalbedding="2" extrabeds="0"/>
                    <RemainingRooms>32</RemainingRooms>
                    <RateInfo>
                        <Rate exclusive="500.23" tax="107.81" fees="0.00" inclusive="608.04"/>
                        <Included></Included>
                        <Excluded></Excluded>
                    </RateInfo>
                    <Cancellation>
                        <PolicyText language="en-us">Any cancellation received within 1 day prior to the arrival date will incur the first night's charge.</PolicyText>
                        <PolicyTranslated language="en-au">Any cancellation received within 1 day prior to the arrival date will incur the first night's charge.</PolicyTranslated>
                        <PolicyParameters>
                            <PolicyParameter days="1" charge="N">1</PolicyParameter>
                            <PolicyParameter days="0" charge="N">1</PolicyParameter>
                        </PolicyParameters>
                        <PolicyDates>
                            <PolicyDate before="2017-06-20">
                                <Rate exclusive="0.00" tax="0.00" fees="0.00" inclusive="0.00"/>
                            </PolicyDate>
                            <PolicyDate before="2017-06-21">
                                <Rate exclusive="500.23" tax="107.81" fees="0.00" inclusive="608.04"/>
                            </PolicyDate>
                            <PolicyDate after="2017-06-21">
                                <Rate exclusive="500.23" tax="107.81" fees="0.00" inclusive="608.04"/>
                            </PolicyDate>
                        </PolicyDates>
                    </Cancellation>
                </Room>
                <Room id="10540660" name="Classic Twin Room" lineitemid="7" rateplan="B2B" ratetype="B2B" currency="AUD" model="Merchant" ratecategoryid="0" blockid="3c2beb5e-37ae-1040-7749-55e9e80c2fc9">
                    <StandardTranslation>Classic Twin Room</StandardTranslation>
                    <MaxRoomOccupancy normalbedding="2" extrabeds="0"/>
                    <RemainingRooms>32</RemainingRooms>
                    <RateInfo>
                        <Rate exclusive="428.68" tax="92.39" fees="0.00" inclusive="521.07"/>
                        <Included></Included>
                        <Excluded></Excluded>
                    </RateInfo>
                    <Cancellation>
                        <PolicyText language="en-us">This booking is Non-Refundable and cannot be amended or modified.</PolicyText>
                        <PolicyTranslated language="en-au">This booking is Non-Refundable and cannot be amended or modified.</PolicyTranslated>
                        <PolicyParameters>
                            <PolicyParameter days="365" charge="P">100</PolicyParameter>
                            <PolicyParameter days="0" charge="P">100</PolicyParameter>
                        </PolicyParameters>
                        <PolicyDates>
                            <PolicyDate after="2017-03-21">
                                <Rate exclusive="1714.72" tax="369.56" fees="0.00" inclusive="2084.28"/>
                            </PolicyDate>
                        </PolicyDates>
                    </Cancellation>
                </Room>
                <Room id="10540667" name="Classic Twin Room" lineitemid="8" rateplan="B2B" ratetype="B2B" currency="AUD" model="Merchant" ratecategoryid="0" blockid="2288da54-3462-2721-bdc0-2e9702304320">
                    <StandardTranslation>Classic Twin Room</StandardTranslation>
                    <Benefits>
                        <Benefit id="1">
                            <Name>Breakfast</Name>
                            <Translation>Breakfast</Translation>
                        </Benefit>
                    </Benefits>
                    <MaxRoomOccupancy normalbedding="2" extrabeds="0"/>
                    <RemainingRooms>32</RemainingRooms>
                    <RateInfo>
                        <Rate exclusive="470.26" tax="101.35" fees="0.00" inclusive="571.61"/>
                        <Included></Included>
                        <Excluded></Excluded>
                    </RateInfo>
                    <Cancellation>
                        <PolicyText language="en-us">This booking is Non-Refundable and cannot be amended or modified.</PolicyText>
                        <PolicyTranslated language="en-au">This booking is Non-Refundable and cannot be amended or modified.</PolicyTranslated>
                        <PolicyParameters>
                            <PolicyParameter days="365" charge="P">100</PolicyParameter>
                            <PolicyParameter days="0" charge="P">100</PolicyParameter>
                        </PolicyParameters>
                        <PolicyDates>
                            <PolicyDate after="2017-03-21">
                                <Rate exclusive="1881.04" tax="405.40" fees="0.00" inclusive="2286.44"/>
                            </PolicyDate>
                        </PolicyDates>
                    </Cancellation>
                </Room>
                <Room id="10538868" name="Club Twin Bed" lineitemid="9" rateplan="B2B" ratetype="B2B" currency="AUD" model="Merchant" ratecategoryid="0" blockid="b1a5240e-8b09-8a68-2f95-339902bbfe9a">
                    <StandardTranslation>Club Twin Bed</StandardTranslation>
                    <MaxRoomOccupancy normalbedding="2" extrabeds="0"/>
                    <RemainingRooms>8</RemainingRooms>
                    <RateInfo>
                        <Rate exclusive="580.96" tax="125.20" fees="0.00" inclusive="706.16"/>
                        <Included></Included>
                        <Excluded></Excluded>
                    </RateInfo>
                    <Cancellation>
                        <PolicyText language="en-us">Any cancellation received within 1 day prior to the arrival date will incur the first night's charge.</PolicyText>
                        <PolicyTranslated language="en-au">Any cancellation received within 1 day prior to the arrival date will incur the first night's charge.</PolicyTranslated>
                        <PolicyParameters>
                            <PolicyParameter days="1" charge="N">1</PolicyParameter>
                            <PolicyParameter days="0" charge="N">1</PolicyParameter>
                        </PolicyParameters>
                        <PolicyDates>
                            <PolicyDate before="2017-06-20">
                                <Rate exclusive="0.00" tax="0.00" fees="0.00" inclusive="0.00"/>
                            </PolicyDate>
                            <PolicyDate before="2017-06-21">
                                <Rate exclusive="580.96" tax="125.20" fees="0.00" inclusive="706.16"/>
                            </PolicyDate>
                            <PolicyDate after="2017-06-21">
                                <Rate exclusive="580.96" tax="125.20" fees="0.00" inclusive="706.16"/>
                            </PolicyDate>
                        </PolicyDates>
                    </Cancellation>
                </Room>
                <Room id="10539044" name="Club Twin Bed" lineitemid="10" rateplan="B2B" ratetype="B2B" currency="AUD" model="Merchant" ratecategoryid="0" blockid="768f23e7-09c8-fc62-d731-7b62aa1555b5">
                    <StandardTranslation>Club Twin Bed</StandardTranslation>
                    <MaxRoomOccupancy normalbedding="2" extrabeds="0"/>
                    <RemainingRooms>8</RemainingRooms>
                    <RateInfo>
                        <Rate exclusive="550.99" tax="118.74" fees="0.00" inclusive="669.73"/>
                        <Included></Included>
                        <Excluded></Excluded>
                    </RateInfo>
                    <Cancellation>
                        <PolicyText language="en-us">This booking is Non-Refundable and cannot be amended or modified.</PolicyText>
                        <PolicyTranslated language="en-au">This booking is Non-Refundable and cannot be amended or modified.</PolicyTranslated>
                        <PolicyParameters>
                            <PolicyParameter days="365" charge="P">100</PolicyParameter>
                            <PolicyParameter days="0" charge="P">100</PolicyParameter>
                        </PolicyParameters>
                        <PolicyDates>
                            <PolicyDate after="2017-03-21">
                                <Rate exclusive="2203.96" tax="474.96" fees="0.00" inclusive="2678.92"/>
                            </PolicyDate>
                        </PolicyDates>
                    </Cancellation>
                </Room>
                <Room id="10538675" name="Club King Bed" lineitemid="11" rateplan="B2B" ratetype="B2B" currency="AUD" model="Merchant" ratecategoryid="0" blockid="95fe2fe0-860f-c1be-9100-920698696504">
                    <StandardTranslation>Club King Bed</StandardTranslation>
                    <MaxRoomOccupancy normalbedding="2" extrabeds="0"/>
                    <RemainingRooms>25</RemainingRooms>
                    <RateInfo>
                        <Rate exclusive="580.96" tax="125.20" fees="0.00" inclusive="706.16"/>
                        <Included></Included>
                        <Excluded></Excluded>
                    </RateInfo>
                    <Cancellation>
                        <PolicyText language="en-us">Any cancellation received within 1 day prior to the arrival date will incur the first night's charge.</PolicyText>
                        <PolicyTranslated language="en-au">Any cancellation received within 1 day prior to the arrival date will incur the first night's charge.</PolicyTranslated>
                        <PolicyParameters>
                            <PolicyParameter days="1" charge="N">1</PolicyParameter>
                            <PolicyParameter days="0" charge="N">1</PolicyParameter>
                        </PolicyParameters>
                        <PolicyDates>
                            <PolicyDate before="2017-06-20">
                                <Rate exclusive="0.00" tax="0.00" fees="0.00" inclusive="0.00"/>
                            </PolicyDate>
                            <PolicyDate before="2017-06-21">
                                <Rate exclusive="580.96" tax="125.20" fees="0.00" inclusive="706.16"/>
                            </PolicyDate>
                            <PolicyDate after="2017-06-21">
                                <Rate exclusive="580.96" tax="125.20" fees="0.00" inclusive="706.16"/>
                            </PolicyDate>
                        </PolicyDates>
                    </Cancellation>
                </Room>
                <Room id="10538967" name="Club King Bed" lineitemid="12" rateplan="B2B" ratetype="B2B" currency="AUD" model="Merchant" ratecategoryid="0" blockid="0db64b61-1140-a69f-d235-e8ce41e4c0b9">
                    <StandardTranslation>Club King Bed</StandardTranslation>
                    <MaxRoomOccupancy normalbedding="2" extrabeds="0"/>
                    <RemainingRooms>25</RemainingRooms>
                    <RateInfo>
                        <Rate exclusive="550.99" tax="118.74" fees="0.00" inclusive="669.73"/>
                        <Included></Included>
                        <Excluded></Excluded>
                    </RateInfo>
                    <Cancellation>
                        <PolicyText language="en-us">This booking is Non-Refundable and cannot be amended or modified.</PolicyText>
                        <PolicyTranslated language="en-au">This booking is Non-Refundable and cannot be amended or modified.</PolicyTranslated>
                        <PolicyParameters>
                            <PolicyParameter days="365" charge="P">100</PolicyParameter>
                            <PolicyParameter days="0" charge="P">100</PolicyParameter>
                        </PolicyParameters>
                        <PolicyDates>
                            <PolicyDate after="2017-03-21">
                                <Rate exclusive="2203.96" tax="474.96" fees="0.00" inclusive="2678.92"/>
                            </PolicyDate>
                        </PolicyDates>
                    </Cancellation>
                </Room>
                <Room id="10538378" name="Club Castle View King Room" lineitemid="13" rateplan="B2B" ratetype="B2B" currency="AUD" model="Merchant" ratecategoryid="0" blockid="16a94465-16ba-7fee-239c-e34511d2e12b">
                    <StandardTranslation>Club Castle View King Room</StandardTranslation>
                    <MaxRoomOccupancy normalbedding="2" extrabeds="0"/>
                    <RemainingRooms>14</RemainingRooms>
                    <RateInfo>
                        <Rate exclusive="629.88" tax="135.74" fees="0.00" inclusive="765.62"/>
                        <Included></Included>
                        <Excluded></Excluded>
                    </RateInfo>
                    <Cancellation>
                        <PolicyText language="en-us">Any cancellation received within 1 day prior to the arrival date will incur the first night's charge.</PolicyText>
                        <PolicyTranslated language="en-au">Any cancellation received within 1 day prior to the arrival date will incur the first night's charge.</PolicyTranslated>
                        <PolicyParameters>
                            <PolicyParameter days="1" charge="N">1</PolicyParameter>
                            <PolicyParameter days="0" charge="N">1</PolicyParameter>
                        </PolicyParameters>
                        <PolicyDates>
                            <PolicyDate before="2017-06-20">
                                <Rate exclusive="0.00" tax="0.00" fees="0.00" inclusive="0.00"/>
                            </PolicyDate>
                            <PolicyDate before="2017-06-21">
                                <Rate exclusive="629.88" tax="135.74" fees="0.00" inclusive="765.62"/>
                            </PolicyDate>
                            <PolicyDate after="2017-06-21">
                                <Rate exclusive="629.88" tax="135.74" fees="0.00" inclusive="765.62"/>
                            </PolicyDate>
                        </PolicyDates>
                    </Cancellation>
                </Room>
                <Room id="10538905" name="Club Castle View King Room" lineitemid="14" rateplan="B2B" ratetype="B2B" currency="AUD" model="Merchant" ratecategoryid="0" blockid="e3c0717a-90e6-0b9e-945e-4c52ce2d235b">
                    <StandardTranslation>Club Castle View King Room</StandardTranslation>
                    <MaxRoomOccupancy normalbedding="2" extrabeds="0"/>
                    <RemainingRooms>14</RemainingRooms>
                    <RateInfo>
                        <Rate exclusive="599.92" tax="129.29" fees="0.00" inclusive="729.21"/>
                        <Included></Included>
                        <Excluded></Excluded>
                    </RateInfo>
                    <Cancellation>
                        <PolicyText language="en-us">This booking is Non-Refundable and cannot be amended or modified.</PolicyText>
                        <PolicyTranslated language="en-au">This booking is Non-Refundable and cannot be amended or modified.</PolicyTranslated>
                        <PolicyParameters>
                            <PolicyParameter days="365" charge="P">100</PolicyParameter>
                            <PolicyParameter days="0" charge="P">100</PolicyParameter>
                        </PolicyParameters>
                        <PolicyDates>
                            <PolicyDate after="2017-03-21">
                                <Rate exclusive="2399.68" tax="517.16" fees="0.00" inclusive="2916.84"/>
                            </PolicyDate>
                        </PolicyDates>
                    </Cancellation>
                </Room>
                <Room id="10538873" name="Castle View King Room" lineitemid="15" rateplan="B2B" ratetype="B2B" currency="AUD" model="Merchant" ratecategoryid="0" blockid="4905d3b6-bfd2-3a14-3516-a4e1b697642a">
                    <StandardTranslation>Castle View King Room</StandardTranslation>
                    <MaxRoomOccupancy normalbedding="2" extrabeds="0"/>
                    <RemainingRooms>54</RemainingRooms>
                    <RateInfo>
                        <Rate exclusive="507.57" tax="109.39" fees="0.00" inclusive="616.96"/>
                        <Included></Included>
                        <Excluded></Excluded>
                    </RateInfo>
                    <Cancellation>
                        <PolicyText language="en-us">Any cancellation received within 1 day prior to the arrival date will incur the first night's charge.</PolicyText>
                        <PolicyTranslated language="en-au">Any cancellation received within 1 day prior to the arrival date will incur the first night's charge.</PolicyTranslated>
                        <PolicyParameters>
                            <PolicyParameter days="1" charge="N">1</PolicyParameter>
                            <PolicyParameter days="0" charge="N">1</PolicyParameter>
                        </PolicyParameters>
                        <PolicyDates>
                            <PolicyDate before="2017-06-20">
                                <Rate exclusive="0.00" tax="0.00" fees="0.00" inclusive="0.00"/>
                            </PolicyDate>
                            <PolicyDate before="2017-06-21">
                                <Rate exclusive="507.57" tax="109.39" fees="0.00" inclusive="616.96"/>
                            </PolicyDate>
                            <PolicyDate after="2017-06-21">
                                <Rate exclusive="507.57" tax="109.39" fees="0.00" inclusive="616.96"/>
                            </PolicyDate>
                        </PolicyDates>
                    </Cancellation>
                </Room>
                <Room id="10539073" name="Castle View King Room" lineitemid="16" rateplan="B2B" ratetype="B2B" currency="AUD" model="Merchant" ratecategoryid="0" blockid="0287dc9c-c617-6e51-c3c5-53412ee35c1b">
                    <StandardTranslation>Castle View King Room</StandardTranslation>
                    <Benefits>
                        <Benefit id="1">
                            <Name>Breakfast</Name>
                            <Translation>Breakfast</Translation>
                        </Benefit>
                    </Benefits>
                    <MaxRoomOccupancy normalbedding="2" extrabeds="0"/>
                    <RemainingRooms>54</RemainingRooms>
                    <RateInfo>
                        <Rate exclusive="549.15" tax="118.35" fees="0.00" inclusive="667.50"/>
                        <Included></Included>
                        <Excluded></Excluded>
                    </RateInfo>
                    <Cancellation>
                        <PolicyText language="en-us">Any cancellation received within 1 day prior to the arrival date will incur the first night's charge.</PolicyText>
                        <PolicyTranslated language="en-au">Any cancellation received within 1 day prior to the arrival date will incur the first night's charge.</PolicyTranslated>
                        <PolicyParameters>
                            <PolicyParameter days="1" charge="N">1</PolicyParameter>
                            <PolicyParameter days="0" charge="N">1</PolicyParameter>
                        </PolicyParameters>
                        <PolicyDates>
                            <PolicyDate before="2017-06-20">
                                <Rate exclusive="0.00" tax="0.00" fees="0.00" inclusive="0.00"/>
                            </PolicyDate>
                            <PolicyDate before="2017-06-21">
                                <Rate exclusive="549.15" tax="118.35" fees="0.00" inclusive="667.50"/>
                            </PolicyDate>
                            <PolicyDate after="2017-06-21">
                                <Rate exclusive="549.15" tax="118.35" fees="0.00" inclusive="667.50"/>
                            </PolicyDate>
                        </PolicyDates>
                    </Cancellation>
                </Room>
                <Room id="10539079" name="Castle View King Room" lineitemid="17" rateplan="B2B" ratetype="B2B" currency="AUD" model="Merchant" ratecategoryid="0" blockid="e7a9971e-8e32-b9c3-f817-3cf644b9a549">
                    <StandardTranslation>Castle View King Room</StandardTranslation>
                    <MaxRoomOccupancy normalbedding="2" extrabeds="0"/>
                    <RemainingRooms>54</RemainingRooms>
                    <RateInfo>
                        <Rate exclusive="477.60" tax="102.93" fees="0.00" inclusive="580.53"/>
                        <Included></Included>
                        <Excluded></Excluded>
                    </RateInfo>
                    <Cancellation>
                        <PolicyText language="en-us">This booking is Non-Refundable and cannot be amended or modified.</PolicyText>
                        <PolicyTranslated language="en-au">This booking is Non-Refundable and cannot be amended or modified.</PolicyTranslated>
                        <PolicyParameters>
                            <PolicyParameter days="365" charge="P">100</PolicyParameter>
                            <PolicyParameter days="0" charge="P">100</PolicyParameter>
                        </PolicyParameters>
                        <PolicyDates>
                            <PolicyDate after="2017-03-21">
                                <Rate exclusive="1910.40" tax="411.72" fees="0.00" inclusive="2322.12"/>
                            </PolicyDate>
                        </PolicyDates>
                    </Cancellation>
                </Room>
                <Room id="10539086" name="Castle View King Room" lineitemid="18" rateplan="B2B" ratetype="B2B" currency="AUD" model="Merchant" ratecategoryid="0" blockid="3fd0e7cd-495e-c9bd-87e7-5dafdff24608">
                    <StandardTranslation>Castle View King Room</StandardTranslation>
                    <Benefits>
                        <Benefit id="1">
                            <Name>Breakfast</Name>
                            <Translation>Breakfast</Translation>
                        </Benefit>
                    </Benefits>
                    <MaxRoomOccupancy normalbedding="2" extrabeds="0"/>
                    <RemainingRooms>54</RemainingRooms>
                    <RateInfo>
                        <Rate exclusive="519.19" tax="111.89" fees="0.00" inclusive="631.08"/>
                        <Included></Included>
                        <Excluded></Excluded>
                    </RateInfo>
                    <Cancellation>
                        <PolicyText language="en-us">This booking is Non-Refundable and cannot be amended or modified.</PolicyText>
                        <PolicyTranslated language="en-au">This booking is Non-Refundable and cannot be amended or modified.</PolicyTranslated>
                        <PolicyParameters>
                            <PolicyParameter days="365" charge="P">100</PolicyParameter>
                            <PolicyParameter days="0" charge="P">100</PolicyParameter>
                        </PolicyParameters>
                        <PolicyDates>
                            <PolicyDate after="2017-03-21">
                                <Rate exclusive="2076.76" tax="447.56" fees="0.00" inclusive="2524.32"/>
                            </PolicyDate>
                        </PolicyDates>
                    </Cancellation>
                </Room>
                <Room id="10538876" name="Castle View Twin Room" lineitemid="19" rateplan="B2B" ratetype="B2B" currency="AUD" model="Merchant" ratecategoryid="0" blockid="7c7764aa-44a0-9d34-5218-b05fdebbfdc2">
                    <StandardTranslation>Castle View Twin Room</StandardTranslation>
                    <MaxRoomOccupancy normalbedding="2" extrabeds="0"/>
                    <RemainingRooms>8</RemainingRooms>
                    <RateInfo>
                        <Rate exclusive="507.57" tax="109.39" fees="0.00" inclusive="616.96"/>
                        <Included></Included>
                        <Excluded></Excluded>
                    </RateInfo>
                    <Cancellation>
                        <PolicyText language="en-us">Any cancellation received within 1 day prior to the arrival date will incur the first night's charge.</PolicyText>
                        <PolicyTranslated language="en-au">Any cancellation received within 1 day prior to the arrival date will incur the first night's charge.</PolicyTranslated>
                        <PolicyParameters>
                            <PolicyParameter days="1" charge="N">1</PolicyParameter>
                            <PolicyParameter days="0" charge="N">1</PolicyParameter>
                        </PolicyParameters>
                        <PolicyDates>
                            <PolicyDate before="2017-06-20">
                                <Rate exclusive="0.00" tax="0.00" fees="0.00" inclusive="0.00"/>
                            </PolicyDate>
                            <PolicyDate before="2017-06-21">
                                <Rate exclusive="507.57" tax="109.39" fees="0.00" inclusive="616.96"/>
                            </PolicyDate>
                            <PolicyDate after="2017-06-21">
                                <Rate exclusive="507.57" tax="109.39" fees="0.00" inclusive="616.96"/>
                            </PolicyDate>
                        </PolicyDates>
                    </Cancellation>
                </Room>
                <Room id="10540549" name="Castle View Twin Room" lineitemid="20" rateplan="B2B" ratetype="B2B" currency="AUD" model="Merchant" ratecategoryid="0" blockid="eaf44c26-bf66-706d-3dbd-4f6d6fdbaa0d">
                    <StandardTranslation>Castle View Twin Room</StandardTranslation>
                    <Benefits>
                        <Benefit id="1">
                            <Name>Breakfast</Name>
                            <Translation>Breakfast</Translation>
                        </Benefit>
                    </Benefits>
                    <MaxRoomOccupancy normalbedding="2" extrabeds="0"/>
                    <RemainingRooms>8</RemainingRooms>
                    <RateInfo>
                        <Rate exclusive="549.15" tax="118.35" fees="0.00" inclusive="667.50"/>
                        <Included></Included>
                        <Excluded></Excluded>
                    </RateInfo>
                    <Cancellation>
                        <PolicyText language="en-us">Any cancellation received within 1 day prior to the arrival date will incur the first night's charge.</PolicyText>
                        <PolicyTranslated language="en-au">Any cancellation received within 1 day prior to the arrival date will incur the first night's charge.</PolicyTranslated>
                        <PolicyParameters>
                            <PolicyParameter days="1" charge="N">1</PolicyParameter>
                            <PolicyParameter days="0" charge="N">1</PolicyParameter>
                        </PolicyParameters>
                        <PolicyDates>
                            <PolicyDate before="2017-06-20">
                                <Rate exclusive="0.00" tax="0.00" fees="0.00" inclusive="0.00"/>
                            </PolicyDate>
                            <PolicyDate before="2017-06-21">
                                <Rate exclusive="549.15" tax="118.35" fees="0.00" inclusive="667.50"/>
                            </PolicyDate>
                            <PolicyDate after="2017-06-21">
                                <Rate exclusive="549.15" tax="118.35" fees="0.00" inclusive="667.50"/>
                            </PolicyDate>
                        </PolicyDates>
                    </Cancellation>
                </Room>
                <Room id="10540555" name="Castle View Twin Room" lineitemid="21" rateplan="B2B" ratetype="B2B" currency="AUD" model="Merchant" ratecategoryid="0" blockid="64d7a58b-890d-fcaf-0d90-985e52737943">
                    <StandardTranslation>Castle View Twin Room</StandardTranslation>
                    <MaxRoomOccupancy normalbedding="2" extrabeds="0"/>
                    <RemainingRooms>8</RemainingRooms>
                    <RateInfo>
                        <Rate exclusive="477.60" tax="102.93" fees="0.00" inclusive="580.53"/>
                        <Included></Included>
                        <Excluded></Excluded>
                    </RateInfo>
                    <Cancellation>
                        <PolicyText language="en-us">This booking is Non-Refundable and cannot be amended or modified.</PolicyText>
                        <PolicyTranslated language="en-au">This booking is Non-Refundable and cannot be amended or modified.</PolicyTranslated>
                        <PolicyParameters>
                            <PolicyParameter days="365" charge="P">100</PolicyParameter>
                            <PolicyParameter days="0" charge="P">100</PolicyParameter>
                        </PolicyParameters>
                        <PolicyDates>
                            <PolicyDate after="2017-03-21">
                                <Rate exclusive="1910.40" tax="411.72" fees="0.00" inclusive="2322.12"/>
                            </PolicyDate>
                        </PolicyDates>
                    </Cancellation>
                </Room>
                <Room id="10540562" name="Castle View Twin Room" lineitemid="22" rateplan="B2B" ratetype="B2B" currency="AUD" model="Merchant" ratecategoryid="0" blockid="4dd7b421-0476-ea2a-c5de-34baa7235cf8">
                    <StandardTranslation>Castle View Twin Room</StandardTranslation>
                    <Benefits>
                        <Benefit id="1">
                            <Name>Breakfast</Name>
                            <Translation>Breakfast</Translation>
                        </Benefit>
                    </Benefits>
                    <MaxRoomOccupancy normalbedding="2" extrabeds="0"/>
                    <RemainingRooms>8</RemainingRooms>
                    <RateInfo>
                        <Rate exclusive="519.19" tax="111.89" fees="0.00" inclusive="631.08"/>
                        <Included></Included>
                        <Excluded></Excluded>
                    </RateInfo>
                    <Cancellation>
                        <PolicyText language="en-us">This booking is Non-Refundable and cannot be amended or modified.</PolicyText>
                        <PolicyTranslated language="en-au">This booking is Non-Refundable and cannot be amended or modified.</PolicyTranslated>
                        <PolicyParameters>
                            <PolicyParameter days="365" charge="P">100</PolicyParameter>
                            <PolicyParameter days="0" charge="P">100</PolicyParameter>
                        </PolicyParameters>
                        <PolicyDates>
                            <PolicyDate after="2017-03-21">
                                <Rate exclusive="2076.76" tax="447.56" fees="0.00" inclusive="2524.32"/>
                            </PolicyDate>
                        </PolicyDates>
                    </Cancellation>
                </Room>
                <Room id="10538878" name="Classic King Room" lineitemid="23" rateplan="B2B" ratetype="B2B" currency="AUD" model="Merchant" ratecategoryid="0" blockid="032fbb19-8508-1582-c21b-141958f12e9e">
                    <StandardTranslation>Classic King Room</StandardTranslation>
                    <MaxRoomOccupancy normalbedding="2" extrabeds="0"/>
                    <RemainingRooms>114</RemainingRooms>
                    <RateInfo>
                        <Rate exclusive="458.65" tax="98.85" fees="0.00" inclusive="557.50"/>
                        <Included></Included>
                        <Excluded></Excluded>
                    </RateInfo>
                    <Cancellation>
                        <PolicyText language="en-us">Any cancellation received within 1 day prior to the arrival date will incur the first night's charge.</PolicyText>
                        <PolicyTranslated language="en-au">Any cancellation received within 1 day prior to the arrival date will incur the first night's charge.</PolicyTranslated>
                        <PolicyParameters>
                            <PolicyParameter days="1" charge="N">1</PolicyParameter>
                            <PolicyParameter days="0" charge="N">1</PolicyParameter>
                        </PolicyParameters>
                        <PolicyDates>
                            <PolicyDate before="2017-06-20">
                                <Rate exclusive="0.00" tax="0.00" fees="0.00" inclusive="0.00"/>
                            </PolicyDate>
                            <PolicyDate before="2017-06-21">
                                <Rate exclusive="458.65" tax="98.85" fees="0.00" inclusive="557.50"/>
                            </PolicyDate>
                            <PolicyDate after="2017-06-21">
                                <Rate exclusive="458.65" tax="98.85" fees="0.00" inclusive="557.50"/>
                            </PolicyDate>
                        </PolicyDates>
                    </Cancellation>
                </Room>
                <Room id="10540603" name="Classic King Room" lineitemid="24" rateplan="B2B" ratetype="B2B" currency="AUD" model="Merchant" ratecategoryid="0" blockid="d0fd3656-12e6-7f38-409f-e8b05696885f">
                    <StandardTranslation>Classic King Room</StandardTranslation>
                    <Benefits>
                        <Benefit id="1">
                            <Name>Breakfast</Name>
                            <Translation>Breakfast</Translation>
                        </Benefit>
                    </Benefits>
                    <MaxRoomOccupancy normalbedding="2" extrabeds="0"/>
                    <RemainingRooms>114</RemainingRooms>
                    <RateInfo>
                        <Rate exclusive="500.23" tax="107.81" fees="0.00" inclusive="608.04"/>
                        <Included></Included>
                        <Excluded></Excluded>
                    </RateInfo>
                    <Cancellation>
                        <PolicyText language="en-us">Any cancellation received within 1 day prior to the arrival date will incur the first night's charge.</PolicyText>
                        <PolicyTranslated language="en-au">Any cancellation received within 1 day prior to the arrival date will incur the first night's charge.</PolicyTranslated>
                        <PolicyParameters>
                            <PolicyParameter days="1" charge="N">1</PolicyParameter>
                            <PolicyParameter days="0" charge="N">1</PolicyParameter>
                        </PolicyParameters>
                        <PolicyDates>
                            <PolicyDate before="2017-06-20">
                                <Rate exclusive="0.00" tax="0.00" fees="0.00" inclusive="0.00"/>
                            </PolicyDate>
                            <PolicyDate before="2017-06-21">
                                <Rate exclusive="500.23" tax="107.81" fees="0.00" inclusive="608.04"/>
                            </PolicyDate>
                            <PolicyDate after="2017-06-21">
                                <Rate exclusive="500.23" tax="107.81" fees="0.00" inclusive="608.04"/>
                            </PolicyDate>
                        </PolicyDates>
                    </Cancellation>
                </Room>
                <Room id="10540609" name="Classic King Room" lineitemid="25" rateplan="B2B" ratetype="B2B" currency="AUD" model="Merchant" ratecategoryid="0" blockid="33a4e876-170a-59f3-48ce-40e0d10b07bb">
                    <StandardTranslation>Classic King Room</StandardTranslation>
                    <MaxRoomOccupancy normalbedding="2" extrabeds="0"/>
                    <RemainingRooms>114</RemainingRooms>
                    <RateInfo>
                        <Rate exclusive="428.68" tax="92.39" fees="0.00" inclusive="521.07"/>
                        <Included></Included>
                        <Excluded></Excluded>
                    </RateInfo>
                    <Cancellation>
                        <PolicyText language="en-us">This booking is Non-Refundable and cannot be amended or modified.</PolicyText>
                        <PolicyTranslated language="en-au">This booking is Non-Refundable and cannot be amended or modified.</PolicyTranslated>
                        <PolicyParameters>
                            <PolicyParameter days="365" charge="P">100</PolicyParameter>
                            <PolicyParameter days="0" charge="P">100</PolicyParameter>
                        </PolicyParameters>
                        <PolicyDates>
                            <PolicyDate after="2017-03-21">
                                <Rate exclusive="1714.72" tax="369.56" fees="0.00" inclusive="2084.28"/>
                            </PolicyDate>
                        </PolicyDates>
                    </Cancellation>
                </Room>
                <Room id="10540616" name="Classic King Room" lineitemid="26" rateplan="B2B" ratetype="B2B" currency="AUD" model="Merchant" ratecategoryid="0" blockid="72107383-c594-c88a-79ef-1123122ebc97">
                    <StandardTranslation>Classic King Room</StandardTranslation>
                    <Benefits>
                        <Benefit id="1">
                            <Name>Breakfast</Name>
                            <Translation>Breakfast</Translation>
                        </Benefit>
                    </Benefits>
                    <MaxRoomOccupancy normalbedding="2" extrabeds="0"/>
                    <RemainingRooms>114</RemainingRooms>
                    <RateInfo>
                        <Rate exclusive="470.26" tax="101.35" fees="0.00" inclusive="571.61"/>
                        <Included></Included>
                        <Excluded></Excluded>
                    </RateInfo>
                    <Cancellation>
                        <PolicyText language="en-us">This booking is Non-Refundable and cannot be amended or modified.</PolicyText>
                        <PolicyTranslated language="en-au">This booking is Non-Refundable and cannot be amended or modified.</PolicyTranslated>
                        <PolicyParameters>
                            <PolicyParameter days="365" charge="P">100</PolicyParameter>
                            <PolicyParameter days="0" charge="P">100</PolicyParameter>
                        </PolicyParameters>
                        <PolicyDates>
                            <PolicyDate after="2017-03-21">
                                <Rate exclusive="1881.04" tax="405.40" fees="0.00" inclusive="2286.44"/>
                            </PolicyDate>
                        </PolicyDates>
                    </Cancellation>
                </Room>
                <Room id="10538894" name="Classic Suite" lineitemid="27" rateplan="B2B" ratetype="B2B" currency="AUD" model="Merchant" ratecategoryid="0" blockid="d5a10129-5cc6-0e32-69e7-3bb667a231f5">
                    <StandardTranslation>Classic Suite</StandardTranslation>
                    <MaxRoomOccupancy normalbedding="2" extrabeds="0"/>
                    <RemainingRooms>4</RemainingRooms>
                    <RateInfo>
                        <Rate exclusive="709.37" tax="152.88" fees="0.00" inclusive="862.25"/>
                        <Included></Included>
                        <Excluded></Excluded>
                    </RateInfo>
                    <Cancellation>
                        <PolicyText language="en-us">Any cancellation received within 1 day prior to the arrival date will incur the first night's charge.</PolicyText>
                        <PolicyTranslated language="en-au">Any cancellation received within 1 day prior to the arrival date will incur the first night's charge.</PolicyTranslated>
                        <PolicyParameters>
                            <PolicyParameter days="1" charge="N">1</PolicyParameter>
                            <PolicyParameter days="0" charge="N">1</PolicyParameter>
                        </PolicyParameters>
                        <PolicyDates>
                            <PolicyDate before="2017-06-20">
                                <Rate exclusive="0.00" tax="0.00" fees="0.00" inclusive="0.00"/>
                            </PolicyDate>
                            <PolicyDate before="2017-06-21">
                                <Rate exclusive="709.37" tax="152.88" fees="0.00" inclusive="862.25"/>
                            </PolicyDate>
                            <PolicyDate after="2017-06-21">
                                <Rate exclusive="709.37" tax="152.88" fees="0.00" inclusive="862.25"/>
                            </PolicyDate>
                        </PolicyDates>
                    </Cancellation>
                </Room>
                <Room id="10540840" name="Classic Suite" lineitemid="28" rateplan="B2B" ratetype="B2B" currency="AUD" model="Merchant" ratecategoryid="0" blockid="f4a5449d-42b7-355c-6cfa-2c720185e286">
                    <StandardTranslation>Classic Suite</StandardTranslation>
                    <MaxRoomOccupancy normalbedding="2" extrabeds="0"/>
                    <RemainingRooms>4</RemainingRooms>
                    <RateInfo>
                        <Rate exclusive="679.41" tax="146.43" fees="0.00" inclusive="825.84"/>
                        <Included></Included>
                        <Excluded></Excluded>
                    </RateInfo>
                    <Cancellation>
                        <PolicyText language="en-us">This booking is Non-Refundable and cannot be amended or modified.</PolicyText>
                        <PolicyTranslated language="en-au">This booking is Non-Refundable and cannot be amended or modified.</PolicyTranslated>
                        <PolicyParameters>
                            <PolicyParameter days="365" charge="P">100</PolicyParameter>
                            <PolicyParameter days="0" charge="P">100</PolicyParameter>
                        </PolicyParameters>
                        <PolicyDates>
                            <PolicyDate after="2017-03-21">
                                <Rate exclusive="2717.64" tax="585.72" fees="0.00" inclusive="3303.36"/>
                            </PolicyDate>
                        </PolicyDates>
                    </Cancellation>
                </Room>
            </Rooms>
        </Hotel>
    </Hotels>
</AvailabilityLongResponseV2>
`
