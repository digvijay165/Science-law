// Package doctrace monitors a FIXED set of registered sources for copies of a user's documents.
//
// What it does NOT do: crawl or scrape the open web, search private accounts, WhatsApp, email,
// or any site that needs a login. Every run records exactly which sources were searched, and the
// API always returns a coverage statement saying so.
//
// Supported, permitted source types:
//   - local_folder: files the operator legitimately holds (e.g. public notices downloaded under
//     their licence, or files a partner organisation shares with permission).
//   - rss: a public RSS/Atom feed whose robots.txt allows fetching; only the feed itself is read
//     (titles, links, descriptions), never the linked pages.
package doctrace

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"legalease/backend/internal/models"
	"legalease/backend/internal/platform/imaging"
	"legalease/backend/internal/platform/ocr"
	"legalease/backend/internal/platform/pii"
	"legalease/backend/internal/platform/textsim"
	"legalease/backend/internal/security"
)

const userAgent = "LegalEaseAI-DocTrace/0.1 (+contact: project maintainers)"

type Indexer struct {
	DB       *gorm.DB
	OCR      ocr.Engine
	MaxBytes int64
}

// Sync refreshes the items of one source.
func (ix *Indexer) Sync(ctx context.Context, src *models.DocTraceSource) (int, error) {
	var n int
	var err error
	switch src.Kind {
	case "local_folder":
		n, err = ix.syncFolder(ctx, src)
	case "rss":
		n, err = ix.syncRSS(ctx, src)
	default:
		return 0, fmt.Errorf("unsupported source kind %q", src.Kind)
	}
	if err == nil {
		now := time.Now().UTC()
		ix.DB.Model(src).Update("last_synced", now)
	}
	return n, err
}

func (ix *Indexer) syncFolder(ctx context.Context, src *models.DocTraceSource) (int, error) {
	root := filepath.Clean(src.Location)
	info, err := os.Stat(root)
	if err != nil || !info.IsDir() {
		return 0, fmt.Errorf("folder %q is not readable", root)
	}
	count := 0
	err = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil || ctx.Err() != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		if d.Type()&fs.ModeSymlink != 0 { // do not follow links out of the folder
			return nil
		}
		fi, err := d.Info()
		if err != nil || fi.Size() == 0 || fi.Size() > ix.MaxBytes {
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return nil
		}
		item := ix.fingerprint(ctx, data)
		if item == nil {
			return nil
		}
		rel, _ := filepath.Rel(root, path)
		item.ID, item.SourceID, item.ExternalRef, item.Title, item.FetchedAt = models.NewID(), src.ID, filepath.ToSlash(rel), filepath.Base(path), time.Now().UTC()
		ix.upsert(item)
		count++
		return nil
	})
	return count, err
}

// fingerprint computes sha256, pHash (images) and SimHash + masked excerpt (via OCR) for a file.
func (ix *Indexer) fingerprint(ctx context.Context, data []byte) *models.DocTraceItem {
	sum := sha256.Sum256(data)
	sha := hex.EncodeToString(sum[:])
	item := &models.DocTraceItem{SHA256: &sha}
	isPDF := strings.HasPrefix(string(data[:min(5, len(data))]), "%PDF-")
	mime := "application/pdf"
	if !isPDF {
		img, format, err := imaging.Decode(data)
		if err != nil {
			return nil // not a supported document type
		}
		h := imaging.HashHex(imaging.PHash(img))
		item.PHash = &h
		mime = "image/" + format
	}
	if ix.OCR != nil && ix.OCR.Available() && mime != "image/webp" && mime != "image/gif" {
		if text, err := ix.OCR.Text(ctx, data, mime); err == nil && len(text) > 30 {
			s := imaging.HashHex(textsim.SimHash(text))
			item.SimHash = &s
			masked, _ := pii.Redact(text)
			item.TextExcerpt = truncate(masked, 500)
		}
	}
	return item
}

func (ix *Indexer) upsert(item *models.DocTraceItem) {
	ix.DB.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "source_id"}, {Name: "external_ref"}},
		DoUpdates: clause.AssignmentColumns([]string{"title", "sha256", "phash", "simhash", "text_excerpt", "fetched_at"}),
	}).Create(item)
}

// ───────────── RSS / Atom ─────────────

type rssFeed struct {
	Channel struct {
		Items []struct {
			Title       string `xml:"title"`
			Link        string `xml:"link"`
			Description string `xml:"description"`
		} `xml:"item"`
	} `xml:"channel"`
	Entries []struct {
		Title   string `xml:"title"`
		Summary string `xml:"summary"`
		Content string `xml:"content"`
		Links   []struct {
			Href string `xml:"href,attr"`
		} `xml:"link"`
	} `xml:"entry"`
}

