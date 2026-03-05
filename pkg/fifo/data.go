package fifo

import "text/template"

var (
	tmpl = template.Must(template.New("bus").Parse(`{ "time":"{{.Now}}", "id":{{.Idx}}, "subject":"{{.Subject}}", "data": {{.Data}} }
	`))
)

type data struct {
	Now     string
	Idx     int
	Subject string
	Data    any
}
