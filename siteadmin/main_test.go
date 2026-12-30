package main

import (
	"bytes"
	"mime/multipart"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"
)

func TestAdmin(t *testing.T) {
	base, _ := os.ReadFile("../modules/news.html")
	papers, _ := os.ReadFile("../modules/publication.html")
	t.Chdir(t.TempDir())
	os.Mkdir("base", 0700)
	os.Mkdir("images", 0700)
	os.WriteFile("base/news.html", base, 0600)
	os.WriteFile("base/publication.html", papers, 0600)
	if e := render(nil); e != nil {
		t.Fatal(e)
	}
	for _, path := range []string{"/traffic/", "/traffic/?kind=publication", "/traffic/?kind=news", "/traffic/import.js"} {
		w := httptest.NewRecorder()
		handle(w, httptest.NewRequest("GET", path, nil))
		if w.Code != 200 || w.Body.Len() < 500 || strings.Contains(w.Body.String(), "ZgotmplZ") {
			t.Fatal(path, w.Code)
		}
	}
	send := func(host, kind, action, link, key string, want int) {
		t.Helper()
		var b bytes.Buffer
		m := multipart.NewWriter(&b)
		for k, v := range map[string]string{"title": "A <script>alert(1)</script>", "kind": kind, "date": "2026-12", "venue": "CVPR", "authors": "Yangang Wang", "action": action, "link": link, "linkText": "alert(1)", "id": key} {
			m.WriteField(k, v)
		}
		m.Close()
		r := httptest.NewRequest("POST", "/traffic/", &b)
		r.Header.Set("Origin", host)
		r.Header.Set("Content-Type", m.FormDataContentType())
		w := httptest.NewRecorder()
		handle(w, r)
		if w.Code != want {
			t.Fatal(w.Code, w.Body.String())
		}
	}
	send("https://evil.example", "news", "publish", "", "", 403)
	send(origin, "news", "publish", "javascript:alert(1)", "", 400)
	send(origin, "news", "draft", "", "", 303)
	b, _ := os.ReadFile("news.html")
	if !bytes.Equal(b, base) {
		t.Fatal("draft visible")
	}
	rows, _ := read()
	send(origin, "news", "publish", "https://example.org", rows[0].ID, 303)
	b, _ = os.ReadFile("news.html")
	if !bytes.Contains(b, []byte(`&lt;script&gt;<a target="_blank" rel="noopener" href="https://example.org">alert(1)</a>&lt;/script&gt;`)) {
		t.Fatal("escaping")
	}
	send(origin, "news", "delete", "", rows[0].ID, 303)
	b, _ = os.ReadFile("news.html")
	if !bytes.Equal(b, base) {
		t.Fatal("restore")
	}
	send(origin, "publication", "publish", "https://example.org", "", 303)
	b, _ = os.ReadFile("publication.html")
	if !bytes.Contains(b, []byte("<strong>Yangang Wang</strong>")) || len(b) <= len(papers) {
		t.Fatal("paper")
	}
}
func summarize(period, search, pattern, cityDB string) *Report {
	return aggregate(dateRange(period, "", time.Now()), search, pattern, cityDB, "legacy-automation.tsv")
}
func TestTraffic(t *testing.T) {
	t.Chdir(t.TempDir())
	day := time.Now().In(beijing).Format("2006-01-02")
	logs := strings.ReplaceAll(`["DAYT10:00:01+08:00","192.0.2.1","/index.html","200","1","0"]
["DAYT10:00:02+08:00","192.0.2.1","/papers/example.pdf","206","1","0"]
["DAYT11:00:03+08:00","2001:db8::1","/modules/news.html","304","0","0"]
["DAYT11:00:03+08:00","192.0.2.2","/index.html","200","1","1"]
["2020-01-01T11:00:03+08:00","192.0.2.3","/index.html","200","1","0"]`, "DAY", day)
	os.WriteFile("views.log", []byte(logs), 0600)
	d := summarize("7", "192.", "views.log*", "missing")
	if d.Unique != 2 || d.Views != 2 || d.Downloads != 1 || d.Bots != 1 || len(d.Rows) != 1 || d.Rows[0].Path != "/papers/example.pdf" {
		t.Fatalf("%+v", d)
	}
}