func (ix *Indexer) syncRSS(ctx context.Context, src *models.DocTraceSource) (int, error) {
	u, err := url.Parse(src.Location)
	if err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Hostname() == "" {
		return 0, errors.New("feed URL must be http(s)")
	}
	client := security.NewSafeHTTPClient(security.SafeClientOptions{Timeout: 15 * time.Second, MaxRedirects: 2, AllowedHosts: []string{u.Hostname()}})
	allowed, err := robotsAllows(ctx, client, u)
	if err != nil {
		return 0, fmt.Errorf("robots.txt check failed: %w", err)
	}
	if !allowed {
		return 0, errors.New("robots.txt disallows fetching this feed; source skipped")
	}
	body, err := get(ctx, client, u.String(), 5<<20)
	if err != nil {
		return 0, err
	}
	var feed rssFeed
	if err := xml.Unmarshal(body, &feed); err != nil {
		return 0, fmt.Errorf("not a valid RSS/Atom feed: %w", err)
	}
	type entry struct{ title, link, text string }
	var entries []entry
	for _, it := range feed.Channel.Items {
		entries = append(entries, entry{it.Title, it.Link, it.Title + " " + stripTags(it.Description)})
	}
	for _, e := range feed.Entries {
		link := ""
		if len(e.Links) > 0 {
			link = e.Links[0].Href
		}
		entries = append(entries, entry{e.Title, link, e.Title + " " + stripTags(e.Summary+" "+e.Content)})
	}
	for _, e := range entries {
		if e.link == "" {
			continue
		}
		text := strings.TrimSpace(e.text)
		item := &models.DocTraceItem{ID: models.NewID(), SourceID: src.ID, ExternalRef: truncate(e.link, 500), Title: truncate(e.title, 200), FetchedAt: time.Now().UTC()}
		if len(text) > 30 {
			s := imaging.HashHex(textsim.SimHash(text))
			item.SimHash = &s
		}
		masked, _ := pii.Redact(text)
		item.TextExcerpt = truncate(masked, 500)
		ix.upsert(item)
	}
	return len(entries), nil
}

// robotsAllows implements the common subset of robots.txt: groups for "*" or our agent, Disallow/Allow
// prefixes, longest match wins. A missing robots.txt (404) means allowed.
func robotsAllows(ctx context.Context, client *http.Client, target *url.URL) (bool, error) {
	robotsURL := target.Scheme + "://" + target.Host + "/robots.txt"
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, robotsURL, nil)
	req.Header.Set("User-Agent", userAgent)
	resp, err := client.Do(req)
	if err != nil {
		return false, err
	}
	defer resp.Body.Close()
	if resp.StatusCode == 404 || resp.StatusCode == 410 {
		return true, nil
	}
	if resp.StatusCode >= 400 {
		return false, fmt.Errorf("robots.txt returned %d", resp.StatusCode)
	}
	b, _ := io.ReadAll(io.LimitReader(resp.Body, 512<<10))
	return RobotsAllowsPath(string(b), "LegalEaseAI-DocTrace", target.EscapedPath()), nil
}

// RobotsAllowsPath is exported for unit tests.
func RobotsAllowsPath(robots, agent, path string) bool {
	if path == "" {
		path = "/"
	}
	agent = strings.ToLower(agent)
	type rule struct {
		allow  bool
		prefix string
	}
	var groupAgents []string
	var current, mine, star []rule
	inRules := false
	flush := func() {
		for _, a := range groupAgents {
			switch {
			case a == "*":
				star = append(star, current...)
			case strings.Contains(agent, a):
				mine = append(mine, current...)
			}
		}
	}
	for _, line := range strings.Split(robots, "\n") {
		if i := strings.IndexByte(line, '#'); i >= 0 {
			line = line[:i]
		}
		k, v, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}
		k, v = strings.ToLower(strings.TrimSpace(k)), strings.TrimSpace(v)
		switch k {
		case "user-agent":
			if inRules {
				flush()
				groupAgents, current, inRules = nil, nil, false
			}
			groupAgents = append(groupAgents, strings.ToLower(v))
		case "disallow", "allow":
			inRules = true
			if v != "" {
				current = append(current, rule{allow: k == "allow", prefix: v})
			}
		}
	}
	flush()
	rules := star
	if len(mine) > 0 {
		rules = mine
	}
	best, allowed := -1, true
	for _, r := range rules {
		p := strings.TrimSuffix(r.prefix, "*")
		if strings.HasPrefix(path, p) && len(p) > best {
			best, allowed = len(p), r.allow
		}
	}
	return allowed
}

func get(ctx context.Context, client *http.Client, u string, limit int64) ([]byte, error) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	req.Header.Set("User-Agent", userAgent)
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	return io.ReadAll(io.LimitReader(resp.Body, limit))
}

func stripTags(s string) string {
	var b strings.Builder
	in := false
	for _, r := range s {
		switch {
		case r == '<':
			in = true
		case r == '>':
			in = false
			b.WriteRune(' ')
		case !in:
			b.WriteRune(r)
		}
	}
	return b.String()
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	for n > 0 && (s[n]&0xC0) == 0x80 { // do not cut a UTF-8 character in half
		n--
	}
	return s[:n]
}
