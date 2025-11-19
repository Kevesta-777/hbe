package email

import (
	"bytes"
	"fmt"
	"html/template"
	"os"
	"roomres/action/gst"
	"roomres/action/hotelprovidercontent"
	"roomres/hbemodels/models"
	"roomres/repository"
	"roomres/rrcontext"
	"roomres/utils"
	"strconv"
	//wkhtmltopdf "github.com/SebastiaanKlippert/go-wkhtmltopdf"
)

type EmailAction struct {
	Context *rrcontext.Context

	EmailClient *utils.EmailClient
	PdfClient   *utils.PdfClient

	BookingRepository              repository.IBookingRepository
	BookingItineraryRepository     repository.IBookingItineraryRepository
	UserRepository                 repository.IUserRepository
	AgencyRepository               repository.IAgencyRepository
	ProfileRepository              repository.IProfileRepository
	AffiliateProfileRepository     repository.IAffiliateProfileRepository
	ProviderRepository             repository.IProviderRepository
	HotelRepository                repository.IHotelRepository
	TransferBookingRepository      repository.ITransferBookingRepository
	ExcelReportRepository          repository.IExcelReportRepository
	DsPartnerRepository            repository.IDsPartnerRepository
	MerchpageRepository            repository.IMerchpageRepository
	MerchpageDestinationRepository repository.IMerchpageDestinationRepository
	AttractionIndexRepository      repository.IAttractionIndexRepository

	GstAction                  *gst.GstAction
	HotelProviderContentAction *hotelprovidercontent.HotelProviderContentAction
}

func NewEmailAction(context *rrcontext.Context) *EmailAction {
	return &EmailAction{
		Context: context,

		EmailClient: utils.NewEmailClient(),
		PdfClient:   utils.NewPdfClient(context.Log),

		BookingRepository:              context.RepositoryFactory.CreateBookingRepository(),
		BookingItineraryRepository:     context.RepositoryFactory.CreateBookingItineraryRepository(),
		UserRepository:                 context.RepositoryFactory.CreateUserRepository(),
		AgencyRepository:               context.RepositoryFactory.CreateAgencyRepository(),
		ProfileRepository:              context.RepositoryFactory.CreateProfileRepository(),
		AffiliateProfileRepository:     context.RepositoryFactory.CreateAffiliateProfileRepository(),
		ProviderRepository:             context.RepositoryFactory.CreateProviderRepository(),
		HotelRepository:                context.RepositoryFactory.CreateHotelRepository(),
		TransferBookingRepository:      context.RepositoryFactory.CreateTransferBookingRepository(),
		ExcelReportRepository:          context.RepositoryFactory.CreateExcelReportRepository(),
		DsPartnerRepository:            context.RepositoryFactory.CreateDsPartnerRepository(),
		MerchpageRepository:            context.RepositoryFactory.CreateMerchpageRepository(),
		MerchpageDestinationRepository: context.RepositoryFactory.CreateMerchpageDestinationRepository(),
		AttractionIndexRepository:      context.RepositoryFactory.CreateAttractionIndexRepository(),

		GstAction:                  gst.NewGstAction(context),
		HotelProviderContentAction: hotelprovidercontent.NewHotelProviderContentAction(context),
	}
}

func ExecuteTemplate(template *template.Template, data interface{}) (string, error) {

	var output *bytes.Buffer = bytes.NewBufferString("")

	err := template.Execute(output, data)

	if err != nil {
		return "", err
	}

	//fmt.Printf("template :::  %s\n", output.String())

	return output.String(), nil
}

func (m *EmailAction) GenerateEmailFrom(profile *repository.Profile, affiliateProfile *repository.AffiliateProfile) *utils.EmailAddress {

	emailAddress := &utils.EmailAddress{}

	if profileContent, ok := affiliateProfile.AffiliateProfileDetails.ProfileContent[strconv.Itoa(profile.Id)]; ok {

		emailAddress.Email = profileContent.Support.SupportEmail
		emailAddress.Name = profileContent.Support.SupportEmailName
	} else {

		emailAddress.Email = os.Getenv("ROOMRES_AU_SUPPORT_EMAIL")
		emailAddress.Name = os.Getenv("ROOMRES_AU_BOOKING_EMAIL_NAME")
	}

	return emailAddress
}

