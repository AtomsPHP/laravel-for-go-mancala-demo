package resources

import (
	_ "embed"
	"encoding/json"
	"html/template"
	"strings"
)

//go:embed views/app.html
var shell string

func Page(token string, boot any) (string, error) {
	data, err := json.Marshal(boot)
	if err != nil {
		return "", err
	}
	return strings.NewReplacer("{{token}}", template.HTMLEscapeString(token), "{{boot}}", string(data)).Replace(shell), nil
}
