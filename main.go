package main

import (
	"encoding/json"
	"fmt"
	"os"
)

func cropName(c Crop, lang string) string {
	switch lang {
	case "pt":
		return c.NamePT
	case "es":
		return c.NameES
	default:
		return c.NameEN
	}
}

func printSummary(s Summary, lang string) {
	titles := map[string]string{
		"en": "ARA 1096 — Urban Agriculture Guide (demo, 2026-12-17)",
		"pt": "ARA 1096 — Guia de Agricultura Urbana (demo, 2026-12-17)",
		"es": "ARA 1096 — Guía de Agricultura Urbana (demo, 2026-12-17)",
	}
	p := s.Profile
	fmt.Println(titles[lang])
	fmt.Printf("profile: %.1f h sun · %.2f m2 · %s · %.1f L/day · %s\n",
		p.SunHours, p.SpaceM2, p.Container, p.WaterLPerDay, p.Experience)
	for _, r := range s.Recommendations {
		fmt.Printf("- %-18s score %3d  %-9s cycle %3d d  plants %2d  water %.2f L/day each\n",
			cropName(r.Crop, lang), r.Score, r.Verdict, r.Crop.CycleDays,
			r.SuggestedPlants, r.Crop.WaterPerDay)
	}
	fmt.Printf("best %s (%d) · %d excellent of %d crops · top-3 plan water %.2f L/day\n",
		s.BestID, s.BestScore, s.Excellent, s.CatalogSize, s.TopPlanWaterL)
}

func langArg(args []string) string {
	for i, a := range args {
		if a == "--lang" && i+1 < len(args) {
			if args[i+1] == "pt" || args[i+1] == "es" {
				return args[i+1]
			}
		}
	}
	return "en"
}

func main() {
	args := os.Args[1:]
	lang := langArg(args)
	cmd := "demo"
	if len(args) > 0 {
		cmd = args[0]
	}
	switch cmd {
	case "--version", "version":
		fmt.Println("ara1096 1.0.0")
	case "demo":
		s, err := Recommend(DemoProfile())
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		printSummary(s, lang)
	case "recommend", "recomendar", "recomendar-es":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "usage: ara1096 recommend exemplo/perfil.json")
			os.Exit(2)
		}
		raw, err := os.ReadFile(args[1])
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		var p Profile
		if err := json.Unmarshal(raw, &p); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		s, err := Recommend(p)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		printSummary(s, lang)
	case "grafico":
		out := "assets/grafico.svg"
		if len(args) > 1 {
			out = args[1]
		}
		s, _ := Recommend(DemoProfile())
		if err := os.WriteFile(out, []byte(ChartSVG(s)), 0o644); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Println("wrote", out)
	case "serve":
		if err := serve(); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	default:
		fmt.Fprintln(os.Stderr, "commands: demo | recommend <perfil.json> | grafico [out.svg] | serve | --version  [--lang en|pt|es]")
		os.Exit(2)
	}
}
