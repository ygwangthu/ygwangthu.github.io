package main

import (
	"bufio"
	_ "embed"
	"encoding/json"
	"fmt"
	"github.com/oschwald/maxminddb-golang"
	"net"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
)

type Row struct {
	Activity              string
	events                []visit
	IP, Place, Last, Path string
	Views, Downloads      int
}
type Spot struct {
	Place                 string
	Lat, Lon              float64
	IPs, Views, Downloads int
}
type Report struct {
	Cutoff string
	Engagement
	asOf                                                        int64
	Period, Date, Today, Start, End, Prev, Next, Updated, First string
	Bytes                                                       int64
	Signature, OtherBots                                        int
	Spots                                                       []*Spot
	Located, Matched                                            int
	Views, Unique, Bots, Downloads                              int
	Search, DB                                                  string
	Rows                                                        []*Row
}
type Area struct {
	Names map[string]string `maxminddb:"names"`
}

func locate(db *maxminddb.Reader, ip string) (string, *Spot) {
	var place struct {
		Location struct {
			Latitude  *float64 `maxminddb:"latitude"`
			Longitude *float64 `maxminddb:"longitude"`
		} `maxminddb:"location"`
		Country Area   `maxminddb:"country"`
		Regions []Area `maxminddb:"subdivisions"`
		City    Area   `maxminddb:"city"`
	}
	if db == nil || db.Lookup(net.ParseIP(ip), &place) != nil {
		return "未知", nil
	}
	var names []string
	for _, a := range append(append([]Area{place.Country}, place.Regions...), place.City) {
		s := a.Names["zh-CN"]
		if s == "" {
			s = a.Names["en"]
		}
		if s != "" && (len(names) == 0 || names[len(names)-1] != s) {
			names = append(names, s)
		}
	}
	if len(names) == 0 {
		return "未知", nil
	}
	label := strings.Join(names, " · ")
	lat, lon := place.Location.Latitude, place.Location.Longitude
	if lat == nil || lon == nil || *lat < -90 || *lat > 90 || *lon < -180 || *lon > 180 || (*lat == 0 && *lon == 0) {
		return label, nil
	}
	return label, &Spot{Place: label, Lat: *lat, Lon: *lon}
}

const dateFormat = "2006-01-02"

var beijing = time.FixedZone("CST", 8*3600)

func dateRange(period, date string, now time.Time) *Report {
	now = now.In(beijing)
	today := now.Format(dateFormat)
	anchor, e := time.ParseInLocation(dateFormat, date, beijing)
	if e != nil || date > today || anchor.Year() < 2000 {
		anchor = now
	}
	start, end := anchor, anchor
	var prev, next time.Time
	switch period {
	case "day", "1":
		period = "day"
		prev, next = start.AddDate(0, 0, -1), start.AddDate(0, 0, 1)
	case "week":
		start = anchor.AddDate(0, 0, -(int(anchor.Weekday())+6)%7)
		end = start.AddDate(0, 0, 6)
		prev, next = start.AddDate(0, 0, -7), start.AddDate(0, 0, 7)
	case "month":
		start = anchor.AddDate(0, 0, 1-anchor.Day())
		prev, next = start.AddDate(0, -1, 0), start.AddDate(0, 1, 0)
		end = next.AddDate(0, 0, -1)
	default:
		if period != "30" {
			period = "7"
		}
		days, _ := strconv.Atoi(period)
		start = anchor.AddDate(0, 0, 1-days)
		prev, next = anchor.AddDate(0, 0, -days), anchor.AddDate(0, 0, days)
	}
	d := &Report{Cutoff: now.AddDate(0, 0, -29).Format(dateFormat), asOf: now.Unix(), Period: period, Date: anchor.Format(dateFormat), Today: today, Start: start.Format(dateFormat), End: end.Format(dateFormat), Prev: prev.Format(dateFormat), Updated: now.Format("2006-01-02 15:04")}
	if d.End < today {
		d.Next = next.Format(dateFormat)
		if d.Next > today {
			d.Next = today
		}
	}
	return d
}

