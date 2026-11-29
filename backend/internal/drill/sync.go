package drill

import (
	"context"
	"encoding/json"
	"errors"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Store struct{ pool *pgxpool.Pool }

func NewStore(pool *pgxpool.Pool) *Store { return &Store{pool: pool} }

// maxPhrase — длиннее ошибка не переносится: на телефоне такое не исправить, это уже абзац.
const maxPhrase = 220

type mistake struct {
	Quote     string `json:"quote"`
	Fix       string `json:"fix"`
	Why       string `json:"why"`
	Criterion string `json:"criterion"`
}

// Sync переносит в тренажёр ошибки из законченных проверок Writing и Speaking ученика. Разборы не меняются:
// ошибки читаются из feedback->'mistakes', куда их уже кладут очереди проверок.
func (s *Store) Sync(ctx context.Context, userID int64) error {
	var wID, sID int64
	err := s.pool.QueryRow(ctx, `SELECT writing_id, speaking_id FROM drill_sync WHERE user_id = $1`, userID).Scan(&wID, &sID)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return err
	}
	nw, err := s.syncTable(ctx, userID, "writing", wID)
	if err != nil {
		return err
	}
	ns, err := s.syncTable(ctx, userID, "speaking", sID)
	if err != nil {
		return err
	}
	if nw == wID && ns == sID {
		return nil
	}
	_, err = s.pool.Exec(ctx, `INSERT INTO drill_sync (user_id, writing_id, speaking_id) VALUES ($1, $2, $3)
		ON CONFLICT (user_id) DO UPDATE SET writing_id = $2, speaking_id = $3`, userID, nw, ns)
	return err
}

// syncTable переносит ошибки проверок с id больше after и отдаёт новую отметку. Отметка не уходит дальше
// проверки, которая ещё в очереди: она закончится позже, и её ошибки не потеряются. Уже перенесённые не
// задваиваются (уникальный индекс drill_items_check).
func (s *Store) syncTable(ctx context.Context, userID int64, source string, after int64) (int64, error) {
	table := "writing_checks"
	if source == "speaking" {
		table = "speaking_checks"
	}
	var pending *int64
	if err := s.pool.QueryRow(ctx, `SELECT min(id) FROM `+table+` WHERE user_id = $1 AND id > $2 AND status IN ('queued', 'processing')`,
		userID, after).Scan(&pending); err != nil {
		return after, err
	}
	rows, err := s.pool.Query(ctx, `SELECT id, finished_at, COALESCE(feedback->'mistakes', '[]') FROM `+table+`
		WHERE user_id = $1 AND id > $2 AND status = 'done' AND finished_at IS NOT NULL ORDER BY id LIMIT 200`, userID, after)
	if err != nil {
		return after, err
	}
	type done struct {
		id  int64
		at  time.Time
		raw []byte
	}
	list, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (done, error) {
		var d done
		return d, r.Scan(&d.id, &d.at, &d.raw)
	})
	if err != nil {
		return after, err
	}
	mark := after
	b := &pgx.Batch{}
	for _, d := range list {
		var ms []mistake
		_ = json.Unmarshal(d.raw, &ms)
		for n, m := range ms {
			if !drillable(m) {
				continue
			}
			b.Queue(`INSERT INTO drill_items (user_id, source, check_id, n, quote, fix, why, topic, due_on, created_at)
				VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10) ON CONFLICT DO NOTHING`,
				userID, source, d.id, n, m.Quote, m.Fix, m.Why, Classify(m.Quote, m.Fix), Day(d.at).AddDate(0, 0, 1), d.at)
		}
		if pending == nil || d.id < *pending {
			mark = d.id
		}
	}
	if b.Len() > 0 {
		if err := s.pool.SendBatch(ctx, b).Close(); err != nil {
			return after, err
		}
	}
	return mark, nil
}

// drillable: из ошибки можно сделать задание — фразы различаются словами и не слишком длинные. Ошибки
// произношения (PR в Speaking) в тексте не потренировать.
func drillable(m mistake) bool {
	if m.Criterion == "PR" || m.Criterion == "pr" {
		return false
	}
	if utf8.RuneCountInString(m.Quote) > maxPhrase || utf8.RuneCountInString(m.Fix) > maxPhrase {
		return false
	}
	return Classify(m.Quote, m.Fix) != ""
}
