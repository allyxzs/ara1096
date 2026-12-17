package main

import (
	"fmt"
	"math"
	"sort"
)

// Profile is the grower's real constraints: sun, space, container, water, skill.
type Profile struct {
	SunHours     float64 `json:"sun_hours"`
	SpaceM2      float64 `json:"space_m2"`
	Container    string  `json:"container"` // pot | bed
	WaterLPerDay float64 `json:"water_l_per_day"`
	Experience   string  `json:"experience"` // beginner | intermediate | advanced
}

// Crop is one entry of the built-in urban-garden catalog.
type Crop struct {
	ID          string  `json:"id"`
	NameEN      string  `json:"name_en"`
	NamePT      string  `json:"name_pt"`
	NameES      string  `json:"name_es"`
	MinSun      float64 `json:"min_sun_hours"`
	IdealSun    float64 `json:"ideal_sun_hours"`
	SpacePerM2  float64 `json:"space_per_plant_m2"`
	WaterPerDay float64 `json:"water_l_per_plant_day"`
	CycleDays   int     `json:"cycle_days"`
	Difficulty  int     `json:"difficulty"` // 1 easy .. 3 demanding
	PotOK       bool    `json:"pot_ok"`
	BedOK       bool    `json:"bed_ok"`
	TipEN       string  `json:"tip_en"`
	TipPT       string  `json:"tip_pt"`
	TipES       string  `json:"tip_es"`
}

func Catalog() []Crop {
	return []Crop{
		{"lettuce", "Lettuce", "Alface", "Lechuga", 3, 5, 0.04, 0.25, 45, 1, true, true, "Harvest outer leaves and keep the heart growing.", "Colha as folhas externas e mantenha o miolo crescendo.", "Cosecha las hojas externas y deja crecer el corazón."},
		{"tomato", "Cherry tomato", "Tomate-cereja", "Tomate cherry", 6, 8, 0.25, 1.20, 90, 2, true, true, "Stake early and prune suckers weekly.", "Amarre cedo e pode os brotos laterais toda semana.", "Entutora temprano y poda los chupones cada semana."},
		{"basil", "Basil", "Manjericão", "Albahaca", 5, 7, 0.05, 0.35, 60, 1, true, true, "Pinch the tips often so it bushes instead of flowering.", "Belisque as pontas para ramificar em vez de florescer.", "Pellizca las puntas para que ramifique en vez de florecer."},
		{"mint", "Mint", "Hortelã", "Menta", 3, 5, 0.06, 0.40, 70, 1, true, false, "Always in its own pot: roots invade everything nearby.", "Sempre em vaso próprio: as raízes invadem tudo ao redor.", "Siempre en su propia maceta: las raíces invaden todo."},
		{"carrot", "Carrot", "Cenoura", "Zanahoria", 5, 7, 0.02, 0.20, 80, 2, true, true, "Deep, loose, stone-free soil makes straight roots.", "Solo fundo, solto e sem pedras faz raízes retas.", "Suelo profundo, suelto y sin piedras da raíces rectas."},
		{"pepper", "Pepper", "Pimentão", "Pimiento", 6, 8, 0.20, 0.90, 100, 2, true, true, "Loves heat; mulch keeps roots evenly moist.", "Adora calor; cobertura morta mantém a umidade estável.", "Le encanta el calor; el acolchado estabiliza la humedad."},
		{"strawberry", "Strawberry", "Morango", "Fresa", 5, 7, 0.06, 0.35, 90, 2, true, true, "Keep fruit off the soil with straw or a hanging pot.", "Mantenha os frutos longe do solo com palha ou vaso suspenso.", "Mantén la fruta fuera del suelo con paja o maceta colgante."},
		{"kale", "Kale", "Couve", "Col rizada", 4, 6, 0.16, 0.60, 75, 1, true, true, "Pick lower leaves; the plant keeps producing for months.", "Colha as folhas de baixo; produz por meses.", "Cosecha las hojas bajas; produce durante meses."},
		{"radish", "Radish", "Rabanete", "Rábano", 4, 6, 0.01, 0.15, 30, 1, true, true, "The fastest win: sow a small row every two weeks.", "O ganho mais rápido: semeie um pouco a cada duas semanas.", "La victoria más rápida: siembra poco cada dos semanas."},
		{"cucumber", "Cucumber", "Pepino", "Pepino", 6, 8, 0.40, 1.50, 65, 3, false, true, "Needs a trellis and steady water, never drought swings.", "Precisa de treliça e água constante, sem oscilações.", "Necesita enrejado y agua constante, sin oscilaciones."},
		{"bean", "Bush bean", "Feijão-vagem", "Judía verde", 5, 7, 0.08, 0.50, 60, 1, true, true, "Fixes nitrogen: a kind neighbour for leafy greens.", "Fixa nitrogênio: vizinho gentil das folhas verdes.", "Fija nitrógeno: buen vecino de las hojas verdes."},
		{"zucchini", "Zucchini", "Abobrinha", "Calabacín", 6, 8, 0.80, 2.00, 55, 2, false, true, "One plant feeds a family — give it the corner it demands.", "Uma planta alimenta a família — dê o canto que ela pede.", "Una planta alimenta a la familia: dale el rincón que pide."},
	}
}

