package main

import (
	"bytes"
	"mime/multipart"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func TestPeopleFlow(t *testing.T) {
	t.Chdir(t.TempDir())
	os.Mkdir("images", 0700)
	all, e := readPeople()
	if e != nil || len(all) != 54 {
		t.Fatal(e, len(all))
	}
	if e = publishPeople(all); e != nil {
		t.Fatal(e)
	}
	readPage := func() string {
		b, e := os.ReadFile("people.html")
		if e != nil {
			t.Fatal(e)
		}
		return string(b)
	}
	original := readPage()
	if strings.Count(original, "<img ") != 15 || strings.Count(original, "class=\"family\"") != 15 || strings.Contains(original, "ZgotmplZ") {
		t.Fatal("roster markup")
	}
	for _, url := range []string{"", "&edit=member1&alumni=1", "&edit=member16", "&alumni=1"} {
		w := httptest.NewRecorder()
		handle(w, httptest.NewRequest("GET", "/traffic/?kind=people"+url, nil))
		if w.Code != 200 || !strings.Contains(w.Body.String(), "Zhengheng Rui") || !strings.Contains(w.Body.String(), "转为校友") {
			t.Fatal(w.Code)
		}
	}
	post := func(key, role, year, note, action string, photo bool, status int) {
		var buf bytes.Buffer
		form := multipart.NewWriter(&buf)
		for k, v := range map[string]string{"id": key, "given": "Test", "family": "Member", "role": role, "year": year, "note": note, "action": action} {
			form.WriteField(k, v)
		}
		if photo {
			part, _ := form.CreateFormFile("portrait", "test.png")
			part.Write([]byte("\x89PNG\r\n\x1a\n"))
		}
		form.Close()
		r := httptest.NewRequest("POST", "/traffic/?kind=people", &buf)
		r.Header.Set("Origin", origin)
		r.Header.Set("Content-Type", form.FormDataContentType())
		w := httptest.NewRecorder()
		handle(w, r)
		if w.Code != status {
			t.Fatal(w.Code, w.Body.String())
		}
	}
	post("", "student", "", "", "publish", false, 400)
	post("", "student", "", "", "publish", true, 303)
	all, _ = readPeople()
	p := all[len(all)-1]
	if p.Image == "" || !strings.Contains(readPage(), p.Image) {
		t.Fatal("missing portrait")
	}
	post(p.ID, "alumni", "2026", "", "publish", false, 400)
	post(p.ID, "alumni", "2026", "A & B", "publish", false, 303)
	if strings.Contains(readPage(), p.Image) || !strings.Contains(readPage(), "A &amp; B") || strings.Count(readPage(), "Test Member") != 1 {
		t.Fatal("graduation")
	}
	post(p.ID, "student", "", "", "publish", false, 303)
	if !strings.Contains(readPage(), p.Image) {
		t.Fatal("restore")
	}
	post(p.ID, "student", "", "", "delete", false, 303)
	if readPage() != original {
		t.Fatal("delete")
	}
	post("", "alumni", "2027", "University", "publish", false, 303)
	if !strings.Contains(readPage(), "University") {
		t.Fatal("alumni")
	}
}
