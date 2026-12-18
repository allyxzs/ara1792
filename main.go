package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
)

func show(items []Item, lang string) error {
	titles := map[string]string{"en": "ARA 1792 — Fan Chant and Culture Notebook (demo, 2026-12-18)",
		"pt": "ARA 1792 — Caderno de Cantos e Cultura da Torcida (demo, 2026-12-18)",
		"es": "ARA 1792 — Cuaderno de Cánticos y Cultura de la Hinchada (demo, 2026-12-18)"}
	s, err := Summarize(items)
	if err != nil { return err }
	fmt.Println(titles[lang])
	for _, r := range s.Items { fmt.Printf("- %-28s %6.2f  %s\n", r.Name, r.Score, Verdict(r.Score, lang)) }
	fmt.Printf("%d items · average %.2f · best %s\n", s.Count, s.Average, s.Best)
	return nil
}
func serve() {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" { http.NotFound(w, r); return }
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		io.WriteString(w, Page)
	})
	mux.HandleFunc("/api/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, "{\"ok\":true,\"agente\":\"ara1792\",\"porta\":%d}", Port)
	})
	mux.HandleFunc("/api/demo", func(w http.ResponseWriter, r *http.Request) {
		s, _ := Summarize(DemoItems())
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(s)
	})
	mux.HandleFunc("/api/notebook", func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		items, err := ParseItems(body)
		var s Summary
		if err == nil { s, err = Summarize(items) }
		w.Header().Set("Content-Type", "application/json")
		if err != nil { w.WriteHeader(400); json.NewEncoder(w).Encode(map[string]string{"error": err.Error()}); return }
		json.NewEncoder(w).Encode(s)
	})
	fmt.Printf("ARA 1792 Fan Chant and Culture Notebook at http://127.0.0.1:%d\n", Port)
	if err := http.ListenAndServe(fmt.Sprintf("127.0.0.1:%d", Port), mux); err != nil { panic(err) }
}
func main() {
	args := os.Args[1:]
	lang := "en"
	for i := 0; i+1 < len(args); i++ { if args[i] == "--lang" { lang = args[i+1] } }
	if len(args) == 0 { fmt.Println("usage: demo [--lang en|pt|es] | notebook <file.json> | grafico [path] | serve | --version"); return }
	switch args[0] {
	case "--version", "version":
		fmt.Println("ara1792 1.0.0")
	case "demo":
		if err := show(DemoItems(), lang); err != nil { fmt.Fprintln(os.Stderr, err); os.Exit(2) }
	case "notebook":
		data, err := os.ReadFile(args[1])
		if err != nil { fmt.Fprintln(os.Stderr, err); os.Exit(2) }
		items, err := ParseItems(data)
		if err == nil { err = show(items, lang) }
		if err != nil { fmt.Fprintln(os.Stderr, "error:", err); os.Exit(2) }
	case "grafico":
		if len(args) > 1 { os.WriteFile(args[1], []byte(ChartSVG()), 0644) } else { fmt.Print(ChartSVG()) }
	case "serve":
		serve()
	default:
		fmt.Println("usage: demo [--lang en|pt|es] | notebook <file.json> | grafico [path] | serve | --version")
	}
}
