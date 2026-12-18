package main

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strings"
)

const version = "1.0.0"

func printResult(title string, r Result) {
	fmt.Printf("ARA 2028 — Smart Traffic Signal Lab (%s, %s)\n", title, r.ReferenceDate)
	for _, it := range r.Items {
		fmt.Printf("- %-28s score %6.2f  %-8s %s\n", it.Name, it.Score, it.Status, it.Detail)
	}
	keys := make([]string, 0, len(r.Metrics))
	for k := range r.Metrics {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	parts := make([]string, 0, len(keys))
	for _, k := range keys {
		parts = append(parts, fmt.Sprintf("%s=%.2f", k, r.Metrics[k]))
	}
	fmt.Println("metrics: " + strings.Join(parts, " · "))
	for _, note := range r.Notes {
		fmt.Println("note: " + note)
	}
}

func usage() {
	fmt.Println("usage: ara2028 demo|tune <file.json>|grafico [path]|serve|--version [--lang en|pt|es]")
}

func main() {
	args := []string{}
	for i := 1; i < len(os.Args); i++ {
		if os.Args[i] == "--lang" && i+1 < len(os.Args) {
			i++ // CLI text stays in English; page and READMEs cover EN/PT/ES
			continue
		}
		args = append(args, os.Args[i])
	}
	if len(args) == 0 {
		usage()
		os.Exit(2)
	}
	switch args[0] {
	case "--version", "version":
		fmt.Println("ara2028 " + version)
	case "demo":
		printResult("demo", Demo())
	case "tune":
		if len(args) < 2 {
			usage()
			os.Exit(2)
		}
		data, err := os.ReadFile(args[1])
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		r, err := Analyze(data)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		_ = enc.Encode(r)
	case "grafico":
		svg := ChartSVG(Demo())
		if len(args) >= 2 {
			if err := os.WriteFile(args[1], []byte(svg), 0o644); err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}
			fmt.Println("wrote " + args[1])
		} else {
			fmt.Print(svg)
		}
	case "serve":
		if err := Serve(); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	default:
		usage()
		os.Exit(2)
	}
}