type Recommendation struct {
	Crop            Crop     `json:"crop"`
	Score           int      `json:"score"`   // 0..100
	Verdict         string   `json:"verdict"` // excellent|good|possible|hard
	SunScore        int      `json:"sun_score"`
	SpaceScore      int      `json:"space_score"`
	WaterScore      int      `json:"water_score"`
	FitScore        int      `json:"fit_score"`
	SkillScore      int      `json:"skill_score"`
	CycleScore      int      `json:"cycle_score"`
	PlantsBySpace   int      `json:"plants_by_space"`
	PlantsByWater   int      `json:"plants_by_water"`
	SuggestedPlants int      `json:"suggested_plants"`
	Advice          []string `json:"advice"` // codes translated by the UI
}

type Summary struct {
	Agent           string           `json:"agent"`
	Date            string           `json:"date"`
	Profile         Profile          `json:"profile"`
	CatalogSize     int              `json:"catalog_size"`
	Excellent       int              `json:"excellent_count"`
	BestID          string           `json:"best_id"`
	BestScore       int              `json:"best_score"`
	TopPlanWaterL   float64          `json:"top_plan_water_l_per_day"`
	Recommendations []Recommendation `json:"recommendations"`
}

func clamp(v, lo, hi float64) float64 { return math.Max(lo, math.Min(hi, v)) }
func round2(v float64) float64        { return math.Round(v*100) / 100 }

func skillLevel(exp string) int {
	switch exp {
	case "advanced":
		return 3
	case "intermediate":
		return 2
	default:
		return 1
	}
}

func ValidateProfile(p Profile) error {
	if p.SunHours < 0 || p.SunHours > 16 {
		return fmt.Errorf("sun_hours must be between 0 and 16")
	}
	if p.SpaceM2 <= 0 || p.SpaceM2 > 10000 {
		return fmt.Errorf("space_m2 must be positive")
	}
	if p.Container != "pot" && p.Container != "bed" {
		return fmt.Errorf("container must be pot or bed")
	}
	if p.WaterLPerDay < 0 || p.WaterLPerDay > 100000 {
		return fmt.Errorf("water_l_per_day must be >= 0")
	}
	if p.Experience != "beginner" && p.Experience != "intermediate" && p.Experience != "advanced" {
		return fmt.Errorf("experience must be beginner, intermediate or advanced")
	}
	return nil
}