func (m *EmailAction) GenerateBookingProviderInfo(booking *repository.Booking) string {

	switch booking.ProviderId {
	case models.EAN, models.EANPKG, models.RapidOTA, models.RapidPKG:
		return "This booking has been supplied by Travelscape LLC."
	case models.GTA:
		return "This booking is payable through GTA."
	case models.Hotelbeds:

		providerBookingInfo := booking.BookingDetails.ExtractProviderBookingInfo()

		if providerBookingInfo.Hotel != nil && providerBookingInfo.Hotel != nil && providerBookingInfo.Hotel.Supplier.Name != "" {

			supplierName := providerBookingInfo.Hotel.Supplier.Name
			vat := ""
			if providerBookingInfo.Hotel.Supplier.VatNumber != "" {
				vat = "VAT: " + providerBookingInfo.Hotel.Supplier.VatNumber
			}
			bookingReference := booking.ProviderBookingRef

			return fmt.Sprintf("Payable through %s, acting as agent for the service operating company, details of which can be provided upon request. %s Reference: %s", supplierName, vat, bookingReference)
		}

		return ""
	case models.Agoda:
		return ""
	case models.JAC:
		return fmt.Sprintf("This booking is payable through %s.", booking.SupplierName)
	case models.DOTW:
		return "This booking is payable through DESTINATIONS OF THE WORLD."
	case models.DOTWPromo:
		return "This booking is payable through DESTINATIONS OF THE WORLD."
	case models.TeamAmerica:
		return "This booking is payable through TEAM AMERICA."
	case models.Webbeds:
		return "This booking is payable through FIT Ruums."
	case models.DerbyFlightcentre:
		return "This booking was confirmed and provided by the Global Procurement Network."
	case models.DirectSupplier:
		return "Confirmed and paid for by Arrivia."
	case models.Dida:
		return "This booking is payable through Dida Travel."
	case models.Restel:
		return "This booking is payable through Restel."

	default:
		return ""
	}
}

func (m *EmailAction) GenerateCompanyInfo(profileId, affiliateProfileId int) string {

	const (
		roomresUsPromo string = "booking.roomres-promo"
		roomresAuPromo string = "booking.roomres-promo-au"
		roomresNzPromo string = "booking.roomres-promo-nz"
		roomresInPromo string = "booking.roomres-promo-in"
	)

	var companyInfoKey string = ""

	if affiliateProfileId == 1 {
		if profileId == 2 {
			companyInfoKey = roomresUsPromo
		} else if profileId == 3 {
			companyInfoKey = roomresNzPromo
		} else if profileId == 4 {
			companyInfoKey = roomresInPromo
		} else {
			companyInfoKey = roomresAuPromo
		}
	} else {

		affiliateProfile := m.AffiliateProfileRepository.Get(affiliateProfileId)
		companyInfoKey = affiliateProfile.AffiliateProfileDetails.EmailSignature
	}

	//MARKET SPECIFIC LOGIC
	companyInfos := map[string]string{
		roomresUsPromo: `Thanks for using Room-res.com to process your booking. Room-res.com is a wholesale travel online platform created with one goal in mind… To make it easy for agents to find and book the best hotel for their customers - the hotel that offers the customer the best value and optimises the profit for the agent.<br />
		Room-res.com is a trading name of Anything Else Travel Pty Ltd. ATAS Accreditation No: A13809. Anything Else Travel Pty Ltd ABN 24 610 780 320.`,
		roomresNzPromo: `Thanks for using Room-res.com to process your booking. Room-res.com is a wholesale travel online platform created with one goal in mind… To make it easy for agents to find and book the best hotel for their customers - the hotel that offers the customer the best value and optimises the profit for the agent.<br />
		Room-res.com is a trading name of Anything Else Travel Pty Ltd. ATAS Accreditation No: A13809. Anything Else Travel Pty Ltd ABN 24 610 780 320.`,
		roomresAuPromo: `Thanks for using Room-res.com to process your booking. Room-res.com is a wholesale travel online platform created with one goal in mind… To make it easy for agents to find and book the best hotel for their customers - the hotel that offers the customer the best value and optimises the profit for the agent.<br />
		Room-res.com is a trading name of Anything Else Travel Pty Ltd. ATAS Accreditation No: A13809. Anything Else Travel Pty Ltd ABN 24 610 780 320.`,
		"booking.buzzee-promo": `Thanks for using Buzzee Travel to process your booking. Buzzee Travel is an affiliate of Room-res.com, an online hotel platform created with one goal in mind… To make it easy for travel agents to find and book the best hotel for their customers - the hotels that offers the customer the best value that only agents can provide.<br />
		Room-res.com is a trading name of Anything Else Travel Pty Ltd. ATAS Accreditation No: A13809. Anything Else Travel Pty Ltd ABN 24 610 780 320.`,
	}

	if info, ok := companyInfos[companyInfoKey]; ok {
		return info
	}

	return ""
}

