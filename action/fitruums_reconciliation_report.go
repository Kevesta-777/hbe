package action

import (
	"bytes"
	"fmt"
	"os"
	"roomres/model"
	"roomres/repository"
	"roomres/rrcontext"
	"roomres/utils"
	"strings"
	"time"
)

type FitruumsReconciliationReportAction struct {
	Context                        *rrcontext.Context
	LoyaltySummaryReportRepository repository.ILoyaltySummaryReportRepository
	ProfileRepository              repository.IProfileRepository

	ReportGeneratorAction *ReportGeneratorAction
	EmailClient           *utils.EmailClient
}

func NewFitruumsReconciliationReportAction(context *rrcontext.Context) *FitruumsReconciliationReportAction {
	return &FitruumsReconciliationReportAction{
		Context:                        context,
		LoyaltySummaryReportRepository: context.RepositoryFactory.CreateLoyaltySummaryReportRepository(),
		ProfileRepository:              context.RepositoryFactory.CreateProfileRepository(),
		ReportGeneratorAction:          NewReportGeneratorAction(context),
		EmailClient:                    utils.NewEmailClient(),
	}
}

func (m *FitruumsReconciliationReportAction) SentFitruumsReconciliationReport(currentDate time.Time) {
	//get emails from profile
	profile := m.Context.Profile
	emails := strings.Split(profile.GetVariableValueOrDefault(repository.ReconciliationEmailsEnum, ""), ",")
	emailFrom := &utils.EmailAddress{
		Email: os.Getenv("ROOMRES_AU_SUPPORT_EMAIL"),
	}
	emailTos := []*utils.EmailAddress{}
	for _, email := range emails {
		emailTos = append(emailTos, &utils.EmailAddress{Email: email})
	}

	var buf bytes.Buffer
	//var err error

	m.ReportGeneratorAction.GenerateReportRowBased("reconcilation-fitruums", model.NewStringReportProcessor(), model.NewExcelReportWriter(&buf))

	subject := fmt.Sprintf("Room-Res Reconciliation Report on %s", currentDate.Format(utils.LayoutDD_Month_YYYY))

	attachments := []*utils.EmailAttachment{}
	attachments = append(attachments, &utils.EmailAttachment{
		Type:      "application/vnd.ms-excel",
		Name:      fmt.Sprintf("%s.xls", subject),
		ContentId: subject,
		Payload:   buf.Bytes(),
	})

	m.EmailClient.SendEmailMulti(
		emailFrom,
		emailTos,
		&utils.EmailBody{
			Subject:  subject,
			HtmlBody: "Hi WebBeds Team, Please find attached our daily sales report. Regards, Room-Res.com",
			TextBody: "Hi WebBeds Team, Please find attached our daily sales report. Regards, Room-Res.com",
		},
		attachments,
	)
}