// ScoreCrop rates one crop for a profile: sun 25, space 20, water 20,
// container fit 15, skill match 10, cycle speed 10 (faster harvest, more points).
func ScoreCrop(p Profile, c Crop) Recommendation {
	// Sun (25)
	var sun float64
	switch {
	case p.SunHours >= c.IdealSun:
		sun = 25
	case p.SunHours >= c.MinSun:
		sun = 15 + 10*(p.SunHours-c.MinSun)/math.Max(0.1, c.IdealSun-c.MinSun)
	default:
		sun = 15 * p.SunHours / math.Max(0.1, c.MinSun)
	}
	// Space (20): how many plants fit, capped reward at 6 plants.
	bySpace := int(math.Floor(p.SpaceM2 / c.SpacePerM2))
	space := 20 * clamp(float64(bySpace)/6, 0, 1)
	if bySpace == 0 {
		space = 20 * clamp(p.SpaceM2/c.SpacePerM2, 0, 0.9) * 0.5
	}
	// Water (20): plants the daily budget can keep alive.
	byWater := int(math.Floor(p.WaterLPerDay / c.WaterPerDay))
	water := 20 * clamp(float64(byWater)/6, 0, 1)
	// Container fit (15)
	fit := 0.0
	if (p.Container == "pot" && c.PotOK) || (p.Container == "bed" && c.BedOK) {
		fit = 15
	}
	// Skill (10)
	gap := c.Difficulty - skillLevel(p.Experience)
	skill := 10.0
	if gap == 1 {
		skill = 6
	} else if gap >= 2 {
		skill = 3
	}
	// Cycle speed (10): 30 days or less is full marks, 110+ days near zero.
	cycle := 10 * clamp(1-float64(c.CycleDays-30)/80, 0.05, 1)
	total := int(math.Round(sun + space + water + fit + skill + cycle))
	verdict := "hard"
	switch {
	case total >= 80:
		verdict = "excellent"
	case total >= 60:
		verdict = "good"
	case total >= 40:
		verdict = "possible"
	}
	suggested := bySpace
	if byWater < suggested {
		suggested = byWater
	}
	if suggested > 12 {
		suggested = 12
	}
	advice := []string{}
	if p.SunHours < c.MinSun {
		advice = append(advice, "more_sun")
	} else if p.SunHours < c.IdealSun {
		advice = append(advice, "sun_ok")
	}
	if bySpace == 0 {
		advice = append(advice, "more_space")
	}
	if byWater == 0 {
		advice = append(advice, "more_water")
	} else if byWater < bySpace {
		advice = append(advice, "water_limits")
	}
	if fit == 0 && p.Container == "pot" {
		advice = append(advice, "needs_bed")
	}
	if fit == 0 && p.Container == "bed" {
		advice = append(advice, "needs_pot")
	}
	if gap > 0 {
		advice = append(advice, "skill_stretch")
	}
	if len(advice) == 0 {
		advice = append(advice, "go_ahead")
	}
	return Recommendation{
		Crop: c, Score: total, Verdict: verdict,
		SunScore: int(math.Round(sun)), SpaceScore: int(math.Round(space)),
		WaterScore: int(math.Round(water)), FitScore: int(fit), SkillScore: int(skill), CycleScore: int(math.Round(cycle)),
		PlantsBySpace: bySpace, PlantsByWater: byWater, SuggestedPlants: suggested,
		Advice: advice,
	}
}

func Recommend(p Profile) (Summary, error) {
	if err := ValidateProfile(p); err != nil {
		return Summary{}, err
	}
	s := Summary{Agent: "ara1096", Date: "2026-12-17", Profile: p, CatalogSize: len(Catalog())}
	for _, c := range Catalog() {
		r := ScoreCrop(p, c)
		s.Recommendations = append(s.Recommendations, r)
		if r.Verdict == "excellent" {
			s.Excellent++
		}
	}
	sort.SliceStable(s.Recommendations, func(i, j int) bool {
		if s.Recommendations[i].Score != s.Recommendations[j].Score {
			return s.Recommendations[i].Score > s.Recommendations[j].Score
		}
		return s.Recommendations[i].Crop.CycleDays < s.Recommendations[j].Crop.CycleDays
	})
	if len(s.Recommendations) > 0 {
		s.BestID = s.Recommendations[0].Crop.ID
		s.BestScore = s.Recommendations[0].Score
	}
	// Water for a starter plan: top 3 crops, sharing the daily budget
	// in ranking order so the plan never promises more water than exists.
	var w float64
	remaining := p.WaterLPerDay
	for i := 0; i < 3 && i < len(s.Recommendations); i++ {
		r := s.Recommendations[i]
		plants := r.SuggestedPlants
		if afford := int(remaining / r.Crop.WaterPerDay); afford < plants {
			plants = afford
		}
		if plants < 0 {
			plants = 0
		}
		used := float64(plants) * r.Crop.WaterPerDay
		w += used
		remaining -= used
	}
	s.TopPlanWaterL = round2(w)
	return s, nil
}

// DemoProfile is fictional and fixed: a sunny balcony with pots.
func DemoProfile() Profile {
	return Profile{SunHours: 6, SpaceM2: 2.4, Container: "pot", WaterLPerDay: 6, Experience: "beginner"}
}
