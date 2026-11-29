package drill

import (
	"context"
	"encoding/json"
	"time"

	"github.com/jackc/pgx/v5"
)

// View — задание дня для ученика. Ответ и пояснение — только после его ответа.
type View struct {
	Pos    int    `json:"pos"`
	Source string `json:"source"` // writing, speaking — его ошибка; bank — упражнение по слабой теме
	Topic  string `json:"topic"`
	Task
	Given   *string `json:"given"`
	Correct *bool   `json:"correct"`
	Right   *string `json:"answer"`
	Why     *string `json:"why"`
}

// DayView — задания дня и сколько из них сделано и сделано верно.
type DayView struct {
	Day   string `json:"day"`
	Total int    `json:"total"`
	Done  int    `json:"done"`
	Right int    `json:"right"`
	Tasks []View `json:"tasks"`
}

// Today — задания дня: при первом открытии за день переносит новые ошибки из разборов и собирает день.
func (s *Store) Today(ctx context.Context, userID int64, lang string, now time.Time) (DayView, error) {
	day := Day(now)
	v, err := s.load(ctx, userID, day)
	if err != nil || len(v.Tasks) > 0 {
		return v, err
	}
	if err := s.Sync(ctx, userID); err != nil {
		return v, err
	}
	picks, err := s.pickDay(ctx, userID, lang, day)
	if err != nil || len(picks) == 0 {
		return v, err
	}
	b := &pgx.Batch{}
	seed := uint64(userID)<<20 ^ uint64(day.Unix()/86400)
	for i, p := range picks {
		t := Build(i, p.wrong, p.right, p.topic, seed)
		body, _ := json.Marshal(t)
		// Два открытия разом: день соберёт первое, второе ничего не добавит.
		b.Queue(`INSERT INTO drill_tasks (user_id, day, pos, item_id, bank_id, source, topic, kind, body, answer, wrong, right_text, why)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13) ON CONFLICT DO NOTHING`,
			userID, day, i+1, p.itemID, p.bankID, p.source, p.topic, t.Kind, body, t.Answer, p.wrong, p.right, p.why)
	}
	if err := s.pool.SendBatch(ctx, b).Close(); err != nil {
		return v, err
	}
	if err := s.addBonus(ctx, userID, lang, day, seed); err != nil {
		return v, err
	}
	return s.load(ctx, userID, day)
}

func (s *Store) load(ctx context.Context, userID int64, day time.Time) (DayView, error) {
	v := DayView{Day: day.Format(time.DateOnly), Tasks: []View{}}
	rows, err := s.pool.Query(ctx, `SELECT pos, source, topic, body, answer, why, given, correct FROM drill_tasks
		WHERE user_id = $1 AND day = $2 ORDER BY pos`, userID, day)
	if err != nil {
		return v, err
	}
	list, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (View, error) {
		var t View
		var body []byte
		var answer, why string
		if err := r.Scan(&t.Pos, &t.Source, &t.Topic, &body, &answer, &why, &t.Given, &t.Correct); err != nil {
			return t, err
		}
		if err := json.Unmarshal(body, &t.Task); err != nil {
			return t, err
		}
		if t.Given != nil {
			t.Right, t.Why = &answer, &why
		}
		return t, nil
	})
	if err != nil {
		return v, err
	}
	v.Tasks = list
	// Счёт дня — по основным заданиям; бонусное (Bonus) в него не входит.
	for _, t := range list {
		if t.Pos > PerDay {
			continue
		}
		v.Total++
		if t.Given != nil {
			v.Done++
		}
		if t.Correct != nil && *t.Correct {
			v.Right++
		}
	}
	return v, nil
}
