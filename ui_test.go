package sqliteadmin

import (
	"bytes"
	"io/fs"
	"strings"
	"testing"
)

func TestNativeTemplate(t *testing.T) {
	page, err := NewPage("blog", "example", "vi", map[string]string{"title":"<script>alert(1)</script>", "unknown":"not used"})
	if err != nil {t.Fatal(err)}
	var out bytes.Buffer
	if err := RenderContent(&out,page);err!=nil{t.Fatal(err)}
	s:=out.String()
	for _, want:=range []string{`data-site="blog"`,`data-name="example"`,`/sites/blog/databases`,"Về website","&lt;script&gt;alert(1)&lt;/script&gt;",`id="sq-table-select"`,`id="sq-edit"`}{
		if !strings.Contains(s,want){t.Errorf("missing %q",want)}
	}
	if strings.Contains(s,"<script>alert(1)")||strings.Contains(s,"not used"){t.Fatal("unescaped or unknown label")}
	out.Reset()
	if err:=RenderHead(&out);err!=nil{t.Fatal(err)}
	for _,f:=range []string{"manager.js","manager.css"}{
		if !strings.Contains(out.String(),"/static/sqliteadmin/"+f){t.Fatal("missing asset "+f)}
	}
}

func TestScopeAndLanguage(t *testing.T) {
	for _, pair := range [][2]string{{"../blog","db"},{"blog","../db"},{"blog","bad-name"},{"blog",""},{"<script>","db"}} {
		if _, err := NewPage(pair[0],pair[1],"en",nil);err==nil{t.Errorf("accepted unsafe scope %v",pair)}
	}
	en,err:=NewPage("blog","db","en",nil);if err!=nil{t.Fatal(err)}
	vi,err:=NewPage("blog","db","vi",nil);if err!=nil{t.Fatal(err)}
	if en.Labels["title"]==vi.Labels["title"]{t.Fatal("locale not applied")}
	if len(en.Labels)!=len(vi.Labels){t.Fatal("missing locale keys")}
	vi.Labels["title"]="modified"
	again,_:=NewPage("blog","db","vi",nil)
	if again.Labels["title"]=="modified"{t.Fatal("shared mutable labels")}
}
func TestAssetsAreOnlyNativeFiles(t *testing.T){
	files,err:=fs.ReadDir(Assets(),".");if err!=nil{t.Fatal(err)}
	if len(files)!=2{t.Fatalf("assets=%v",files)}
	js,err:=fs.ReadFile(Assets(),"manager.js");if err!=nil{t.Fatal(err)}
	css,err:=fs.ReadFile(Assets(),"manager.css");if err!=nil{t.Fatal(err)}
	if len(js)+len(css)>40*1024{t.Fatal("static resources exceeded size budget")}
	for _,bad:=range []string{"innerHTML","sqliteadmin.dev","plausible.joelseq.app","new Function"}{
		if strings.Contains(string(js),bad){t.Errorf("unwanted browser behavior: %s",bad)}
	}
	if !strings.Contains(string(js),"/databases/sqlite/api")||!strings.Contains(string(js),`credentials:"same-origin"`){
		t.Fatal("scoped API client missing")
	}
}
