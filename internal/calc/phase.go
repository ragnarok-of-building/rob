package calc

import (
	"math"

	"ragnarok-of-building/internal/gamedata"
)

// A phase is a stage of the server a build is simulated on: LATAM as it is
// (""), or the next stage kRO already had, which LATAM takes later. A phase
// carries what changed in it: level caps, skill formulas and timings. What
// it does not change stays as on LATAM.

// PhaseKRO2212 is kRO's 21/12/2022 update: base level 260 / job 55 for the
// fourth classes and the rebalance after the one LATAM runs (formulas from
// latam-ro-calc's REBALANCE_2026_PATCHES, whose references were published
// in February 2026). LATAM's ROADMAP 2027 lists the level cap for Q1 2027.
const PhaseKRO2212 = "kro-2022-12"

// Phase describes one server stage.
type Phase struct {
	ID    string
	Label string // PT, for the selector
	Short string // PT, for the preview mark
	// Level caps of the fourth classes (0 = LATAM's).
	MaxBaseLv4, MaxJobLv4 int
	Sources               []string
}

// Phases are the stages a build can choose, LATAM first.
var Phases = []Phase{
	{ID: "", Label: "LATAM atual", Short: "LATAM"},
	{
		ID: PhaseKRO2212, Label: "Próxima fase: 260/55 + rebalance (kRO 21/12/2022)", Short: "Prévia 260/55",
		MaxBaseLv4: 260, MaxJobLv4: 55,
		Sources: []string{
			"https://ro.gnjoy.com/news/notice/View.asp?BBSMode=10001&seq=7670&curpage=1",
			"https://www.divine-pride.net/forum/index.php?/topic/3723-kro-jobs-improvement-project/page/14/#comment-12421",
			"https://github.com/adsonpleal/latam-ro-calc (src/app/skills/rebalance-2026.ts)",
		},
	},
}

// PhaseByID returns a phase; nil for an unknown ID.
func PhaseByID(id string) *Phase {
	for i := range Phases {
		if Phases[i].ID == id {
			return &Phases[i]
		}
	}
	return nil
}

// levelCaps are a job's base and job level caps in a phase.
func levelCaps(j *gamedata.Job, phase string) (int, int) {
	maxBase, maxJob := 99, 50
	if j != nil && j.MaxBaseLv > 0 {
		maxBase, maxJob = j.MaxBaseLv, j.MaxJobLv
	}
	if p := PhaseByID(phase); p != nil && j != nil && j.Fourth && p.MaxBaseLv4 > 0 {
		maxBase, maxJob = max(maxBase, p.MaxBaseLv4), max(maxJob, p.MaxJobLv4)
	}
	return maxBase, maxJob
}

var (
	phaseByJob    = map[string]map[string]map[string]*SkillFormula{} // phase -> job -> skill code
	phaseStates   = map[string]map[string][]StateOption{}            // phase -> job -> extra states
	phaseTimings  = map[string]map[string]PhaseTiming{}              // phase -> skill code
	phaseSkillSet = map[string]map[string]bool{}                     // phase -> skill codes it changes
)

// regPhase registers a skill formula a phase replaces (variants as regJob).
func regPhase(phase, job string, f *SkillFormula) {
	if f.CritRate == 0 {
		f.CritRate = 1
	}
	if f.CritDmg == 0 {
		f.CritDmg = 1
	}
	f.Phase = phase
	byJob := phaseByJob[phase]
	if byJob == nil {
		byJob = map[string]map[string]*SkillFormula{}
		phaseByJob[phase] = byJob
	}
	if byJob[job] == nil {
		byJob[job] = map[string]*SkillFormula{}
	}
	if phaseSkillSet[phase] == nil {
		phaseSkillSet[phase] = map[string]bool{}
	}
	phaseSkillSet[phase][f.Code] = true
	if first := byJob[job][f.Code]; first != nil {
		if first.Variant == "" {
			first.Variant = "Normal"
		}
		first.Alts = append(first.Alts, f)
		return
	}
	byJob[job][f.Code] = f
}

func regPhaseStates(phase, job string, opts []StateOption) {
	if phaseStates[phase] == nil {
		phaseStates[phase] = map[string][]StateOption{}
	}
	phaseStates[phase][job] = append(phaseStates[phase][job], opts...)
}

// TimeSpec is a skill time in seconds: Levels per level when set, else
// Base + PerLv × level.
type TimeSpec struct {
	Base, PerLv float64
	Levels      []float64
}

// Ms is the time at a skill level, in milliseconds.
func (t *TimeSpec) Ms(lv int) int {
	v := t.Base + t.PerLv*float64(lv)
	if len(t.Levels) > 0 {
		v = t.Levels[min(max(lv, 1), len(t.Levels))-1]
	}
	return max(0, int(math.Round(v*1000)))
}

// PhaseTiming is the times a phase changes for a skill (nil = unchanged).
type PhaseTiming struct {
	Cast, Fixed, After, Cooldown *TimeSpec
}

func regPhaseTiming(phase, code string, t PhaseTiming) {
	if phaseTimings[phase] == nil {
		phaseTimings[phase] = map[string]PhaseTiming{}
	}
	phaseTimings[phase][code] = t
	if phaseSkillSet[phase] == nil {
		phaseSkillSet[phase] = map[string]bool{}
	}
	phaseSkillSet[phase][code] = true
}

// PhaseChanges reports whether a phase changes a skill (formula or times).
func PhaseChanges(phase, code string) bool { return phaseSkillSet[phase][code] }

// LevelCaps are a job's base and job level caps on a phase.
func LevelCaps(j *gamedata.Job, phase string) (int, int) { return levelCaps(j, phase) }
