package cybershield

import (
	"context"
	"regexp"
	"strings"
)

// rule is one scam pattern. A rule fires once per message even if several patterns match.
type rule struct {
	code     string
	category string
	weight   int
	patterns []*regexp.Regexp
	en, hi   string
}

func r(code, category string, weight int, en, hi string, pats ...string) rule {
	ru := rule{code: code, category: category, weight: weight, en: en, hi: hi}
	for _, p := range pats {
		ru.patterns = append(ru.patterns, regexp.MustCompile("(?i)"+p))
	}
	return ru
}

// Rules cover common Indian SMS / WhatsApp scams in English, Hindi and Hinglish.
var rules = []rule{
	r("kyc_block", "kyc", 35, "Threatens that your account or SIM will be blocked unless you update KYC.",
		"KYC अपडेट न करने पर खाता या सिम बंद होने की धमकी देता है।",
		`\bkyc\b.{0,60}(block|suspend|expire|band|update|pending)`, `(block|suspend|band).{0,60}\bkyc\b`, `केवाईसी`, `खाता.{0,20}बंद`),
	r("otp_request", "otp", 40, "Asks you to share an OTP. No bank, government office or company ever asks for your OTP.",
		"OTP बताने को कहता है। कोई बैंक या सरकारी विभाग कभी OTP नहीं मांगता।",
		`(share|send|tell|batao|bataye|provide).{0,30}\botp\b`, `\botp\b.{0,30}(share|send|bata|de do|dijiye)`, `ओटीपी.{0,20}(बताएं|भेजें|शेयर)`),
	r("digital_arrest", "impersonation", 45, "Claims to be police, CBI, ED or customs and talks about arrest. 'Digital arrest' does not exist in Indian law.",
		"पुलिस, CBI, ED या कस्टम्स बनकर गिरफ्तारी की बात करता है। 'डिजिटल अरेस्ट' कानून में नहीं है।",
		`digital arrest`, `(cbi|\bed\b|customs|narcotics|police|crime branch|trai|cyber cell).{0,80}(arrest|warrant|case|fir|money laundering)`,
		`डिजिटल अरेस्ट`, `(गिरफ्तार|वारंट).{0,40}(पुलिस|सीबीआई)`),
	r("electricity_cut", "utility", 35, "Threatens to cut electricity tonight unless you call a number. Discoms do not do this by SMS.",
		"बिजली काटने की धमकी देकर नंबर पर कॉल करवाता है। बिजली विभाग ऐसा SMS नहीं भेजता।",
		`(electricity|power|bijli).{0,60}(disconnect|cut|kat).{0,60}(tonight|today|9[.:]30|call)`, `बिजली.{0,40}(कट|काट)`),
	r("prize_lottery", "lottery", 35, "Says you won a prize, lottery or KBC money.", "इनाम, लॉटरी या KBC जीतने की बात करता है।",
		`(won|winner|congratulations).{0,60}(prize|lottery|lakh|crore|kbc|car)`, `\bkbc\b`, `लॉटरी`, `इनाम.{0,20}जीत`),
	r("job_task", "job", 30, "Offers easy money for liking videos, rating hotels or part-time 'tasks'.",
		"वीडियो लाइक या होटल रेटिंग जैसे 'टास्क' से आसान कमाई का लालच देता है।",
		`(part[- ]?time|work from home|daily).{0,60}(earn|income|₹|rs\.?)`, `(like|rate|review).{0,40}(video|hotel|youtube|google map).{0,60}(earn|pay|₹|rs)`, `घर बैठे.{0,30}कमाएं`),
	r("refund_mistake", "upi", 35, "Says money was sent to you by mistake and asks you to return it or approve a request.",
		"गलती से पैसे भेजने की बात कहकर वापस करने या अनुरोध मंज़ूर करने को कहता है।",
		`(sent|transferred).{0,40}(by mistake|wrongly|galti)`, `galti se`, `गलती से.{0,30}(पैसे|रुपये)`),
	r("urgency", "pressure", 15, "Creates urgency ('immediately', 'within 24 hours', 'last chance').",
		"जल्दबाज़ी पैदा करता है ('तुरंत', '24 घंटे में', 'आखिरी मौका')।",
		`\b(immediately|urgent|within \d+ ?(hours|hrs|minutes)|last chance|today only|tonight)\b`, `तुरंत|अभी|आखिरी मौका`),
	r("remote_app", "malware", 40, "Asks you to install a screen-sharing or APK app (AnyDesk, TeamViewer, .apk).",
		"AnyDesk, TeamViewer या .apk ऐप इंस्टॉल करने को कहता है।",
		`anydesk|teamviewer|quicksupport|rustdesk|\.apk\b`),
	r("loan_instant", "loan", 25, "Offers an instant loan with no documents, often from illegal loan apps.",
		"बिना कागज़ के तुरंत लोन का लालच, अक्सर अवैध लोन ऐप।",
		`(instant|pre[- ]?approved).{0,30}loan`, `loan.{0,40}(no documents|without documents|bina)`),
	r("parcel_customs", "impersonation", 30, "Claims a parcel with illegal items is held by customs or FedEx.",
		"अवैध सामान वाला पार्सल कस्टम्स/FedEx में पकड़े जाने का दावा।",
		`(parcel|courier|fedex|dhl).{0,80}(drugs|illegal|seized|customs)`),
	r("investment", "investment", 30, "Promises guaranteed or very high returns on trading or crypto.",
		"ट्रेडिंग या क्रिप्टो में गारंटीड/बहुत ज़्यादा मुनाफ़े का वादा।",
		`(guaranteed|assured|double).{0,40}(return|profit|money)`, `\d{2,3}\s?% (daily|weekly|monthly) (return|profit)`),
	r("gov_scheme_fee", "impersonation", 30, "Asks for a 'registration fee' to receive a government scheme benefit. Government schemes do not charge such fees by phone.",
		"सरकारी योजना का लाभ देने के लिए 'रजिस्ट्रेशन फीस' मांगता है।",
		`(pm|pradhan mantri|yojana|scheme).{0,80}(fee|charge|pay ₹|pay rs)`, `योजना.{0,60}(फीस|शुल्क)`),
}

