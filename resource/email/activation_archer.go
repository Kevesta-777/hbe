package resource

import "html/template"

const ArcherActivationTemplate string = `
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
    <p>Dear {{ .Agent.FirstName }},</p>

    <p>As a member of Archer Travel Group, we are delighted to invite you to activate your <a href="https://room-res.com" target="_blank">Room-Res.com</a> account.</p>
    <p>Please click on the link below to set your account password and activate your account:</p>
    <p><a href="{{ .InviteLink }}" target="_blank">Activate Your Account</a></p>

    <p>Once your account is activated, you will be able to immediately start booking on <a href="https://room-res.com" target="_blank">Room-Res.com</a></p>

    <p>Once you have activated your <a href="https://room-res.com" target="_blank">Room-Res.com</a> if you have any questions or need any assistance in booking on <a href="https://room-res.com" target="_blank">Room-Res.com</a> please don’t hesitate to reach out to us via email at us.support@room-res.com</p>

    <p>In the meantime, welcome on board.  We look forward to our partnership.</p>

    <p>Kind Regards,<br />
    Linda Lossing<br />
    Head Of North America<br />
    <a href="https://room-res.com" target="_blank">Room-Res.com</a>
    </p>
  </body>
</html>
`

func CreateArcherActivationTemplate() *template.Template {

	t := template.New("MASTER")

	return template.Must(t.Parse(ArcherActivationTemplate))
}
