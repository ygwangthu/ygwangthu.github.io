package main

import (
	"bytes"
	"crypto/rand"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"html/template"
	"io"
	"log"
	"net"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

//go:embed admin.html
var page string
var admin = template.Must(template.New("admin").Funcs(template.FuncMap{"count": count}).Parse(page))
var mu sync.Mutex
var origin = "https://www.yangangwang.com"
var month = regexp.MustCompile("^[12][0-9]{3}(-(0[1-9]|1[012]))?$")

type Entry struct {
	ID, Kind, Date, Title, Authors, Venue, Short, Link, LinkText, Code, Project, Image string
	Draft, PaperSoon                                                                   bool
}
type Data struct {
	People  *PeoplePanel
	Entries []Entry
	Edit    Entry
	Report  *Report
	Saved   bool
}

func id() string { var b [16]byte; rand.Read(b[:]); return hex.EncodeToString(b[:]) }
func safeURL(s string) bool {
	u, e := url.Parse(s)
	return s == "" || (e == nil && u.Hostname() != "" && u.User == nil && (u.Scheme == "https" || u.Scheme == "http"))
}
func read() ([]Entry, error) {
	var entries []Entry
	b, e := os.ReadFile("entries.json")
	if os.IsNotExist(e) {
		return nil, nil
	}
	if e != nil {
		return nil, e
	}
	e = json.Unmarshal(b, &entries)
	return entries, e
}
func write(name string, data []byte) error {
	tmp := name + ".tmp"
	if e := os.WriteFile(tmp, data, 0600); e != nil {
		return e
	}
	return os.Rename(tmp, name)
}

func (x Entry) NewsParts() [3]string {
	before, after, ok := strings.Cut(x.Title, x.LinkText)
	if x.Link == "" || x.LinkText == "" || !ok || x.LinkText == x.Title {
		return [3]string{x.Title}
	}
	return [3]string{before, x.LinkText, after}
}

var item = template.Must(template.New("item").Funcs(template.FuncMap{
	"date": func(s string) string {
		if len(s) == 4 {
			return s
		}
		return s[5:] + " / " + s[:4]
	},
	"year": func(s string) string { return s[:4] },
	"authors": func(s string) template.HTML {
		return template.HTML(strings.ReplaceAll(template.HTMLEscapeString(s), "Yangang Wang", "<strong>Yangang Wang</strong>"))
	},
}).Parse(`{{if eq .Kind "news"}}        <li style="padding-bottom:0.5em"><span style="display:inline-block;width:4.6em">{{date .Date}}</span> &ndash; {{$parts := .NewsParts}}{{index $parts 0}}{{if index $parts 1}}<a target="_blank" rel="noopener" href="{{.Link}}">{{index $parts 1}}</a>{{index $parts 2}}{{end}}</li>
{{else}}        <tr>
            <td>{{if .Image}}<div class="image_carousel"><img class="lazy" width="100%" data-src="{{.Image}}" loading="lazy"></div>{{end}}</td>
            <td>
                <span>{{.Title}}</span>
                <span style="display:block;font-size:1.0em;font-family:Arial;padding-bottom:0.4em"><i>{{.Venue}}{{if .Short}} (<strong>{{.Short}}</strong>){{end}}, {{year .Date}}</i></span>
                <span style="display:block;font-size:1.1em;padding-bottom:1.5em">{{authors .Authors}}</span>
                <span style="font-size:0.9em;padding-bottom:0.5em">{{if .Link}}<a target="_blank" rel="noopener" href="{{.Link}}">Paper <i class="fa fa-arrow-right"></i></a>{{else if .PaperSoon}}Paper [coming soon]&nbsp;&nbsp;{{end}} {{if .Project}}<a target="_blank" rel="noopener" href="{{.Project}}">Project <i class="fa fa-arrow-right"></i></a> {{end}}{{if .Code}}<a target="_blank" rel="noopener" href="{{.Code}}">Code <i class="fa fa-arrow-right"></i></a>{{end}}</span>
            </td>
        </tr>
{{end}}`))

func render(entries []Entry) error {
	for _, kind := range []string{"news", "publication"} {
		b, e := os.ReadFile("base/" + kind + ".html")
		if e != nil {
			return e
		}
		mark := "        <!-- paper -->"
		if kind == "news" {
			mark = "        <li"
		}
		at := bytes.Index(b, []byte(mark))
		if at < 0 {
			return errors.New("missing marker")
		}
		var out bytes.Buffer
		out.Write(b[:at])
		start := out.Len()
		for _, x := range entries {
			if x.Kind == kind && !x.Draft {
				if !month.MatchString(x.Date) {
					return errors.New("invalid date")
				}
				if e = item.Execute(&out, x); e != nil {
					return e
				}
			}
		}
		if out.Len() > start {
			out.WriteString("        <!-- end managed -->\n")
		}
		out.Write(b[at:])
		if e = write(kind+".html", out.Bytes()); e != nil {
			return e
		}
	}
	return nil
}
func change(r *http.Request, entries []Entry) error {
	f := func(k string) string { return strings.TrimSpace(r.PostFormValue(k)) }
	x := Entry{ID: f("id"), Kind: f("kind"), Date: f("date"), Title: f("title"), Authors: f("authors"), Venue: f("venue"), Short: f("short"), Link: f("link"), LinkText: f("linkText"), Code: f("code"), Project: f("project"), PaperSoon: f("paperSoon") == "on", Draft: f("action") == "draft"}
	i := 0
	for i < len(entries) && entries[i].ID != x.ID {
		i++
	}
	if x.ID != "" && i == len(entries) {
		return errors.New("条目不存在，请刷新")
	}
	if i < len(entries) {
		x.Image = entries[i].Image
		entries = append(entries[:i], entries[i+1:]...)
	} else {
		x.ID = id()
	}
	if f("action") != "delete" {
		if x.Kind == "news" && x.Link != "" && x.NewsParts()[1] == "" {
			return errors.New("请从正文中选取文章标题或会议名称作为链接文字，不能使用整段正文")
		}
		if !month.MatchString(x.Date) || x.Title == "" || len(x.Title) > 3000 || !safeURL(x.Link) || !safeURL(x.Project) || !safeURL(x.Code) || (x.Kind != "news" && x.Kind != "publication") || (x.Kind == "publication" && (x.Authors == "" || x.Venue == "")) {
			return errors.New("请检查年月、标题、作者、会议或期刊，以及 http(s) 链接")
		}
		for _, v := range entries {
			if v.Kind == x.Kind && strings.EqualFold(v.Title, x.Title) {
				return errors.New("已有同名条目")
			}
		}
		if file, _, err := r.FormFile("image"); err == nil {
			defer file.Close()
			b, err := io.ReadAll(file)
			if err != nil {
				return err
			}
			ext := map[string]string{"image/jpeg": ".jpg", "image/png": ".png", "image/webp": ".webp"}[http.DetectContentType(b)]
			if ext == "" {
				return errors.New("请使用 JPG、PNG 或 WebP")
			}
			name := id() + ext
			if err = write("images/"+name, b); err != nil {
				return err
			}
			x.Image = "/paper-images/" + name
		}
		entries = append([]Entry{x}, entries...)
	}
	sort.SliceStable(entries, func(i, j int) bool { return entries[i].Date > entries[j].Date })
	b, e := json.MarshalIndent(entries, "", "  ")
	if e != nil {
		return e
	}
	if e = write("entries.json", b); e != nil {
		return e
	}
	return render(entries)
}
func handle(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "private, no-store")
	w.Header().Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'; script-src 'self'; connect-src https://api.crossref.org; form-action 'self'; frame-ancestors 'none'; base-uri 'none'")
	w.Header().Set("Referrer-Policy", "no-referrer")
	if r.URL.Path == "/traffic/map.js" {
		w.Header().Set("Content-Type", "application/javascript; charset=utf-8")
		io.WriteString(w, "const coastline="+strconv.Quote(land)+";\n"+mapJS)
		return
	}
	if r.URL.Path == "/traffic/import.js" {
		w.Header().Set("Content-Type", "application/javascript")
		io.WriteString(w, importJS)
		return
	}
	if r.URL.Path != "/traffic/" {
		http.NotFound(w, r)
		return
	}
	if r.Method == "POST" {
		if r.Header.Get("Origin") != origin {
			http.Error(w, "Origin", 403)
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, 5<<20)
		if r.ParseMultipartForm(5<<20) != nil {
			http.Error(w, "表单错误或图片过大", 400)
			return
		}
	} else if r.Method != "GET" {
		http.Error(w, "Method", 405)
		return
	}
	mu.Lock()
	defer mu.Unlock()
	if r.URL.Query().Get("kind") == "people" {
		peoplePage(w, r)
		return
	}
	entries, e := read()
	if e != nil {
		http.Error(w, "读取失败", 500)
		return
	}
	if r.Method == "POST" {
		if e = change(r, entries); e != nil {
			http.Error(w, e.Error(), 400)
			return
		}
		http.Redirect(w, r, "/traffic/?saved=1#content", 303)
		return
	}
	q := r.URL.Query()
	d := Data{Entries: entries, Saved: q.Has("saved"), Edit: Entry{Date: time.Now().Format("2006-01"), Kind: q.Get("kind")}}
	for _, x := range entries {
		if x.ID == q.Get("edit") {
			d.Edit = x
		}
	}
	if q.Get("edit") == "" && !q.Has("kind") && !d.Saved {
		d.Report = report(q.Get("days"), q.Get("ip"), q.Get("date"))
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if e = admin.Execute(w, d); e != nil {
		log.Print(e)
	}
}
func main() {
	if len(os.Args) == 2 && os.Args[1] == "preview" {
		preview()
		return
	}
	entries, e := read()
	if e != nil {
		log.Fatal(e)
	}
	if e = render(entries); e != nil {
		log.Fatal(e)
	}
	all, e := readPeople()
	if e != nil {
		log.Fatal(e)
	}
	if e = publishPeople(all); e != nil {
		log.Fatal(e)
	}
	go archiveDaily()
	path := "/run/homepage/admin.sock"
	os.Remove(path)
	l, e := net.Listen("unix", path)
	if e != nil {
		log.Fatal(e)
	}
	srv := http.Server{Handler: http.HandlerFunc(handle), ReadTimeout: 15 * time.Second, WriteTimeout: 30 * time.Second}
	log.Fatal(srv.Serve(l))
}