func TestMap(t *testing.T) {
	var b bytes.Buffer
	d := Data{Report: &Report{Matched: 2, Located: 2, Spots: []*Spot{{Place: "Nanjing", Lat: 32, Lon: 118, IPs: 2, Views: 4}}}}
	if err := admin.Execute(&b, d); err != nil {
		t.Fatal(err)
	}
	for _, v := range []string{`data-x="118"`, `data-y="32"`, `<span>Nanjing</span><b>2</b>`, "/traffic/map.js"} {
		if !strings.Contains(b.String(), v) {
			t.Fatal(v)
		}
	}
	w := httptest.NewRecorder()
	handle(w, httptest.NewRequest("GET", "/traffic/map.js", nil))
	if w.Code != 200 || !strings.Contains(w.Body.String(), "const coastline=") {
		t.Fatal("map asset")
	}
}
func TestPaperSoon(t *testing.T) {
	x := Entry{Kind: "publication", Date: "2027-01", Project: "https://example.org", PaperSoon: true}
	var b bytes.Buffer
	if err := item.Execute(&b, x); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(b.String(), "Paper [coming soon]") || strings.Index(b.String(), "Paper [coming soon]") >= strings.Index(b.String(), "Project <") {
		t.Fatal(b.String())
	}
	x.Link = "https://example.org/paper"
	b.Reset()
	if err := item.Execute(&b, x); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(b.String(), "coming soon") || !strings.Contains(b.String(), "Paper <") {
		t.Fatal(b.String())
	}
}

func TestAutomationHistory(t *testing.T) {
	t.Chdir(t.TempDir())
	t.Setenv("HOMEPAGE_AUTOMATED_IPS", "192.0.2.1")
	now := time.Now().In(beijing)
	for i, name := range []string{"views.log-previous", "views.log"} {
		day := now.AddDate(0, 0, i-1).Format("2006-01-02")
		data := strings.ReplaceAll(`["DAYT10:00:01+08:00","192.0.2.1","/index.html","200","1","0"]
["DAYT10:00:02+08:00","192.0.2.1","/papers/a.pdf","206","1","0"]
["DAYT10:00:03+08:00","192.0.2.1","/index.html","200","1","1"]
["DAYT10:00:04+08:00","192.0.2.10","/index.html","200","1","0"]
`, "DAY", day)
		if err := os.WriteFile(name, []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
	}
	for period, n := range map[string]int{"1": 1, "7": 2, "30": 2} {
		d := summarize(period, "", "views.log*", "missing")
		if d.Unique != 1 || d.Views != n || d.Downloads != 0 || d.Bots != 3*n || d.Matched != 1 || d.Rows[0].IP != "192.0.2.10" {
			t.Fatalf("%s %+v", period, d)
		}
	}
}
func TestCalendarAndHistory(t *testing.T) {
	t.Chdir(t.TempDir())
	now := time.Date(2026, 12, 30, 20, 0, 0, 0, beijing)
	for _, tc := range []struct{ period, date, start, end string }{
		{"week", "2026-12-30", "2026-12-28", "2027-01-03"},
		{"week", "2026-12-27", "2026-12-21", "2026-12-27"},
		{"month", "2024-02-13", "2024-02-01", "2024-02-29"},
		{"day", "2026-12-29", "2026-12-29", "2026-12-29"},
		{"30", "", "2026-12-01", "2026-12-30"},
	} {
		d := dateRange(tc.period, tc.date, now)
		if d.Start != tc.start || d.End != tc.end {
			t.Fatalf("%+v", d)
		}
	}
	logs := `["2026-12-29T10:00:00+08:00","192.0.2.1","/index.html","200","5","0"]
["2026-12-29T10:00:01+08:00","192.0.2.1","/index.html","200","7","0"]
["2026-12-29T10:00:02+08:00","192.0.2.1","/index.html","200","8","2"]
["2026-12-30T10:00:00+08:00","192.0.2.2","/index.html","200","9","0"]`
	os.WriteFile("views.log", []byte(logs), 0600)
	os.WriteFile("archive", []byte("2026-12-29T10:00:00+08:00\t192.0.2.1\n"), 0600)
	d := aggregate(dateRange("day", "2026-12-29", now), "", "views.log", "missing", "archive")
	if d.Signature != 2 || d.Bots != 2 || d.Views != 1 || d.Bytes != 7 || d.Unique != 1 {
		t.Fatal(d)
	}
}