/*
'roomres-promo' => 'Thanks for using Room-res.com to process your booking. Room-res.com is a wholesale travel online platform created with one goal in mind… To make it easy for agents to find and book the best hotel for their customers - the hotel that offers the customer the best value and optimises the profit for the agent.<br />
Room-res.com is a trading name of Anything Else Travel Pty Ltd. ATAS Accreditation No: A13809. Anything Else Travel Pty Ltd ABN 24 610 780 320.',
'roomres-promo-au' => 'Thanks for using Room-res.com to process your booking. Room-res.com is a wholesale travel online platform created with one goal in mind… To make it easy for agents to find and book the best hotel for their customers - the hotel that offers the customer the best value and optimises the profit for the agent.<br />
Room-res.com is a trading name of Anything Else Travel Pty Ltd. ATAS Accreditation No: A13809. Anything Else Travel Pty Ltd ABN 24 610 780 320.',
'buzzee-promo' => 'Thanks for using Buzzee Travel to process your booking. Buzzee Travel is an affiliate of Room-res.com, an online hotel platform created with one goal in mind… To make it easy for travel agents to find and book the best hotel for their customers - the hotels that offers the customer the best value that only agents can provide.<br />
Room-res.com is a trading name of Anything Else Travel Pty Ltd. ATAS Accreditation No: A13809. Anything Else Travel Pty Ltd ABN 24 610 780 320.'


*/

/*
"supplier": {"name": "HOTELBEDS USA, INC", "vatNumber": "592952685"}

switch($this->provider_id) {
	case RoomRes::EAN:
	case RoomRes::EANPKG:
		return 'This booking has been supplied by Travelscape LLC.';
	case RoomRes::GTA:
		return 'This booking is payable through GTA.';
	case RoomRes::MIKINET:
		return 'This booking is payable through Miki Travel for whom Room-res.com acts as an agent.';
	case RoomRes::HOTELBEDS:
		$providerBooking = $this->providerBooking;
		if ($providerBooking && isset($providerBooking->hotel) && isset($providerBooking->hotel->supplier) && isset($providerBooking->hotel->supplier->name)) {
			$replacements = [
				':supplierName' => $providerBooking->hotel->supplier->name,
				':vat' => isset($providerBooking->hotel->supplier->vatNumber) ? 'VAT: ' . $providerBooking->hotel->supplier->vatNumber : '',
				':bookingRef' => $this->booking_ref,
			];
			return str_replace(array_keys($replacements), array_values($replacements), 'Payable through :supplierName, acting as agent for the service operating company, details of which can be provided upon request. :vat Reference: :bookingRef');
		}
		return '';
	case RoomRes::AGODA:
			return '';
	case RoomRes::JAC:
			return 'This booking is payable through '.$this->supplier_name.'.';
	case RoomRes::CTRIP:
			return 'This booking is payable through Ctrip.';
	case RoomRes::DOTW:
			return 'This booking is payable through DESTINATIONS OF THE WORLD.';
	default:
		return '';
}




func (m *EmailAction) GeneratePdf(html string) []byte {

	pdfg, err := wkhtmltopdf.NewPDFGenerator()
	if err != nil {
		log.Fatal(err)
	}

	pdfg.Dpi.Set(300)
	pdfg.Orientation.Set(wkhtmltopdf.OrientationPortrait)
	pdfg.Grayscale.Set(false)
	pdfg.PageSize.Set(wkhtmltopdf.PageSizeA4)

	pdfg.AddPage(wkhtmltopdf.NewPageReader(strings.NewReader(html)))

	// Create PDF document in internal buffer
	err = pdfg.Create()
	if err != nil {
		log.Fatal(err)
	}

	return pdfg.Bytes()
}
*/
