package main

import (
	"os"
	"strings"
	"testing"
)

func TestCatalogTrilingual(t *testing.T) {
	if len(Catalog()) != 12 {
		t.Fatal("catalog size")
	}
	for _, c := range Catalog() {
		if c.NameEN == "" || c.NamePT == "" || c.NameES == "" || c.TipEN == "" || c.TipPT == "" || c.TipES == "" {
			t.Errorf("crop %s missing a language", c.ID)
		}
		if c.MinSun > c.IdealSun || c.SpacePerM2 <= 0 || c.WaterPerDay <= 0 || c.CycleDays <= 0 {
			t.Errorf("crop %s bad numbers", c.ID)
		}
	}
}

func TestRecommendDemo(t *testing.T) {
	s, err := Recommend(DemoProfile())
	if err != nil {
		t.Fatal(err)
	}
	if s.Agent != "ara1096" || s.CatalogSize != 12 || len(s.Recommendations) != 12 {
		t.Fatalf("%+v", s)
	}
	for i := 1; i < len(s.Recommendations); i++ {
		if s.Recommendations[i].Score > s.Recommendations[i-1].Score {
			t.Fatal("not ranked by score")
		}
	}
	if s.BestID != s.Recommendations[0].Crop.ID || s.BestScore < 60 {
		t.Fatalf("best %s %d", s.BestID, s.BestScore)
	}
	// Zucchini/cucumber need a bed: in pots their fit score is zero.
	for _, r := range s.Recommendations {
		if (r.Crop.ID == "zucchini" || r.Crop.ID == "cucumber") && r.FitScore != 0 {
			t.Errorf("%s should not fit pots", r.Crop.ID)
		}
		if r.Score < 0 || r.Score > 100 {
			t.Errorf("%s score out of range", r.Crop.ID)
		}
	}
}

func TestSunAndWaterMatter(t *testing.T) {
	shady := DemoProfile()
	shady.SunHours = 1
	a, _ := Recommend(DemoProfile())
	b, _ := Recommend(shady)
	if b.BestScore >= a.BestScore {
		t.Fatal("less sun should lower the best score")
	}
	dry := DemoProfile()
	dry.WaterLPerDay = 0
	c, _ := Recommend(dry)
	for _, r := range c.Recommendations {
		if r.SuggestedPlants != 0 {
			t.Fatal("no water, no suggested plants")
		}
	}
	bed := Profile{SunHours: 8, SpaceM2: 12, Container: "bed", WaterLPerDay: 30, Experience: "advanced"}
	d, err := Recommend(bed)
	if err != nil || d.Excellent == 0 {
		t.Fatalf("big sunny bed should have excellent crops: %+v %v", d, err)
	}
	// Mint in a bed is the odd one out.
	for _, r := range d.Recommendations {
		if r.Crop.ID == "mint" && r.FitScore != 0 {
			t.Fatal("mint should stay in its own pot")
		}
	}
}

func TestValidateProfile(t *testing.T) {
	bad := []Profile{
		{SunHours: 20, SpaceM2: 1, Container: "pot", WaterLPerDay: 1, Experience: "beginner"},
		{SunHours: 5, SpaceM2: 0, Container: "pot", WaterLPerDay: 1, Experience: "beginner"},
		{SunHours: 5, SpaceM2: 1, Container: "roof", WaterLPerDay: 1, Experience: "beginner"},
		{SunHours: 5, SpaceM2: 1, Container: "pot", WaterLPerDay: -1, Experience: "beginner"},
		{SunHours: 5, SpaceM2: 1, Container: "pot", WaterLPerDay: 1, Experience: "pro"},
	}
	for _, p := range bad {
		if _, err := Recommend(p); err == nil {
			t.Errorf("should reject %+v", p)
		}
	}
}

func TestChartDeterministic(t *testing.T) {
	s, _ := Recommend(DemoProfile())
	a, b := ChartSVG(s), ChartSVG(s)
	if a != b || !strings.Contains(a, "#b6f34c") {
		t.Fatal("chart")
	}
}

func TestTrilingualPage(t *testing.T) {
	for _, needle := range []string{"en:{", "pt:{", "es:{", "localStorage", "ara1096-lang", `data-lang="en"`, `data-lang="pt"`, `data-lang="es"`, "#b6f34c"} {
		if !strings.Contains(pageHTML, needle) {
			t.Errorf("page missing %s", needle)
		}
	}
	keys := []string{"title", "subtitle", "profile", "sun", "space", "container", "pot", "bed",
		"water", "experience", "beginner", "intermediate", "advanced", "best", "ranking",
		"cycle", "plants", "limits", "v_excellent", "a_more_sun", "a_go_ahead"}
	for _, key := range keys {
		if n := strings.Count(pageHTML, "{"+key+":\"") + strings.Count(pageHTML, ","+key+":\""); n != 3 {
			t.Errorf("key %s appears %d times, want 3", key, n)
		}
	}
}

func TestReadmesTrilingual(t *testing.T) {
	for _, f := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
		raw, err := os.ReadFile(f)
		if err != nil {
			t.Fatalf("%s: %v", f, err)
		}
		for _, link := range []string{"README.md", "README.pt-BR.md", "README.es.md", "assets/demo.gif", "assets/print.png", "assets/grafico.svg", "10960"} {
			if !strings.Contains(string(raw), link) {
				t.Errorf("%s missing %s", f, link)
			}
		}
	}
}
