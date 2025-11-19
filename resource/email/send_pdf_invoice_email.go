package resource

const EmailSendPdfInvoice string = `
  <p>Hi {{ .ContactName }},</p>
  <p>Hope you are well and had a good weekend</p>
  <p>Please find attached the statement for bookings made via Payment on Account from {{ .StatementFromDate }} to {{ .StatementToDate }}</p>
  <p>Thank you</p>
  <p>Kind Regards, <br />
  {{ .SenderName }}
  <br />
  </p>
`
