// Only used by browser tests. This is not a real or production SQLite API.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"html"
	"log"
	"net/http"
	"sync"

	ui "github.com/marixdev/mpn-sqliteadmin"
)

func main() {
	addr:=flag.String("addr","127.0.0.1:8090","test listener")
	flag.Parse()
	mux:=http.NewServeMux()
	var mu sync.Mutex
 var advanced advancedFixture
	value, deleted := "before",false
	writeJSON:=func(w http.ResponseWriter,v any){w.Header().Set("Content-Type","application/json");w.Header().Set("Cache-Control","no-store");_ = json.NewEncoder(w).Encode(v)}
	mux.Handle("GET /static/sqliteadmin/",http.StripPrefix("/static/sqliteadmin/",http.FileServer(http.FS(ui.Assets()))))
	mux.HandleFunc("GET /databases/sqlite/manage",func(w http.ResponseWriter,r *http.Request){
		p,err:=ui.NewPage(r.URL.Query().Get("site"),r.URL.Query().Get("name"),"vi",nil)
		if err!=nil{http.Error(w,"bad scope",400);return}
		w.Header().Set("Content-Type","text/html; charset=utf-8")
		w.Header().Set("Content-Security-Policy","default-src 'self'; script-src 'self'; style-src 'self' 'unsafe-inline'; connect-src 'self'; frame-ancestors 'none'; base-uri 'none'")
		_,_=fmt.Fprintf(w,`<!doctype html><html lang="%s"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><title>SQLite fixture</title><style>body{margin:0;background:#f4f7f5;color:#16231d;padding:16px;font:16px system-ui,sans-serif}html.dark body{background:#111b16;color:#edf5ef}</style>`,html.EscapeString(p.Language))
		_ = ui.RenderHead(w)
		_,_=fmt.Fprint(w,"</head><body><main>")
		_ = ui.RenderContent(w,p)
		_,_=fmt.Fprint(w,"</main></body></html>")
	})
	mux.HandleFunc("GET /databases/sqlite/session",func(w http.ResponseWriter,r *http.Request){
		q:=r.URL.Query()
		if q.Get("site")!="blog"||(q.Get("name")!="example"&&q.Get("name")!="readonly"&&q.Get("name")!="advanced"){http.Error(w,"bad scope",403);return}
		writeJSON(w,map[string]any{"site":"blog","name":q.Get("name"),"csrf":"fixture-csrf","canWrite":q.Get("name")!="readonly","language":"vi"})
	})
	handler:=func(w http.ResponseWriter,r *http.Request){
		r.Body=http.MaxBytesReader(w,r.Body,65536)
		if err:=r.ParseForm();err!=nil || r.PostForm.Get("csrf")!="fixture-csrf"||r.PostForm.Get("site")!="blog"{http.Error(w,"bad request",400);return}
		name:=r.PostForm.Get("name")
        if name=="advanced"{advanced.handle(w,r);return}
		if name!="example"&&name!="readonly"{http.Error(w,"bad scope",403);return}
		var params struct{TableName,Key string; Keys []string; Changes []struct{Column,Kind,Text string}; Limit,Offset int}
		if err:=json.Unmarshal([]byte(r.PostForm.Get("params")),&params);err!=nil{http.Error(w,"bad params",400);return}
		mu.Lock();defer mu.Unlock()
		switch r.PostForm.Get("command"){
		case "ListTables":
			writeJSON(w,map[string]any{"tables":[]string{"items","a_very_long_table_name_for_responsive_layout"}})
		case "GetTable":
			if params.Limit<1||params.Limit>100{http.Error(w,"bad limit",400);return}
			rows:=[]any{}
			if !deleted || name=="readonly"{rows=append(rows,map[string]any{"key":"row-token","values":map[string]any{
				"id":map[string]any{"kind":"integer","text":"9007199254740993","editable":false},
				"value":map[string]any{"kind":"text","text":value,"editable":true},
				"<unsafe>":map[string]any{"kind":"text","text":"<script>window.fakeInjected=true</script>","editable":false},
			}})}
			writeJSON(w,map[string]any{"rows":rows,"tableInfo":map[string]any{"columns":[]any{
				map[string]any{"name":"id","dataType":"INTEGER","pk":1},
				map[string]any{"name":"value","dataType":"TEXT","pk":0},
				map[string]any{"name":"<unsafe>","dataType":"TEXT","pk":0},
			},"count":len(rows)},"hasMore":false})
		case "UpdateRow":
            if r.URL.Path!="/databases/sqlite/update-row"{http.Error(w,"bad operation",400);return}
			if name!="example"||params.Key!="row-token"||len(params.Changes)!=1||params.Changes[0].Column!="value"{http.Error(w,"bad update",403);return}
			value=params.Changes[0].Text;http.Redirect(w,r,"/databases/sqlite/manage?site=blog&name=example&table=items",303)
		case "DeleteRows":
            if r.URL.Path!="/databases/sqlite/delete-rows"{http.Error(w,"bad operation",400);return}
			if name!="example"||len(params.Keys)!=1||params.Keys[0]!="row-token"{http.Error(w,"bad delete",403);return}
			deleted=true;http.Redirect(w,r,"/databases/sqlite/manage?site=blog&name=example&table=items",303)
		default:http.Error(w,"bad command",400)
		}
	}
 mux.HandleFunc("POST /databases/sqlite/api",handler)
 mux.HandleFunc("POST /databases/sqlite/update-row",handler)
 mux.HandleFunc("POST /databases/sqlite/delete-rows",handler)
 mux.HandleFunc("POST /databases/sqlite/schema",handler)
 mux.HandleFunc("POST /databases/sqlite/drop-schema",handler)
 mux.HandleFunc("POST /databases/sqlite/insert-rows",handler)
	log.Fatal(http.ListenAndServe(*addr,mux))
}
