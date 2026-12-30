package main

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"errors"
	"html/template"
	"io"
	"net/http"
	"os"
	"slices"
	"strings"
	"time"
)

//go:embed roster.json
var seedRoster []byte

//go:embed people.tmpl
var rosterTemplate string
var publicPeople = template.Must(template.New("people").Parse(rosterTemplate))

type Person struct{ ID, Given, Family, Year, Note, Image, Link string }
type Class struct {
	Year string
	Rows [][]Person
}
type Roster struct {
	Students [][]Person
	Alumni   []Class
}
type PeoplePanel struct {
	Roster
	Edit     Person
	Graduate bool
}

func groupPeople(all []Person) Roster {
	var students []Person
	years := map[string][]Person{}
	var keys []string
	for _, p := range all {
		if p.Year == "" {
			students = append(students, p)
			continue
		}
		if _, ok := years[p.Year]; !ok {
			keys = append(keys, p.Year)
		}
		years[p.Year] = append(years[p.Year], p)
	}
	slices.Sort(keys)
	slices.Reverse(keys)
	out := Roster{Students: slices.Collect(slices.Chunk(students, 4))}
	for _, y := range keys {
		out.Alumni = append(out.Alumni, Class{y, slices.Collect(slices.Chunk(years[y], 3))})
	}
	return out
}

func readPeople() ([]Person, error) {
	b, e := os.ReadFile("people.json")
	if os.IsNotExist(e) {
		b = seedRoster
	} else if e != nil {
		return nil, e
	}
	var all []Person
	e = json.Unmarshal(b, &all)
	return all, e
}
func publishPeople(all []Person) error {
	var buf bytes.Buffer
	if e := publicPeople.Execute(&buf, groupPeople(all)); e != nil {
		return e
	}
	data, e := json.MarshalIndent(all, "", "  ")
	if e != nil {
		return e
	}
	if e = write("people.html.next", buf.Bytes()); e != nil {
		return e
	}
	if e = write("people.json", data); e != nil {
		return e
	}
	return os.Rename("people.html.next", "people.html")
}
func changePeople(r *http.Request, all []Person) error {
	f := func(k string) string { return strings.TrimSpace(r.PostFormValue(k)) }
	key := f("id")
	i := slices.IndexFunc(all, func(p Person) bool { return p.ID == key })
	if key != "" && i < 0 {
		return errors.New("记录已变更，请刷新")
	}
	if f("action") == "delete" && i >= 0 {
		return publishPeople(slices.Delete(all, i, i+1))
	}
	if f("action") != "publish" {
		return errors.New("无效操作")
	}
	p := Person{ID: key, Given: f("given"), Family: f("family"), Link: f("link")}
	if i >= 0 {
		p.Image = all[i].Image
	} else {
		p.ID = id()
	}
	if p.Given == "" || p.Family == "" || len(p.Given) > 120 || len(p.Family) > 120 || !safeURL(p.Link) || len(p.Link) > 2048 {
		return errors.New("请检查姓名和主页链接")
	}
	switch f("role") {
	case "alumni":
		p.Year = f("year")
		p.Note = f("note")
		if len(p.Year) != 4 || !month.MatchString(p.Year) || p.Note == "" || len(p.Note) > 500 {
			return errors.New("请填写四位毕业年份和去向")
		}
	case "student":
		if file, _, err := r.FormFile("portrait"); err == nil {
			defer file.Close()
			b, err := io.ReadAll(file)
			if err != nil {
				return err
			}
			ext := map[string]string{"image/jpeg": ".jpg", "image/png": ".png", "image/webp": ".webp"}[http.DetectContentType(b)]
			if ext == "" {
				return errors.New("请上传 JPG、PNG 或 WebP 照片")
			}
			name := id() + ext
			if err = write("images/"+name, b); err != nil {
				return err
			}
			p.Image = "/paper-images/" + name
		} else if !errors.Is(err, http.ErrMissingFile) {
			return err
		}
		if p.Image == "" {
			return errors.New("在校生需要上传照片")
		}
	default:
		return errors.New("请选择人员类型")
	}
	if i < 0 {
		all = append(all, p)
	} else {
		all[i] = p
	}
	return publishPeople(all)
}
func peoplePage(w http.ResponseWriter, r *http.Request) {
	all, e := readPeople()
	if e != nil {
		http.Error(w, "人员数据读取失败", 500)
		return
	}
	if r.Method == "POST" {
		if e = changePeople(r, all); e != nil {
			http.Error(w, e.Error(), 400)
			return
		}
		http.Redirect(w, r, "/traffic/?kind=people&saved=1", 303)
		return
	}
	q := r.URL.Query()
	panel := PeoplePanel{Roster: groupPeople(all)}
	if key := q.Get("edit"); key != "" {
		i := slices.IndexFunc(all, func(x Person) bool { return x.ID == key })
		if i < 0 {
			http.NotFound(w, r)
			return
		}
		panel.Edit = all[i]
	}
	panel.Graduate = panel.Edit.Year != ""
	if q.Has("alumni") {
		panel.Graduate = true
		if panel.Edit.Year == "" {
			panel.Edit.Year = time.Now().Format("2006")
		}
	}
	if q.Has("student") {
		panel.Graduate = false
	}
	var buf bytes.Buffer
	if e = admin.Execute(&buf, Data{People: &panel, Saved: q.Has("saved")}); e != nil {
		http.Error(w, "模板错误", 500)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write(buf.Bytes())
}