var reURL = regexp.MustCompile(`(?i)\b((?:https?://|www\.)[^\s<>"']+|[a-z0-9][a-z0-9-]{1,62}(?:\.[a-z0-9-]{2,63})+/[^\s<>"']*)`)

type MessageResult struct {
	Score    int         `json:"score"`
	Verdict  string      `json:"verdict"`
	Category string      `json:"category"`
	Reasons  []Reason    `json:"reasons"`
	Links    []URLResult `json:"links"`
	AI       *AIOpinion  `json:"ai,omitempty"`
}

type AIOpinion struct {
	Summary  string   `json:"summary"`
	Provider string   `json:"provider"`
	Masked   []string `json:"maskedBeforeSending"`
	Skipped  string   `json:"skipped,omitempty"` // e.g. external_consent_required
}

// AnalyzeMessage applies the rules and checks every link found in the text.
func (a *URLAnalyzer) AnalyzeMessage(ctx context.Context, text string) MessageResult {
	res := MessageResult{Category: "none"}
	best := 0
	for _, ru := range rules {
		for _, p := range ru.patterns {
			if p.MatchString(text) {
				res.Reasons = append(res.Reasons, Reason{Code: ru.code, Weight: ru.weight, En: ru.en, Hi: ru.hi})
				res.Score += ru.weight
				if ru.weight > best && ru.category != "pressure" {
					best, res.Category = ru.weight, ru.category
				}
				break
			}
		}
	}
	seen := map[string]bool{}
	for _, m := range reURL.FindAllString(text, 10) {
		m = strings.TrimRight(m, ".,);:!?")
		if seen[m] {
			continue
		}
		seen[m] = true
		u := a.Analyze(ctx, m)
		res.Links = append(res.Links, u)
		if u.Score > 0 {
			res.Score += u.Score / 2
		}
		if u.Verdict == "dangerous" {
			res.Score = max(res.Score, 60)
		}
	}
	if len(res.Links) > 0 && len(res.Reasons) > 0 {
		res.Reasons = append(res.Reasons, Reason{Code: "link_with_pressure", Weight: 10,
			En: "Combines a link with a warning or offer: the classic phishing pattern.", Hi: "चेतावनी/ऑफ़र के साथ लिंक भेजता है: फ़िशिंग का आम तरीका।"})
		res.Score += 10
	}
	res.Score = max(0, min(100, res.Score))
	switch {
	case res.Score >= 60:
		res.Verdict = "dangerous"
	case res.Score >= 30:
		res.Verdict = "suspicious"
	case len(res.Reasons) == 0 && len(res.Links) == 0:
		res.Verdict = "safe"
	default:
		res.Verdict = "unknown"
	}
	return res
}
