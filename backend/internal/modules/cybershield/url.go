package cybershield

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/netip"
	"net/url"
	"os"
	"strings"
	"time"
	"unicode"

	"golang.org/x/net/idna"
	"golang.org/x/net/publicsuffix"

	"legalease/backend/internal/security"
)

// Reason explains one signal in both languages. Weight adds to the 0–100 risk score.
type Reason struct {
	Code   string `json:"code"`
	En     string `json:"en"`
	Hi     string `json:"hi"`
	Weight int    `json:"weight"`
}

type URLResult struct {
	Input         string   `json:"input"`
	Normalized    string   `json:"normalized"`
	Host          string   `json:"host"`
	RegisteredDom string   `json:"registeredDomain"`
	Official      bool     `json:"officialGovernmentDomain"`
	LookalikeOf   string   `json:"lookalikeOf,omitempty"`
	Score         int      `json:"score"`
	Verdict       string   `json:"verdict"` // safe | suspicious | dangerous | unknown
	Reasons       []Reason `json:"reasons"`
	DomainAgeDays *int     `json:"domainAgeDays,omitempty"`
	SafeBrowsing  string   `json:"safeBrowsing"` // not_checked | clean | listed | error
	Fetched       bool     `json:"fetched"`      // always false: we never open the link
}

// Allowlist holds official government domains. Suffix rules (gov.in, nic.in) cover most of them;
// explicit entries cover official sites outside those zones (e.g. uidai.gov.in is already covered,
// but some state services use other domains).
type Allowlist struct {
	suffixes []string
	exact    map[string]bool
}

var defaultSuffixes = []string{"gov.in", "nic.in", "gov", "mil.in"}

// LoadAllowlist reads one domain per line (# comments allowed). Lines starting with "." are suffixes.
func LoadAllowlist(path string) (*Allowlist, error) {
	a := &Allowlist{suffixes: append([]string(nil), defaultSuffixes...), exact: map[string]bool{}}
	if path == "" {
		return a, nil
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.ToLower(strings.TrimSpace(sc.Text()))
		if i := strings.IndexByte(line, '#'); i >= 0 {
			line = strings.TrimSpace(line[:i])
		}
		if line == "" {
			continue
		}
		if strings.HasPrefix(line, ".") {
			a.suffixes = append(a.suffixes, strings.TrimPrefix(line, "."))
		} else {
			a.exact[line] = true
		}
	}
	return a, sc.Err()
}

// IsOfficial reports whether host is an allow-listed government domain (or a subdomain of one).
func (a *Allowlist) IsOfficial(host string) bool {
	host = strings.TrimSuffix(strings.ToLower(host), ".")
	for d := range a.exact {
		if host == d || strings.HasSuffix(host, "."+d) {
			return true
		}
	}
	for _, s := range a.suffixes {
		if host == s || strings.HasSuffix(host, "."+s) {
			return true
		}
	}
	return false
}

// Known official brand labels that scammers imitate (label before the TLD, e.g. "uidai", "incometax").
var protectedLabels = []string{
	"uidai", "incometax", "epfindia", "rajasthan", "sso", "emitra", "jansoochna", "onlinesbi", "sbi",
	"npci", "bhimupi", "rbi", "digilocker", "passportindia", "parivahan", "cybercrime", "mygov", "pmkisan",
	"bescom", "jvvnl", "avvnl", "jdvvnl", "irctc", "indiapost", "pfms", "scholarships", "umang", "nsdl", "utiitsl",
}

var riskyTLDs = map[string]bool{"xyz": true, "top": true, "click": true, "link": true, "live": true, "online": true,
	"site": true, "icu": true, "buzz": true, "rest": true, "monster": true, "cyou": true, "sbs": true, "cfd": true,
	"zip": true, "mov": true, "tk": true, "ml": true, "ga": true, "cf": true, "gq": true, "shop": true, "info": true}

var shorteners = map[string]bool{"bit.ly": true, "tinyurl.com": true, "t.co": true, "goo.gl": true, "is.gd": true,
	"cutt.ly": true, "rb.gy": true, "ow.ly": true, "shorturl.at": true, "s.id": true, "t.ly": true, "rebrand.ly": true}

var lureWords = []string{"kyc", "verify", "update", "login", "signin", "secure", "account", "refund", "reward",
	"bonus", "prize", "lottery", "blocked", "suspend", "aadhaar", "pan", "otp", "bank", "upi", "electricity", "bill",
	"challan", "parcel", "customs", "loan", "job", "task", "invest"}

// URLAnalyzer inspects a URL string. It NEVER requests the URL itself (no SSRF, no drive-by risk).
// Optional network lookups only go to fixed, trusted hosts: rdap.org and Google Safe Browsing.
type URLAnalyzer struct {
	Allow           *Allowlist
	SafeBrowsingKey string
	RDAP            bool
	client          *http.Client
}

