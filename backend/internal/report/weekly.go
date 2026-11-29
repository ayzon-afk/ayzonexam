// Package report — недельный отчёт ученику (DECISIONS 2026-11-29): сколько дней занимался, сколько заданий
// тренажёра, как изменились баллы по критериям Writing и Speaking, какая тема ошибок стала лучше, сколько
// новых фраз выучено. Только чтение из базы, без AI.
package report

import (
	"context"
	"math"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"ayzonexam/internal/drill"
)

// Crit — критерий: средний балл за прошлые 4 недели и за эту.
type Crit struct {
	Name string
	Was  float64
	Now  float64
}

type Weekly struct {
	Days     int // дней с занятиями из 7
	Tasks    int // заданий тренажёра
	Right    int
	Writing  []Crit // только критерии, по которым есть баллы и на этой неделе, и раньше
	Speaking []Crit
	Topic    string // тема ошибок, которая стала лучше всего; "" — не с чем сравнить
	Change   int    // её изменение в процентах (отрицательное)
	Words    int    // фраз «Как говорят американцы» выучено за неделю
}

// Empty — за неделю не было ни одного занятия: отчёт не нужен.
func (w Weekly) Empty() bool { return w.Days == 0 }

type Store struct{ pool *pgxpool.Pool }

func NewStore(pool *pgxpool.Pool) *Store { return &Store{pool: pool} }

// Week — отчёт за 7 дней по сегодня включительно (по Ташкенту).
func (s *Store) Week(ctx context.Context, userID int64, now time.Time) (Weekly, error) {
	var w Weekly
	today := drill.Day(now)
	from := today.AddDate(0, 0, -6)    // первый день недели (дата)
	since := from.Add(-5 * time.Hour)  // его полночь по Ташкенту — для меток времени
	before := since.AddDate(0, 0, -28) // 4 недели до неё — с чем сравнивать
	err := s.pool.QueryRow(ctx, `SELECT count(DISTINCT d) FROM (
			SELECT day AS d FROM drill_tasks WHERE user_id = $1 AND day >= $2 AND given IS NOT NULL
			UNION SELECT ((created_at AT TIME ZONE 'UTC') + interval '5 hours')::date FROM writing_checks WHERE user_id = $1 AND created_at >= $3
			UNION SELECT ((created_at AT TIME ZONE 'UTC') + interval '5 hours')::date FROM speaking_checks WHERE user_id = $1 AND created_at >= $3
			UNION SELECT ((started_at AT TIME ZONE 'UTC') + interval '5 hours')::date FROM attempts WHERE user_id = $1 AND started_at >= $3
		) x`, userID, from, since).Scan(&w.Days)
	if err != nil {
		return w, err
	}
	if err := s.pool.QueryRow(ctx, `SELECT count(given), count(*) FILTER (WHERE correct) FROM drill_tasks
		WHERE user_id = $1 AND day >= $2`, userID, from).Scan(&w.Tasks, &w.Right); err != nil {
		return w, err
	}
	if w.Writing, err = s.crits(ctx, "writing_checks", []string{"ta", "cc", "lr", "gra"}, userID, since, before); err != nil {
		return w, err
	}
	if w.Speaking, err = s.crits(ctx, "speaking_checks", []string{"fc", "lr", "gra", "pr"}, userID, since, before); err != nil {
		return w, err
	}
	if err := s.pool.QueryRow(ctx, `SELECT count(*) FROM slang_progress WHERE user_id = $1 AND learned_on >= $2`, userID, from).Scan(&w.Words); err != nil {
		return w, err
	}
	sum, err := drill.NewStore(s.pool).Summary(ctx, userID, now)
	if err != nil {
		return w, err
	}
	for _, t := range sum.Topics {
		if t.Change != nil && *t.Change < w.Change {
			w.Topic, w.Change = t.Topic, *t.Change
		}
	}
	return w, nil
}

// crits — средние баллы по критериям законченных проверок за неделю и за 4 недели до неё.
func (s *Store) crits(ctx context.Context, table string, names []string, userID int64, since, before time.Time) ([]Crit, error) {
	var out []Crit
	for _, n := range names {
		var was, now *float64
		err := s.pool.QueryRow(ctx, `SELECT avg(`+n+`) FILTER (WHERE finished_at < $2)::float8, avg(`+n+`) FILTER (WHERE finished_at >= $2)::float8
			FROM `+table+` WHERE user_id = $1 AND status = 'done' AND finished_at >= $3 AND `+n+` IS NOT NULL`, userID, since, before).Scan(&was, &now)
		if err != nil {
			return nil, err
		}
		if was != nil && now != nil {
			out = append(out, Crit{Name: n, Was: half(*was), Now: half(*now)})
		}
	}
	return out, nil
}

// half — до половины балла, как баллы IELTS.
func half(x float64) float64 { return math.Round(x*2) / 2 }
