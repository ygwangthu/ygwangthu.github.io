package main

import (
	"bytes"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}

// Run from siteadmin. Only the public homepage paths and a local scratch copy are served.
func preview() {
	root, e := filepath.Abs("..")
	must(e)
	dir, e := os.UserCacheDir()
	must(e)
	dir = filepath.Join(dir, "yangang-homepage", "preview")
	must(os.MkdirAll(filepath.Join(dir, "base"), 0700))
	must(os.MkdirAll(filepath.Join(dir, "images"), 0700))
	for _, name := range []string{"news.html", "publication.html"} {
		b, e := os.ReadFile(filepath.Join(root, "modules", name))
		must(e)
		end := []byte("        <!-- end managed -->\n")
		if at := bytes.Index(b, end); at >= 0 {
			marker := "        <li"
			if name == "publication.html" {
				marker = "        <tr>"
			}
			start := bytes.Index(b, []byte(marker))
			if start < 0 || start >= at {
				log.Fatal("missing snapshot marker")
			}
			b = append(b[:start], b[at+len(end):]...)
		}
		must(os.WriteFile(filepath.Join(dir, "base", name), b, 0600))
	}
	if _, err := os.Stat(filepath.Join(dir, "entries.json")); os.IsNotExist(err) {
		b, err := os.ReadFile("initial.json")
		must(err)
		must(os.WriteFile(filepath.Join(dir, "entries.json"), b, 0600))
	}
	must(os.Chdir(dir))
	rows, e := read()
	must(e)
	must(render(rows))
	people, e := readPeople()
	must(e)
	must(publishPeople(people))
	origin = "http://127.0.0.1:18763"
	mux := http.NewServeMux()
	mux.HandleFunc("/traffic/", handle)
	for _, name := range []string{"news.html", "publication.html", "people.html"} {
		mux.HandleFunc("/modules/"+name, func(w http.ResponseWriter, r *http.Request) { http.ServeFile(w, r, name) })
	}
	mux.Handle("/paper-images/", http.StripPrefix("/paper-images/", http.FileServer(http.Dir("images"))))
	for _, prefix := range []string{"/assets/", "/images/", "/papers/"} {
		mux.Handle(prefix, http.FileServer(http.Dir(root)))
	}
	mux.HandleFunc("/{$}", func(w http.ResponseWriter, r *http.Request) { http.ServeFile(w, r, filepath.Join(root, "index.html")) })
	log.Print(origin + "/traffic/")
	srv := http.Server{Addr: "127.0.0.1:18763", ReadHeaderTimeout: 5 * time.Second, Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Host != strings.TrimPrefix(origin, "http://") {
			http.Error(w, "Host", 403)
			return
		}
		mux.ServeHTTP(w, r)
	})}
	log.Fatal(srv.ListenAndServe())
}
