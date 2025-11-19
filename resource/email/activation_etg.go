package resource

import "html/template"

const ETGActivationTemplate string = `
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

	<p>We are delighted to welcome you to Room-Res.com through our partnership with Express Travel Group - it’s great to have you on board. As an Independent Travel Advisor your Express Travel Group on Room-Res.com account has now been created and is awaiting activation.</p>

    <p>Please click on the link below to set your account password and activate your account:</p>
    <p><a href="{{ .InviteLink }}" target="_blank">Activate Your Account</a></p>

    <p>Once you have activated your account, you will be able to immediately start booking.</p>

    <p>In the coming days, we’ll email you some user reference guides for the key Room-Res tools and functionality. We know you have a lot of new systems to get up to speed on in the coming weeks, so we are planning on holding Room-Res training sessions after Easter. In the meantime, if you have any questions, please give us a call on 02 8294 9690 - we’d love to help.</p>

	<p>At Room-Res, our aim is to make it easy for you to build compelling and profitable packages that you can effortlessly book multiple times, and also to make it really quick for you to create great-looking, high-converting online sales materials. In short, to give you a competitive edge and help you win. It’s been a tough 12 months with COVID, but we are genuinely excited about the bounce back as borders start to open. We look forward to our partnership.</p>

    <p>Kind Regards,<br />
    The&nbsp;<a href="https://room-res.com" target="_blank">Room-Res.com</a>&nbsp;team
    </p>
  </body>
</html>
`

func CreateETGActivationTemplate() *template.Template {

	t := template.New("MASTER")

	return template.Must(t.Parse(ETGActivationTemplate))
}
