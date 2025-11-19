package resource

import "html/template"

const MilesActivationTemplate string = `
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

	<p>Your 1000 Mile Travel Group on Room-Res.com account has now been created and is awaiting activation.</p>

    <p>Please click on the link below to set your account password and activate your account:</p>
    <p><a href="{{ .InviteLink }}" target="_blank">Activate Your Account</a></p>

    <p>Once you have activated your account, you will be able to login to the 1000 Mile Travel Group co-branded version of Room-Res and check out our site and offering.</p>

	<p>Additionally, a member of our team will be in touch over the coming weeks to welcome you onboard, and to answer any questions you might have. We also hope to meet you at the training webinar on Feb 4th at 2pm.</p>

    <p>In the meantime, welcome onboard.  We look forward to our partnership.</p>

    <p>Kind Regards,<br />
    The&nbsp;<a href="https://room-res.com" target="_blank">Room-Res.com</a>&nbsp;team
    </p>
  </body>
</html>
`

func CreateMilesActivationTemplate() *template.Template {

	t := template.New("MASTER")

	return template.Must(t.Parse(MilesActivationTemplate))
}
