package resource

import "html/template"

const WestaActivationTemplate string = `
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

    <p>As a member of WESTA, we are delighted to invite you to join WESTA on <a href="https://room-res.com" target="_blank">Room-Res.com</a>. Your account has now been created and is awaiting activation.</p>
    <p>Please click on the link below to set your account password and activate your account:</p>
    <p><a href="{{ .InviteLink }}" target="_blank">Activate Your Account</a></p>

    <p>Once your account is activated, you will be able to immediately start booking.  At that time, you will also be able to register your agents under your WESTA/Room-Res.com account.</p>

    <p>Additionally, a member of our team will be in touch over the coming weeks to welcome you onboard, and to answer any questions you might have pertaining to <a href="https://room-res.com" target="_blank">Room-Res.com</a></p>

    <p>In the meantime, welcome onboard.  We look forward to our partnership.</p>

    <p>Kind Regards,<br />
    Linda Lossing<br />
    Head Of North America<br />
    <a href="https://room-res.com" target="_blank">Room-Res.com</a>
    </p>
  </body>
</html>
`

func CreateWestaActivationTemplate() *template.Template {

	t := template.New("MASTER")

	return template.Must(t.Parse(WestaActivationTemplate))
}
