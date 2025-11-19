package resource

const EmailCustomizeQuotaFailure string = ` 
<p>Hi, Your customer {{.UserName}} tried to duplicate your template {{.TemplateCode}} starting on {{.StartDate}} but it wasn't available. They wanted to get in touch with you. Their email address was {{.EmailAddress}}.</p>
<p>Thanks,</p>
<p><a href="https://room-res.com">Room-Res.com</a></p>
`
