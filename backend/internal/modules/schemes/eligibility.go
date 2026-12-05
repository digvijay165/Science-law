// Package schemes stores state-specific government schemes and evaluates eligibility rules.
// Results are never a guarantee: the outcome is "potentially eligible", "check with department"
// or "not eligible because …", always shown with the scheme's last verified date.
package schemes

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
)

// Rules is the JSON stored in schemes.eligibility_rules. Every field is optional; an empty Rules
// means "no structured criteria recorded — read the official notification".
type Rules struct {
	MinAge             *int     `json:"minAge,omitempty"`
	MaxAge             *int     `json:"maxAge,omitempty"`
	MaxAnnualIncome    *int64   `json:"maxAnnualIncome,omitempty"` // rupees, family income
	Genders            []string `json:"genders,omitempty"`         // female | male | transgender
	Categories         []string `json:"categories,omitempty"`      // general | obc | mbc | sc | st | ews
	EducationLevels    []string `json:"educationLevels,omitempty"` // none | primary | secondary | higher_secondary | ug | pg | phd | diploma
	Occupations        []string `json:"occupations,omitempty"`     // student | farmer | worker | unemployed | self_employed | salaried
	ResidentStates     []string `json:"residentStates,omitempty"`  // ["RJ"]
	DisabilityRequired bool     `json:"disabilityRequired,omitempty"`
	BPLRequired        bool     `json:"bplRequired,omitempty"`
	MinMarksPercent    *float64 `json:"minMarksPercent,omitempty"`
	Notes              string   `json:"notes,omitempty"` // criteria that cannot be checked automatically
}

// Profile is what the user tells us. Pointers/empty strings mean "not provided".
type Profile struct {
	StateCode      string   `json:"stateCode" binding:"omitempty,len=2,alpha"`
	Age            *int     `json:"age" binding:"omitempty,min=0,max=120"`
	AnnualIncome   *int64   `json:"annualIncome" binding:"omitempty,min=0"`
	Gender         string   `json:"gender" binding:"omitempty,oneof=female male transgender"`
	Category       string   `json:"category" binding:"omitempty,oneof=general obc mbc sc st ews"`
	EducationLevel string   `json:"educationLevel" binding:"omitempty,oneof=none primary secondary higher_secondary diploma ug pg phd"`
	Occupation     string   `json:"occupation" binding:"omitempty,oneof=student farmer worker unemployed self_employed salaried"`
	HasDisability  *bool    `json:"hasDisability"`
	IsBPL          *bool    `json:"isBpl"`
	MarksPercent   *float64 `json:"marksPercent" binding:"omitempty,min=0,max=100"`
	CategoryFilter string   `json:"schemeCategory" binding:"omitempty,max=30"`
}

type Status string

const (
	PotentiallyEligible Status = "potentially_eligible"  // every checkable rule passed
	NeedsCheck          Status = "check_with_department" // nothing failed, but some info is missing or unrecorded
	NotEligible         Status = "not_eligible"          // at least one rule clearly failed
)

type Criterion struct {
	Field  string `json:"field"`
	Result string `json:"result"` // pass | fail | unknown
	En     string `json:"en"`
	Hi     string `json:"hi"`
}

type Evaluation struct {
	Status   Status      `json:"status"`
	Criteria []Criterion `json:"criteria"`
}

func ParseRules(s string) (Rules, error) {
	var r Rules
	if strings.TrimSpace(s) == "" {
		return r, nil
	}
	dec := json.NewDecoder(strings.NewReader(s))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&r); err != nil {
		return r, fmt.Errorf("invalid eligibility rules: %w", err)
	}
	return r, nil
}