func NewURLAnalyzer(allow *Allowlist, sbKey string, rdap bool) *URLAnalyzer {
	return &URLAnalyzer{Allow: allow, SafeBrowsingKey: sbKey, RDAP: rdap,
		client: security.NewSafeHTTPClient(security.SafeClientOptions{Timeout: 6 * time.Second, MaxRedirects: 3,
			AllowedHosts: []string{"rdap.org", "safebrowsing.googleapis.com", "rdap.verisign.com", "rdap.publicinterestregistry.org",
				"rdap.registry.in", "rdap.nic.in", "rdap.identitydigital.services", "rdap.centralnic.com"}})}
}

func (a *URLAnalyzer) Analyze(ctx context.Context, raw string) URLResult {
	res := URLResult{Input: raw, SafeBrowsing: "not_checked"}
	add := func(code string, w int, en, hi string) {
		res.Reasons = append(res.Reasons, Reason{Code: code, Weight: w, En: en, Hi: hi})
		res.Score += w
	}
	s := strings.TrimSpace(raw)
	if !strings.Contains(s, "://") {
		s = "http://" + s
	}
	u, err := url.Parse(s)
	if err != nil || u.Hostname() == "" {
		res.Verdict = "unknown"
		add("unparseable", 0, "This does not look like a valid web address.", "यह सही वेब पता नहीं लगता।")
		return res
	}
	host := strings.TrimSuffix(strings.ToLower(u.Hostname()), ".")
	res.Normalized = u.Scheme + "://" + host + u.EscapedPath()
	res.Host = host

	if u.Scheme != "https" && u.Scheme != "http" {
		add("odd_scheme", 30, "Uses an unusual link type ("+u.Scheme+").", "असामान्य लिंक प्रकार ("+u.Scheme+")।")
	}
	if u.User != nil {
		add("userinfo", 35, "Contains '@' before the site name, a trick to hide the real website.", "साइट नाम से पहले '@' है, असली वेबसाइट छिपाने की चाल।")
	}
	if ip, err := netip.ParseAddr(host); err == nil {
		add("ip_host", 35, "Uses a raw IP address instead of a website name.", "वेबसाइट नाम की जगह सीधा IP पता है।")
		if !security.IsPublicIP(ip) {
			add("private_ip", 10, "Points to a private or local network address.", "निजी/लोकल नेटवर्क पते पर ले जाता है।")
		}
	}

	ascii, uni := host, host
	if strings.Contains(host, "xn--") {
		uni, _ = idna.ToUnicode(host)
	} else if hasNonASCII(host) {
		ascii, _ = idna.ToASCII(host)
	}
	if ascii != uni {
		add("punycode", 30, "Uses look-alike international characters in the name ("+uni+").", "नाम में मिलते-जुलते विदेशी अक्षर हैं ("+uni+")।")
	}

	reg, err := publicsuffix.EffectiveTLDPlusOne(ascii)
	if err != nil {
		reg = ascii
	}
	res.RegisteredDom = reg
	res.Official = a.Allow.IsOfficial(ascii)
	if res.Official {
		add("official", -40, "This is an official government domain.", "यह आधिकारिक सरकारी डोमेन है।")
	}

	tld := ascii[strings.LastIndexByte(ascii, '.')+1:]
	if riskyTLDs[tld] {
		add("risky_tld", 15, "Ends in ."+tld+", a cheap domain ending often used in scams.", "."+tld+" पर खत्म होता है, जो अक्सर ठगी में इस्तेमाल होता है।")
	}
	if shorteners[reg] {
		add("shortener", 20, "A link shortener hides the real destination.", "शॉर्ट लिंक असली पता छिपाता है।")
	}
	if n := strings.Count(ascii, "."); n >= 4 {
		add("deep_subdomains", 10, "Has many sub-parts in its name.", "नाम में बहुत सारे हिस्से हैं।")
	}
	if strings.Count(reg, "-") >= 2 {
		add("hyphens", 10, "Website name has several hyphens.", "वेबसाइट नाम में कई हाइफ़न हैं।")
	}

	if !res.Official {
		label := strings.TrimSuffix(reg, "."+tldOf(reg))
		lower := strings.ToLower(ascii + u.Path)
		for _, p := range protectedLabels {
			switch {
			case label == p:
				// e.g. "uidai.com": an official brand name on a non-government domain
				res.LookalikeOf = p
				add("brand_wrong_tld", 40, "Uses the name '"+p+"' but is not on an official government domain.", "'"+p+"' नाम है पर सरकारी डोमेन नहीं है।")
			case strings.Contains(lower, p) && len(p) >= 4:
				res.LookalikeOf = p
				add("brand_in_name", 20, "Mentions '"+p+"' but the real site owner is "+reg+".", "'"+p+"' लिखा है पर असली साइट "+reg+" है।")
			case len(label) >= 4 && levenshtein(label, p) == 1 && len(p) >= 5:
				res.LookalikeOf = p
				add("typosquat", 40, "Name is one letter different from '"+p+"'.", "नाम '"+p+"' से सिर्फ एक अक्षर अलग है।")
			default:
				continue
			}
			break
		}
		lure := 0
		for _, w := range lureWords {
			if strings.Contains(lower, w) {
				lure++
			}
		}
		if lure >= 2 {
			add("lure_words", 10*min(lure, 3), "Contains bait words like KYC, verify, refund or reward.", "KYC, verify, refund, reward जैसे लालच वाले शब्द हैं।")
		}
		if u.Scheme == "http" {
			add("no_https", 5, "Not using a secure (https) connection.", "सुरक्षित (https) कनेक्शन नहीं है।")
		}
	}

	if a.RDAP && !res.Official && res.RegisteredDom != "" {
		if days, err := a.domainAge(ctx, res.RegisteredDom); err == nil {
			res.DomainAgeDays = &days
			if days < 30 {
				add("new_domain", 25, fmt.Sprintf("Website was registered only %d days ago.", days), fmt.Sprintf("वेबसाइट सिर्फ %d दिन पहले बनी है।", days))
			}
		}
	}
	if a.SafeBrowsingKey != "" {
		listed, err := a.safeBrowsing(ctx, res.Normalized)
		switch {
		case err != nil:
			res.SafeBrowsing = "error"
		case listed:
			res.SafeBrowsing = "listed"
			add("safe_browsing", 60, "Google Safe Browsing lists this link as dangerous.", "Google Safe Browsing ने इस लिंक को खतरनाक बताया है।")
		default:
			res.SafeBrowsing = "clean"
		}
	}

	res.Score = max(0, min(100, res.Score))
	switch {
	case res.Official && res.Score <= 10:
		res.Verdict = "safe"
	case res.Score >= 60:
		res.Verdict = "dangerous"
	case res.Score >= 25:
		res.Verdict = "suspicious"
	default:
		res.Verdict = "unknown" // no red flags found, but we cannot vouch for an unknown site
	}
	return res
}

