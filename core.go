package main

import (
	"encoding/json"
	"fmt"
	"math"
	"sort"
)

const Port = 17920
const Accent = "#fbbf24"

type Field struct { Key string; Max float64; Invert bool; Weight float64 }

var Fields = []Field{{"energy",10,false,0.35},{"singalong",10,false,0.35},{"lines",24,true,0.15},{"bpm",160,false,0.15}}
var Verdicts = [][3]string{{"Terrace anthem","Hino da arquibancada","Himno de la grada"},{"Solid rotation","Rotação sólida","Rotación sólida"},{"Needs rehearsal","Precisa ensaiar","Necesita ensayo"}}

type Item struct { Name string; Vals []float64 }
type Row struct {
	Name    string  `json:"name"`
	Score   float64 `json:"score"`
	Verdict string  `json:"verdict"`
}
type Summary struct {
	Count   int                `json:"count"`
	Average float64            `json:"average"`
	Best    string             `json:"best"`
	Items   []Row              `json:"items"`
	Totals  map[string]float64 `json:"totals"`
}

func Score(vals []float64) float64 {
	s := 0.0
	for i, f := range Fields {
		v := 0.0
		if i < len(vals) { v = vals[i] }
		v = math.Max(0, math.Min(v, f.Max)) / f.Max
		if f.Invert { v = 1 - v }
		s += f.Weight * v
	}
	return math.Round(s*10000) / 100
}
func Verdict(score float64, lang string) string {
	idx := 2
	if score >= 70 { idx = 0 } else if score >= 45 { idx = 1 }
	col := 0
	if lang == "pt" { col = 1 } else if lang == "es" { col = 2 }
	return Verdicts[idx][col]
}
func Summarize(items []Item) (Summary, error) {
	if len(items) == 0 { return Summary{}, fmt.Errorf("items must not be empty") }
	totals := map[string]float64{}
	rows := []Row{}
	for _, it := range items {
		if it.Name == "" || len(it.Vals) != len(Fields) {
			return Summary{}, fmt.Errorf("item %q needs a name and all numeric fields", it.Name)
		}
		for i, v := range it.Vals {
			if v < 0 || math.IsNaN(v) { return Summary{}, fmt.Errorf("item %q has a negative field", it.Name) }
			totals[Fields[i].Key] = math.Round((totals[Fields[i].Key]+v)*100) / 100
		}
		sc := Score(it.Vals)
		rows = append(rows, Row{it.Name, sc, Verdict(sc, "en")})
	}
	sort.Slice(rows, func(i, j int) bool { return rows[i].Score > rows[j].Score })
	sum := 0.0
	for _, r := range rows { sum += r.Score }
	return Summary{len(rows), math.Round(sum/float64(len(rows))*100) / 100, rows[0].Name, rows, totals}, nil
}
func DemoItems() []Item { return []Item{{Name:"Opening roar",Vals:[]float64{10.0,9.0,4.0,132.0}},{Name:"Scarf sway",Vals:[]float64{6.0,10.0,6.0,84.0}},{Name:"Derby classic",Vals:[]float64{9.0,8.0,12.0,118.0}},{Name:"Last-minute push",Vals:[]float64{10.0,7.0,3.0,145.0}}} }
func ParseItems(data []byte) ([]Item, error) {
	var raw struct { Items []map[string]json.RawMessage `json:"items"` }
	if err := json.Unmarshal(data, &raw); err != nil { return nil, err }
	if len(raw.Items) == 0 { return nil, fmt.Errorf("no items found in JSON") }
	items := []Item{}
	for _, m := range raw.Items {
		var name string
		if err := json.Unmarshal(m["name"], &name); err != nil { return nil, fmt.Errorf("item missing name") }
		vals := []float64{}
		for _, f := range Fields {
			var v float64
			if err := json.Unmarshal(m[f.Key], &v); err != nil { return nil, fmt.Errorf("item %q missing numeric field %s", name, f.Key) }
			vals = append(vals, v)
		}
		items = append(items, Item{name, vals})
	}
	return items, nil
}
func ChartSVG() string {
	s, _ := Summarize(DemoItems())
	h := 90 + len(s.Items)*56
	out := fmt.Sprintf("<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"640\" height=\"%d\" viewBox=\"0 0 640 %d\"><rect width=\"640\" height=\"%d\" fill=\"#0b1020\"/><text x=\"24\" y=\"40\" fill=\"#ffffff\" font-size=\"22\" font-weight=\"800\">ARA 1792 — Fan Chant and Culture Notebook</text>\n", h, h, h)
	for i, r := range s.Items {
		y := 70 + i*56
		out += fmt.Sprintf("<text x=\"24\" y=\"%d\" fill=\"#e5e7eb\" font-size=\"16\">%s</text><rect x=\"24\" y=\"%d\" width=\"520\" height=\"16\" rx=\"8\" fill=\"#ffffff22\"/><rect x=\"24\" y=\"%d\" width=\"%d\" height=\"16\" rx=\"8\" fill=\"%s\"/><text x=\"556\" y=\"%d\" fill=\"%s\" font-size=\"17\" font-weight=\"700\">%.2f</text>\n",
			y+18, r.Name, y+26, y+26, int(r.Score*5.2), Accent, y+40, Accent, r.Score)
	}
	return out + "</svg>\n"
}