// Evaluate checks each rule against the profile.
func Evaluate(r Rules, p Profile) Evaluation {
	var ev Evaluation
	add := func(field, result, en, hi string) {
		ev.Criteria = append(ev.Criteria, Criterion{Field: field, Result: result, En: en, Hi: hi})
	}
	unknown := func(field, en, hi string) { add(field, "unknown", en, hi) }

	if len(r.ResidentStates) > 0 {
		switch {
		case p.StateCode == "":
			unknown("state", "Residence state not provided.", "निवास राज्य नहीं बताया।")
		case slices.Contains(r.ResidentStates, strings.ToUpper(p.StateCode)):
			add("state", "pass", "You live in an eligible state.", "आप पात्र राज्य में रहते हैं।")
		default:
			add("state", "fail", "Only for residents of "+strings.Join(r.ResidentStates, ", ")+".", "केवल "+strings.Join(r.ResidentStates, ", ")+" के निवासियों के लिए।")
		}
	}
	if r.MinAge != nil || r.MaxAge != nil {
		lo, hi := 0, 200
		if r.MinAge != nil {
			lo = *r.MinAge
		}
		if r.MaxAge != nil {
			hi = *r.MaxAge
		}
		rangeEn, rangeHi := ageRange(r.MinAge, r.MaxAge)
		switch {
		case p.Age == nil:
			unknown("age", "Age not provided (required: "+rangeEn+").", "उम्र नहीं बताई (आवश्यक: "+rangeHi+")।")
		case *p.Age >= lo && *p.Age <= hi:
			add("age", "pass", "Age is within "+rangeEn+".", "उम्र "+rangeHi+" के भीतर है।")
		default:
			add("age", "fail", "Age must be "+rangeEn+".", "उम्र "+rangeHi+" होनी चाहिए।")
		}
	}
	if r.MaxAnnualIncome != nil {
		limit := formatINR(*r.MaxAnnualIncome)
		switch {
		case p.AnnualIncome == nil:
			unknown("income", "Family income not provided (limit "+limit+" a year).", "पारिवारिक आय नहीं बताई (सीमा "+limit+" प्रति वर्ष)।")
		case *p.AnnualIncome <= *r.MaxAnnualIncome:
			add("income", "pass", "Family income is within the "+limit+" limit.", "पारिवारिक आय "+limit+" की सीमा में है।")
		default:
			add("income", "fail", "Family income must not exceed "+limit+" a year.", "पारिवारिक आय "+limit+" प्रति वर्ष से अधिक नहीं होनी चाहिए।")
		}
	}
	listRule := func(field string, allowed []string, got, enName, hiName string) {
		if len(allowed) == 0 {
			return
		}
		switch {
		case got == "":
			unknown(field, enName+" not provided.", hiName+" नहीं बताया।")
		case slices.Contains(allowed, got):
			add(field, "pass", enName+" matches.", hiName+" मेल खाता है।")
		default:
			add(field, "fail", enName+" must be one of: "+strings.Join(allowed, ", ")+".", hiName+" इनमें से होना चाहिए: "+strings.Join(allowed, ", ")+"।")
		}
	}
	listRule("gender", r.Genders, p.Gender, "Gender", "लिंग")
	listRule("category", r.Categories, p.Category, "Social category", "सामाजिक वर्ग")
	listRule("education", r.EducationLevels, p.EducationLevel, "Education level", "शिक्षा स्तर")
	listRule("occupation", r.Occupations, p.Occupation, "Occupation", "व्यवसाय")

	boolRule := func(field string, required bool, got *bool, en, hi string) {
		if !required {
			return
		}
		switch {
		case got == nil:
			unknown(field, en+" (not provided).", hi+" (नहीं बताया)।")
		case *got:
			add(field, "pass", en+".", hi+"।")
		default:
			add(field, "fail", "Required: "+en+".", "आवश्यक: "+hi+"।")
		}
	}
	boolRule("disability", r.DisabilityRequired, p.HasDisability, "Person with disability", "दिव्यांग व्यक्ति")
	boolRule("bpl", r.BPLRequired, p.IsBPL, "Below poverty line (BPL) family", "गरीबी रेखा से नीचे (BPL) परिवार")

	if r.MinMarksPercent != nil {
		need := fmt.Sprintf("%.0f%%", *r.MinMarksPercent)
		switch {
		case p.MarksPercent == nil:
			unknown("marks", "Marks not provided (minimum "+need+").", "अंक नहीं बताए (न्यूनतम "+need+")।")
		case *p.MarksPercent >= *r.MinMarksPercent:
			add("marks", "pass", "Marks meet the "+need+" minimum.", "अंक "+need+" न्यूनतम को पूरा करते हैं।")
		default:
			add("marks", "fail", "Minimum marks required: "+need+".", "न्यूनतम आवश्यक अंक: "+need+"।")
		}
	}
	if r.Notes != "" {
		unknown("other", "Also check: "+r.Notes, "यह भी जांचें: "+r.Notes)
	}
	if len(ev.Criteria) == 0 {
		unknown("rules", "No structured criteria are recorded for this scheme. Read the official notification.", "इस योजना के लिए कोई मानदंड दर्ज नहीं है। आधिकारिक अधिसूचना पढ़ें।")
	}

	ev.Status = PotentiallyEligible
	for _, c := range ev.Criteria {
		if c.Result == "fail" {
			ev.Status = NotEligible
			break
		}
		if c.Result == "unknown" {
			ev.Status = NeedsCheck
		}
	}
	return ev
}

func ageRange(lo, hi *int) (string, string) {
	switch {
	case lo != nil && hi != nil:
		return fmt.Sprintf("%d–%d years", *lo, *hi), fmt.Sprintf("%d–%d वर्ष", *lo, *hi)
	case lo != nil:
		return fmt.Sprintf("at least %d years", *lo), fmt.Sprintf("कम से कम %d वर्ष", *lo)
	default:
		return fmt.Sprintf("at most %d years", *hi), fmt.Sprintf("अधिकतम %d वर्ष", *hi)
	}
}

// formatINR writes rupees with Indian digit grouping: 250000 -> ₹2,50,000.
func formatINR(n int64) string {
	s := fmt.Sprint(n)
	if len(s) <= 3 {
		return "₹" + s
	}
	head, tail := s[:len(s)-3], s[len(s)-3:]
	var parts []string
	for len(head) > 2 {
		parts = append([]string{head[len(head)-2:]}, parts...)
		head = head[:len(head)-2]
	}
	if head != "" {
		parts = append([]string{head}, parts...)
	}
	return "₹" + strings.Join(parts, ",") + "," + tail
}
