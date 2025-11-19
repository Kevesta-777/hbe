package resource

import "html/template"

const PasswordResetTemplate string = `
Click here to reset your password: <a href="{{ .Link }}"> {{ .Link }} </a>
`

func CreatePasswordResetTemplate() *template.Template {

	t := template.New("MASTER")

	return template.Must(t.Parse(PasswordResetTemplate))
}
