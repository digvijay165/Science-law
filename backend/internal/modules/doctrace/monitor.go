package doctrace

import (
	"context"
	"encoding/json"
	"log/slog"
	"strconv"
	"strings"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"legalease/backend/internal/audit"
	"legalease/backend/internal/models"
	"legalease/backend/internal/platform/imaging"
)

// Thresholds: pHash distance ≤ 10 of 64 bits ≈ same picture resized/recompressed;
// SimHash distance ≤ 8 of 64 bits ≈ mostly the same text.
const (
	maxPHashDistance   = 10
	maxSimHashDistance = 8
)

// Coverage is returned with every DocTrace response so the limits are never hidden.
var Coverage = map[string]string{
	"en": "DocTrace searched only the sources listed here. It cannot see private accounts, WhatsApp or other chats, email, or websites that need a login, and it does not crawl the internet. No match does not mean no copy exists.",
	"hi": "DocTrace ने केवल यहाँ दिए स्रोत खोजे। यह निजी खाते, WhatsApp या अन्य चैट, ईमेल या लॉग-इन वाली वेबसाइटें नहीं देख सकता और पूरे इंटरनेट को नहीं खोजता। मिलान न मिलने का मतलब यह नहीं कि कोई कॉपी नहीं है।",
}

type SourceSearched struct {
	ID         string     `json:"id"`
	Name       string     `json:"name"`
	Kind       string     `json:"kind"`
	Items      int64      `json:"itemsIndexed"`
	LastSynced *time.Time `json:"lastSynced"`
}

type Monitor struct {
	DB    *gorm.DB
	Index *Indexer
	Audit *audit.Logger
	Log   *slog.Logger
}

// Run compares one monitored document against every indexed item of every enabled source.
func (m *Monitor) Run(ctx context.Context, mon *models.DocTraceMonitor) (*models.DocTraceRun, []models.DocTraceMatch, error) {
	run := &models.DocTraceRun{ID: models.NewID(), MonitorID: mon.ID, StartedAt: time.Now().UTC(), Status: "running", SourcesSearched: "[]"}
	if err := m.DB.Create(run).Error; err != nil {
		return nil, nil, err
	}
	finish := func(status, errText string) {
		now := time.Now().UTC()
		run.FinishedAt, run.Status, run.Error = &now, status, errText
		m.DB.Model(run).Updates(map[string]any{"finished_at": now, "status": status, "error": errText,
			"items_checked": run.ItemsChecked, "matches_found": run.MatchesFound, "sources_searched": run.SourcesSearched})
	}

	var doc models.Document
	if err := m.DB.First(&doc, "id = ?", mon.DocumentID).Error; err != nil {
		finish("error", "document not found")
		return run, nil, nil
	}
	var sources []models.DocTraceSource
	m.DB.Where("enabled = ?", true).Find(&sources)
	searched := make([]SourceSearched, 0, len(sources))
	ids := make([]string, 0, len(sources))
	for _, s := range sources {
		var n int64
		m.DB.Model(&models.DocTraceItem{}).Where("source_id = ?", s.ID).Count(&n)
		searched = append(searched, SourceSearched{ID: s.ID, Name: s.Name, Kind: s.Kind, Items: n, LastSynced: s.LastSynced})
		ids = append(ids, s.ID)
	}
	sj, _ := json.Marshal(searched)
	run.SourcesSearched = string(sj)

	var docP, docS uint64
	hasP, hasS := false, false
	if doc.PHash != nil {
		docP, _ = imaging.ParseHash(*doc.PHash)
		hasP = true
	}
	if doc.SimHash != nil {
		docS, _ = imaging.ParseHash(*doc.SimHash)
		hasS = true
	}

	var matches []models.DocTraceMatch
	const batch = 500
	for offset := 0; len(ids) > 0; offset += batch {
		var items []models.DocTraceItem
		if err := m.DB.Where("source_id IN ?", ids).Order("id").Limit(batch).Offset(offset).Find(&items).Error; err != nil {
			finish("error", err.Error())
			return run, nil, err
		}
		if len(items) == 0 {
			break
		}
		for _, it := range items {
			run.ItemsChecked++
			if typ, score, ok := compare(doc.SHA256, docP, hasP, docS, hasS, &it); ok {
				matches = append(matches, models.DocTraceMatch{ID: models.NewID(), RunID: run.ID, MonitorID: mon.ID,
					ItemID: it.ID, MatchType: typ, Score: score, CreatedAt: time.Now().UTC()})
			}
		}
		if ctx.Err() != nil {
			finish("error", "cancelled")
			return run, nil, ctx.Err()
		}
	}

	var fresh []models.DocTraceMatch
	for i := range matches {
		res := m.DB.Clauses(clause.OnConflict{DoNothing: true}).Create(&matches[i])
		if res.Error == nil && res.RowsAffected > 0 {
			fresh = append(fresh, matches[i])
		}
	}
	run.MatchesFound = len(matches)
	finish("done", "")

	if len(fresh) > 0 {
		// Privacy-safe alert: no file name, no content, no excerpt — just what to open in the app.
		label := mon.Label
		if label == "" {
			label = "a monitored " + strings.ReplaceAll(doc.Category, "_", " ") + " document"
		}
		m.DB.Create(&models.Alert{ID: models.NewID(), UserID: mon.UserID, Kind: "doctrace_match",
			Title: "Possible copy found", Body: "DocTrace found " + plural(len(fresh), "possible match", "possible matches") + " for " + label + ". Open DocTrace to review it.",
			RefType: "doctrace_run", RefID: run.ID, CreatedAt: time.Now().UTC()})
	}
	return run, matches, nil
}

// compare returns the strongest match type between a document and an indexed item.
func compare(docSHA string, docP uint64, hasP bool, docS uint64, hasS bool, it *models.DocTraceItem) (string, float64, bool) {
	if it.SHA256 != nil && *it.SHA256 == docSHA {
		return "exact", 1, true
	}
	if hasP && it.PHash != nil {
		if p, err := imaging.ParseHash(*it.PHash); err == nil && imaging.Hamming(docP, p) <= maxPHashDistance {
			return "perceptual", imaging.Similarity(docP, p), true
		}
	}
	if hasS && it.SimHash != nil {
		if s, err := imaging.ParseHash(*it.SimHash); err == nil && imaging.Hamming(docS, s) <= maxSimHashDistance {
			return "text", imaging.Similarity(docS, s), true
		}
	}
	return "", 0, false
}

// Schedule syncs all sources and runs all active monitors every interval until ctx ends.
func (m *Monitor) Schedule(ctx context.Context, every time.Duration) {
	t := time.NewTicker(every)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			m.RunAll(ctx)
		}
	}
}

func (m *Monitor) RunAll(ctx context.Context) {
	var sources []models.DocTraceSource
	m.DB.Where("enabled = ?", true).Find(&sources)
	for i := range sources {
		if n, err := m.Index.Sync(ctx, &sources[i]); err != nil {
			m.Log.Warn("doctrace source sync failed", "source", sources[i].Name, "err", err)
		} else {
			m.Log.Info("doctrace source synced", "source", sources[i].Name, "items", n)
		}
	}
	var mons []models.DocTraceMonitor
	m.DB.Where("is_active = ?", true).Find(&mons)
	for i := range mons {
		if _, _, err := m.Run(ctx, &mons[i]); err != nil {
			m.Log.Warn("doctrace run failed", "monitor", mons[i].ID, "err", err)
		}
	}
}

func plural(n int, one, many string) string {
	if n == 1 {
		return "1 " + one
	}
	return itoa(n) + " " + many
}

func itoa(n int) string { return strconv.Itoa(n) }
