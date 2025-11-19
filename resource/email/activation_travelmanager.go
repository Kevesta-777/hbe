package resource

import "html/template"

const TravelManagerActivationTemplate string = `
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
    <p>Hi {{ .Agent.FirstName }},</p>

	<p>Thanks very much for registering with Room-Res.com through the TravelManagers partnership. We are delighted to have you on board. Your TravelManagers on Room-Res.com account has now been created and is awaiting activation.</p>

    <p>Please click on the link below to set your account password and activate your account:</p>
    <p><a href="{{ .InviteLink }}" target="_blank">Activate Your Account</a></p>

    <p>Once you have activated your account, you will be able to immediately start booking. You will see when you login that you have been upgraded to Gold status in our loyalty program and have received a $10 Room-Res Rewards points bonus.</p>

    <p>In the meantime, welcome onboard.  We look forward to our partnership.</p>

    <p>Kind Regards,<br />
    The&nbsp;<a href="https://room-res.com" target="_blank">Room-Res.com</a>&nbsp;team
    </p>
  </body>
</html>
`

func CreateTravelManagerActivationTemplate() *template.Template {

	t := template.New("MASTER")

	return template.Must(t.Parse(TravelManagerActivationTemplate))
}
