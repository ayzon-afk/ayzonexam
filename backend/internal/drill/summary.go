package drill

import (
	"context"
	"math"
	"slices"
	"time"

	"github.com/jackc/pgx/v5"
)

// Window — за сколько дней сравниваются ошибки: последние 14 дней против 14 дней до них.
const Window = 14

// TopicStat — тема ошибок ученика. Change — на сколько процентов изменилось число ошибок на одну проверку
// за последние две недели против двух недель до них (−40 — стало на 40% меньше); nil — сравнивать не с чем.
type TopicStat struct {
	Topic   string `json:"topic"`
	Active  int    `json:"active"`  // ещё повторяются
	Learned int    `json:"learned"` // выучены
	Recent  int    `json:"recent"`  // ошибок в разборах за последние две недели
	Before  int    `json:"before"`  // за две недели до них
	Change  *int   `json:"change"`
}

type Summary struct {
	Today   DayView     `json:"today"`
	Learned int         `json:"learned"`
	Topics  []TopicStat `json:"topics"`
}

func (s *Store) Summary(ctx context.Context, userID int64, now time.Time) (Summary, error) {
	var sum Summary
	if err := s.Sync(ctx, userID); err != nil {
		return sum, err
	}
	var err error
	if sum.Today, err = s.load(ctx, userID, Day(now)); err != nil {
		return sum, err
	}
	recentFrom, beforeFrom := now.AddDate(0, 0, -Window), now.AddDate(0, 0, -2*Window)
	rows, err := s.pool.Query(ctx, `SELECT topic,
			count(*) FILTER (WHERE learned_on IS NULL),
			count(*) FILTER (WHERE learned_on IS NOT NULL),
			count(*) FILTER (WHERE source <> 'bank' AND created_at >= $2),
			count(*) FILTER (WHERE source <> 'bank' AND created_at >= $3 AND created_at < $2)
		FROM drill_items WHERE user_id = $1 GROUP BY topic`, userID, recentFrom, beforeFrom)
	if err != nil {
		return sum, err
	}
	topics, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (TopicStat, error) {
		var t TopicStat
		return t, r.Scan(&t.Topic, &t.Active, &t.Learned, &t.Recent, &t.Before)
	})
	if err != nil {
		return sum, err
	}
	// Число проверок в каждом окне: ошибок меньше, потому что писал меньше, — это не успех.
	var rc, bc int
	if err := s.pool.QueryRow(ctx, `SELECT count(*) FILTER (WHERE finished_at >= $2), count(*) FILTER (WHERE finished_at < $2)
		FROM (SELECT finished_at FROM writing_checks WHERE user_id = $1 AND status = 'done' AND finished_at >= $3
		      UNION ALL
		      SELECT finished_at FROM speaking_checks WHERE user_id = $1 AND status = 'done' AND finished_at >= $3) c`,
		userID, recentFrom, beforeFrom).Scan(&rc, &bc); err != nil {
		return sum, err
	}
	for i := range topics {
		t := &topics[i]
		sum.Learned += t.Learned
		t.Change = change(t.Recent, rc, t.Before, bc)
	}
	slices.SortStableFunc(topics, func(a, b TopicStat) int {
		if a.Active != b.Active {
			return b.Active - a.Active
		}
		return slices.Index(Topics, a.Topic) - slices.Index(Topics, b.Topic)
	})
	sum.Topics = topics
	return sum, nil
}

// change — изменение ошибок на одну проверку в процентах; nil, если в одном из окон не было проверок или
// раньше не было ошибок этой темы.
func change(recent, recentChecks, before, beforeChecks int) *int {
	if recentChecks == 0 || beforeChecks == 0 || before == 0 {
		return nil
	}
	was := float64(before) / float64(beforeChecks)
	is := float64(recent) / float64(recentChecks)
	pct := int(math.Round((is - was) / was * 100))
	return &pct
}
