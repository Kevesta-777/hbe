package resource

import "html/template"

const GenericActivationTemplate string = `
<!doctype html>
<html class="no-js" lang="en">
  <head>
    <meta charset="utf-8" />
    <meta name="viewport" content="width=device-width, initial-scale=1.0" />
    <style type="text/css">
    html, body { color:#333; font-size:14px; font-family:Helvetica, Arial, sans-serif; margin:0; }
    body { max-width:600px; padding:10px 20px; }
    </style>
  </head>
  <body>
  <p>Hi {{ .Agent.FirstName }},</p>

  <p>We are delighted to welcome you to Room-Res.com through our partnership with {{ .AffiliateProfile.Name }} - it’s great to have you on board. Your Room-Res.com account has now been created and is awaiting activation.</p>
  <p>Please click on the link below to set your account password and activate your account:</p>
  <p><a href="{{ .InviteLink }}" target="_blank">Activate Your Account</a></p>

  <p>Once you have activated your account, you will be able to login to Room-Res.com to check out our site, our offering and to start booking! </p>

  <p>In the coming days, we’ll email you some user reference guides for the key Room-Res tools and functionality. Additionally, a member of our team will be in touch over the coming weeks to welcome you onboard, and to answer any questions you might have. We also hope to meet you at one of the training webinars we have coming up - we’ll send you available dates in the coming weeks. Of course, if you have any questions in the meantime, please give us a call on 
	{{ if eq .Profile.Id 2 }}
1888 788 9644
	{{ else }}
02 8294 9690
	{{ end }}
 - we’d love to help.  
  </p>

  <p>At our core, Room-Res.com enables travel agents to quickly and simply find the best value hotels, transfers, attractions and car rentals for agents to book - highlighting agent-only rates that provide a competitive edge for agents and great deals for their customers.  We look forward to working with you and your colleagues, as we continue on our mission to help our agent partners win.</p>

  <p>Kind Regards,<br />

  The Room-Res.com team
  </body>
</html>
`

func CreateGenericActivationTemplate() *template.Template {

	t := template.New("MASTER")

	return template.Must(t.Parse(GenericActivationTemplate))
}