func count(n int) string {
	s := strconv.Itoa(n)
	for i := len(s) - 3; i > 0; i -= 3 {
		s = s[:i] + "," + s[i:]
	}
	return s
}
func (d *Report) Volume() string {
	v := float64(d.Bytes)
	for _, u := range []string{"B", "KB", "MB", "GB"} {
		if v < 1000 {
			return fmt.Sprintf("%.2f %s", v, u)
		}
		v /= 1000
	}
	return fmt.Sprintf("%.2f TB", v)
}

func report(period, search, date string) *Report {
	d := aggregate(dateRange(period, date, time.Now()), search, "/var/log/homepage/views.log*", "/opt/homepage/city.mmdb", "/var/lib/homepage/legacy-automation.tsv")
	d.History = history()
	return d
}
func aggregate(d *Report, search, pattern, cityDB, archive string) *Report {
	d.Search = search
	legacy := map[string]bool{}
	if data, err := os.ReadFile(archive); err == nil {
		for _, row := range strings.Split(string(data), "\n") {
			legacy[row] = true
		}
	}
	db, err := maxminddb.Open(cityDB)
	if err == nil {
		defer db.Close()
		d.DB = time.Unix(int64(db.Metadata.BuildEpoch), 0).Format("2006-01")
	}

	// Apply the same classification to archived logs and new requests.
	automated := make(map[string]bool)
	for _, ip := range strings.Fields(os.Getenv("HOMEPAGE_AUTOMATED_IPS")) {
		automated[ip] = true
	}
	rows := map[string]*Row{}
	logs, _ := filepath.Glob(pattern)
	for _, path := range logs {
		file, err := os.Open(path)
		if err != nil {
			continue
		}
		scan := bufio.NewScanner(file)
		for scan.Scan() {
			var v [6]string
			if json.Unmarshal(scan.Bytes(), &v) != nil || len(v[0]) < 19 || v[1] == "127.0.0.1" || v[1] == "::1" {
				continue
			}
			day := v[0][:10]
			if d.First == "" || day < d.First {
				d.First = day
			}
			if day < d.Start || day > d.End || day < d.Cutoff {
				continue
			}
			if v[5] == "2" || (v[2] == "/index.html" && legacy[v[0]+"\t"+v[1]]) {
				d.Signature++
				d.Bots++
				continue
			}
			if v[5] == "1" || automated[v[1]] {
				d.OtherBots++
				d.Bots++
				continue
			}
			if size, err := strconv.ParseInt(v[4], 10, 64); err == nil && size > 0 {
				d.Bytes += size
			}
			row := rows[v[1]]
			if row == nil {
				row = &Row{IP: v[1]}
				rows[v[1]] = row
			}
			if stamp, err := time.Parse(time.RFC3339, v[0]); err == nil {
				row.events = append(row.events, visit{stamp.Unix(), v[2]})
			}
			if strings.HasSuffix(strings.ToLower(v[2]), ".pdf") {
				row.Downloads++
				d.Downloads++
			} else {
				row.Views++
				d.Views++
			}
			if t := strings.Replace(v[0][:19], "T", " ", 1); t > row.Last {
				row.Last = t
				row.Path = v[2]
			}
		}
		file.Close()
	}
	d.Unique = len(rows)
	d.analyze(rows, filepath.Join(filepath.Dir(pattern), "signals.log*"), automated)
	places := make(map[string]*Spot)
	for _, r := range rows {
		label, point := locate(db, r.IP)
		r.Place = label
		if strings.Contains(strings.ToLower(r.IP+" "+r.Place), strings.ToLower(search)) {
			d.Rows = append(d.Rows, r)
			if point != nil {
				current := places[label]
				if current == nil {
					current = point
					places[label] = current
					d.Spots = append(d.Spots, current)
				}
				current.IPs++
				current.Views += r.Views
				current.Downloads += r.Downloads
				d.Located++
			}
		}
	}
	d.Matched = len(d.Rows)
	sort.Slice(d.Spots, func(i, j int) bool {
		a, b := d.Spots[i], d.Spots[j]
		if a.IPs == b.IPs {
			return a.Place < b.Place
		}
		return a.IPs > b.IPs
	})
	sort.Slice(d.Rows, func(i, j int) bool { return d.Rows[i].Last > d.Rows[j].Last })
	if len(d.Rows) > 500 {
		d.Rows = d.Rows[:500]
	}
	return d
}

//go:embed import.js
var importJS string

//go:embed land.txt
var land string

//go:embed map.js
var mapJS string
