package resource

import "html/template"

const MfaCodeTemplate string = `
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
    <p>Room-Res.com Verification Code is {{ .MfaCode }} , it will expire in 30 minutes.  </p>
  </body>
</html>
`

func CreateMfaCodeTemplate() *template.Template {

	t := template.New("MASTER")

	return template.Must(t.Parse(MfaCodeTemplate))
}