func (a *URLAnalyzer) domainAge(ctx context.Context, domain string) (int, error) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, "https://rdap.org/domain/"+url.PathEscape(domain), nil)
	req.Header.Set("Accept", "application/rdap+json")
	resp, err := a.client.Do(req)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return 0, fmt.Errorf("rdap status %d", resp.StatusCode)
	}
	var body struct {
		Events []struct {
			Action string `json:"eventAction"`
			Date   string `json:"eventDate"`
		} `json:"events"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&body); err != nil {
		return 0, err
	}
	for _, e := range body.Events {
		if e.Action == "registration" {
			t, err := time.Parse(time.RFC3339, e.Date)
			if err != nil {
				return 0, err
			}
			return int(time.Since(t).Hours() / 24), nil
		}
	}
	return 0, fmt.Errorf("no registration date")
}

// safeBrowsing uses the Lookup API v4 (needs SAFE_BROWSING_API_KEY; free for non-commercial use).
func (a *URLAnalyzer) safeBrowsing(ctx context.Context, target string) (bool, error) {
	payload := map[string]any{
		"client": map[string]string{"clientId": "legalease-ai", "clientVersion": "0.1"},
		"threatInfo": map[string]any{
			"threatTypes":      []string{"MALWARE", "SOCIAL_ENGINEERING", "UNWANTED_SOFTWARE", "POTENTIALLY_HARMFUL_APPLICATION"},
			"platformTypes":    []string{"ANY_PLATFORM"},
			"threatEntryTypes": []string{"URL"},
			"threatEntries":    []map[string]string{{"url": target}},
		},
	}
	b, _ := json.Marshal(payload)
	req, _ := http.NewRequestWithContext(ctx, http.MethodPost, "https://safebrowsing.googleapis.com/v4/threatMatches:find", strings.NewReader(string(b)))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-goog-api-key", a.SafeBrowsingKey)
	resp, err := a.client.Do(req)
	if err != nil {
		return false, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return false, fmt.Errorf("safe browsing status %d", resp.StatusCode)
	}
	var out struct {
		Matches []any `json:"matches"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&out); err != nil {
		return false, err
	}
	return len(out.Matches) > 0, nil
}

func tldOf(d string) string {
	if s, _ := publicsuffix.PublicSuffix(d); s != "" {
		return s
	}
	return d[strings.LastIndexByte(d, '.')+1:]
}

func hasNonASCII(s string) bool {
	for _, r := range s {
		if r > unicode.MaxASCII {
			return true
		}
	}
	return false
}

func levenshtein(a, b string) int {
	ra, rb := []rune(a), []rune(b)
	prev := make([]int, len(rb)+1)
	for j := range prev {
		prev[j] = j
	}
	for i := 1; i <= len(ra); i++ {
		cur := make([]int, len(rb)+1)
		cur[0] = i
		for j := 1; j <= len(rb); j++ {
			cost := 1
			if ra[i-1] == rb[j-1] {
				cost = 0
			}
			cur[j] = min(prev[j]+1, cur[j-1]+1, prev[j-1]+cost)
		}
		prev = cur
	}
	return prev[len(rb)]
}
