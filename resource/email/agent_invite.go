package resource

import "html/template"

const AgentInvite string = `
<p>Hi {{ .User.FirstName }},</p>

<p>You have been invited to join {{ .Agency.Name }} on Room-Res.com. We are delighted to be working with {{ .Agency.Name }} - it’s our pleasure to welcome you onboard.</p>
<p>Your account has been created and is awaiting activation. Please click on the link below to set your account password and activate your account:</p>
<p><a href="{{ .InviteLink }}" target="_blank">Activate Your Account</a></p>

  <p>In the coming days, we’ll email you some user reference guides for the key Room-Res tools and functionality. We also hope to meet you at one of the training webinars we have coming up - we’ll send you available dates in the next few weeks. Of course, if you have any questions in the meantime, please give us a call on   
	{{ if eq .Profile.Id 2 }}
1888 788 9644
	{{ else }}
02 8294 9690
	{{ end }}
 or send us an email to 
	{{ if eq .Profile.Id 2 }}
us.support@room-res.com
	{{ else }}
support@room-res.com
	{{ end }}
 - we’d love to help.  
  </p>

<p>At Room-Res, our aim is to make it easy for you to build compelling and profitable hotel bookings and packages that you can effortlessly book as many times as you need, and also to make it really quick for you to create great-looking, high-converting online sales materials. In short, to give you a competitive edge and help you win. We look forward to our partnership.</p>

<p>Kind Regards,<br />

The Room-Res.com team
`

const AgentInvite_before_20210513 string = `
<p>Hi {{ .User.FirstName }},</p>

<p>You have been invited to join {{ .Agency.Name }} on Room-Res.com. Your account has been created and is awaiting activation.</p>
<p>Please click on the link below to set your account password and activate your account:</p>
<p><a href="{{ .InviteLink }}" target="_blank">Activate Your Account</a></p>

{{ template "SIGNATURE" . }}
`



func CreateAgentInviteEmailTemplate() *template.Template {

	master := CreateMasterEmailTemplate()

	template.Must(
		template.Must(
			master.New("CONTENT").Parse(AgentInvite),
		).New("SIGNATURE").Parse(EmailSignatureTemplate),
	)

	return master
}
