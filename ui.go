// Package sqliteadmin embeds the Mini Panel SQLite browser's native HTML and
// static resources. It does not open a database, create a listener, or authorize
// requests. The parent Panel owns the authentication and SQLite worker.
package sqliteadmin

import (
	"bytes"
	"embed"
	"fmt"
	"html/template"
	"io"
	"io/fs"
	"regexp"
)

//go:embed templates/manager.html
var Fragment string

//go:embed static/manager.css static/manager.js
var assets embed.FS

// Assets exposes only the two immutable embedded files. The parent application
// mounts them below /static/sqliteadmin/ on the existing HTTP listener.
func Assets() fs.FS {
	sub, err := fs.Sub(assets, "static")
	if err != nil {
		panic(err)
	}
	return sub
}

var sitePattern = regexp.MustCompile(`^[a-zA-Z0-9_-]{1,64}$`)
var idPattern = regexp.MustCompile(`^[a-z0-9][a-z0-9_]{0,31}$`)

// Page is the isolated view model for the embedded HTML fragment. The server
// must authorize the supplied scope before rendering it.
type Page struct {
	Site, Name, Language string
	Labels map[string]string
}

// NewPage sets default labels and supports overriding them using the Panel's
// own translation catalog. It validates identifiers, not authorization.
func NewPage(site, name, language string, overrides map[string]string) (Page, error) {
	if !sitePattern.MatchString(site) || !idPattern.MatchString(name) {
		return Page{}, fmt.Errorf("invalid SQLite site or database ID")
	}
	p := Page{Site: site, Name: name, Language: language, Labels: labels(language)}
	for k, v := range overrides {
		if _, ok := p.Labels[k]; ok && v != "" {
			p.Labels[k] = v
		}
	}
	return p, nil
}

var fragment = template.Must(template.New("sqliteadmin").Parse(Fragment))

// RenderContent writes the escaped HTML fragment for an already-authorized
// page. The Panel may instead parse Fragment into its existing template set.
func RenderContent(w io.Writer, p Page) error {
	var b bytes.Buffer
	if err := fragment.ExecuteTemplate(&b, "sqliteadmin-content", p); err != nil {
		return err
	}
	_, err := w.Write(b.Bytes())
	return err
}

// RenderHead writes the two static resource tags. Embed this in the existing
// Mini Panel head; no inline JavaScript or external resource is needed.
func RenderHead(w io.Writer) error {
	return fragment.ExecuteTemplate(w, "sqliteadmin-head", nil)
}
