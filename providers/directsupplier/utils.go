package directsupplier

import (
	"fmt"
	"roomres/hbemodels/models"
	"roomres/model/directsupplier"
	"roomres/repository"
	"roomres/utils"
	"sync"
	"time"
)

type ClosableChannelPayload func(channel chan interface{})
type ClosableChannel struct {
	Channel  chan interface{}
	IsClosed bool
	Lock     sync.Mutex
}

func NewClosableChannel() *ClosableChannel {
	return &ClosableChannel{IsClosed: false, Channel: make(chan interface{})}
}

func (m *ClosableChannel) Close() {
	m.Lock.Lock()
	m.IsClosed = true
	close(m.Channel)
	m.Lock.Unlock()
}

func (m *ClosableChannel) Execute(payload ClosableChannelPayload) {

	m.Lock.Lock()
	if !m.IsClosed {
		payload(m.Channel)
	}
	m.Lock.Unlock()
}

func GenerateCancellationPolicyShort(commissionProvider models.ICommissionProvider, dsCancelPolicy *directsupplier.CancellationPolicy, numberOfRooms int, checkIn time.Time) (string, string, string) {

	if dsCancelPolicy == nil || len(dsCancelPolicy.Items) == 0 {
		return "This booking is non-refundable.", "", ""
	}

	startDate := dsCancelPolicy.Items[0].DateFrom
	//endStr := strings.Split(dsCancelPolicy.Items[0].End, "T")[0]
	//endDate, _ := time.Parse(layout, endStr)

	for _, cancelPenalty := range dsCancelPolicy.Items {
		tempDate := cancelPenalty.DateFrom
		if !startDate.Before(tempDate) {
			startDate = tempDate
		}
	}

	freeEndDate := startDate.AddDate(0, 0, -1)

	policyText := fmt.Sprintf("The following cancellation fees apply:<br />FREE Cancellation until %s<br/>", freeEndDate.Format("02-Jan-2006"))
	finalFreeCancelStr := ""
	cancellationDeadline := ""

	if time.Now().UTC().Before(startDate) {
		for index, cancelPenalty := range dsCancelPolicy.Items {
			if index > 0 {
				policyText += fmt.Sprintf(" until %s.<br/>", cancelPenalty.DateFrom.AddDate(0, 0, -1).Format("02-Jan-2006"))
			}

			var total float32 = commissionProvider.CalculateSellRate(float32(cancelPenalty.TotalPenalty) / 100.0)

			policyText += fmt.Sprintf("$%.2f from %s", total, cancelPenalty.DateFrom.Format("02-Jan-2006"))
		}

		policyText += fmt.Sprintf(" until %s.<br/>", checkIn.AddDate(0, 0, -1).Format("02-Jan-2006"))
		policyText += fmt.Sprintf("From %s No show charge is 100%% of the booking value.", checkIn.Format("02-Jan-2006"))

		if numberOfRooms > 1 {

			policyTextTmp := ""

			for i := 1; i <= numberOfRooms; i++ {

				if i > 1 {
					policyTextTmp += "<br />"
				}

				policyTextTmp += fmt.Sprintf("<b>Room %d :</b><br /> %s", i, policyText)
			}

			policyText = policyTextTmp
		}

		finalFreeCancelStr = fmt.Sprintf("FREE Cancellation until %s 12:00", freeEndDate.Format("02-Jan-2006"))
		cancellationDeadline = freeEndDate.Format(utils.LayoutYYYYMMDD)
	}

	return policyText, finalFreeCancelStr, cancellationDeadline
}
func GenerateCancellationPolicyItem(room *directsupplier.Room) *repository.DetailedCancellationPolicy {

	var cancellationPolicyItems []*repository.DetailedCancellationPolicyItem

	if room.CancellationPolicy != nil && room.CancellationPolicy.Items != nil {

		for _, policyItem := range room.CancellationPolicy.Items {
			detailsCancellation := &repository.DetailedCancellationPolicyItem{
				FromDate:     utils.ConvertTimeToStringWithFormat(policyItem.DateFrom, utils.LayoutYYYYMMDD),
				PenaltyValue: float32(policyItem.TotalPenalty),
			}
			cancellationPolicyItems = append(cancellationPolicyItems, detailsCancellation)
		}
	}
	cancellationPolicy := repository.DetailedCancellationPolicy{
		Items: cancellationPolicyItems,
	}
	return &cancellationPolicy

}
