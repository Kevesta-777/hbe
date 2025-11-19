package resource

import "html/template"

//MARKET SPECIFIC LOGIC
const AgencyRegistrationAU string = `
<!doctype html>
<html class="no-js" lang="en">
  <head>
    <meta charset="utf-8" />
    <meta name="viewport" content="width=device-width, initial-scale=1.0" />
    <title>@yield('title')</title>
    <style type="text/css">
    html, body { color:#333; font-size:14px; font-family:Helvetica, Arial, sans-serif; margin:0; }
    body { max-width:600px; padding:10px 20px; }
    </style>
  </head>
  <body>
    <p>Hi {{ .AgentName }},</p>

	<p>Thanks very much for registering your travel agency to use Room-Res.com, the wholesale hotel platform built exclusively for agents.</p>
	<p>We are just registering your account, and will be back in touch within the next working day to confirm the details. If you are looking for immediate access to make a booking, please give us a call on +61 2 8294 9690.</p>

    <p>Kind Regards,<br />
    The&nbsp;<a href="https://room-res.com" target="_blank">Room-Res.com</a>&nbsp;team
    </p>
  </body>
</html>
`

const AgencyRegistrationUS string = `
<!doctype html>
<html class="no-js" lang="en">
  <head>
    <meta charset="utf-8" />
    <meta name="viewport" content="width=device-width, initial-scale=1.0" />
    <title>@yield('title')</title>
    <style type="text/css">
    html, body { color:#333; font-size:14px; font-family:Helvetica, Arial, sans-serif; margin:0; }
    body { max-width:600px; padding:10px 20px; }
    </style>
  </head>
  <body>
    <p>Dear {{ .AgentName }},</p>

	<p>Thank you for registering your travel agency with Room-Res.com, the B2B hotel platform built exclusively for travel agents.</p>
	<p>Please allow up to 48 business hours for the processing of your Room-Res.com account registration. Within this timeframe, we will reach out with any questions we may have. Once approved, you will be notified via email and you may begin booking on Room-Res.com. You can then update your banking details and W-9 information within your profile.</p>

    <p>Kind Regards,<br />
    The&nbsp;<a href="https://room-res.com" target="_blank">Room-Res.com</a>&nbsp;team
    </p>
  </body>
</html>
`

const AgencyRegistrationNZ string = `
<!doctype html>
<html class="no-js" lang="en">
  <head>
    <meta charset="utf-8" />
    <meta name="viewport" content="width=device-width, initial-scale=1.0" />
    <title>@yield('title')</title>
    <style type="text/css">
    html, body { color:#333; font-size:14px; font-family:Helvetica, Arial, sans-serif; margin:0; }
    body { max-width:600px; padding:10px 20px; }
    </style>
  </head>
  <body>
    <p>Dear {{ .AgentName }},</p>

	<p>Thank you for registering your travel agency with Room-Res.com, the B2B hotel platform built exclusively for travel agents.</p>
	<p>Please allow 48 business hours for the processing of your Room-Res.com account registration. Within this timeframe we will send you a W-9 form that you will just need to check, sign and send back to us. We will then approve your account and notify you via email that you are approved and ready to begin booking on Room-Res.com.</p>

    <p>Kind Regards,<br />
    The&nbsp;<a href="http://room-res.com" target="_blank">Room-Res.com</a>&nbsp;team
    </p>
  </body>
</html>
`
const AgencyRegistrationIN string = `
<!doctype html>
<html class="no-js" lang="en">
  <head>
    <meta charset="utf-8" />
    <meta name="viewport" content="width=device-width, initial-scale=1.0" />
    <title>@yield('title')</title>
    <style type="text/css">
    html, body { color:#333; font-size:14px; font-family:Helvetica, Arial, sans-serif; margin:0; }
    body { max-width:600px; padding:10px 20px; }
    </style>
  </head>
  <body>
    <p>Dear {{ .AgentName }},</p>

	<p>Thank you for registering your travel agency with Room-Res.com, the B2B hotel platform built exclusively for travel agents.</p>
	<p>Please allow 48 business hours for the processing of your Room-Res.com account registration. Within this timeframe we will send you a W-9 form that you will just need to check, sign and send back to us. We will then approve your account and notify you via email that you are approved and ready to begin booking on Room-Res.com.</p>

    <p>Kind Regards,<br />
    The&nbsp;<a href="http://room-res.com" target="_blank">Room-Res.com</a>&nbsp;team
    </p>
  </body>
</html>
`

//MARKET SPECIFIC LOGIC
func CreateAgencyRegistrationAU() *template.Template {

	t := template.New("MASTER")

	return template.Must(t.Parse(AgencyRegistrationAU))
}

func CreateAgencyRegistrationUS() *template.Template {

	t := template.New("MASTER")

	return template.Must(t.Parse(AgencyRegistrationUS))
}

func CreateAgencyRegistrationNZ() *template.Template {

	t := template.New("MASTER")

	return template.Must(t.Parse(AgencyRegistrationNZ))
}
func CreateAgencyRegistrationIN() *template.Template {

	t := template.New("MASTER")

	return template.Must(t.Parse(AgencyRegistrationIN))
}
