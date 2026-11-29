package drill

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
)

var ErrNotFound = errors.New("нет такого задания сегодня")

// Result — проверка ответа и что стало с днём.
type Result struct {
	Correct bool   `json:"correct"`
	Answer  string `json:"answer"`
	Why     string `json:"why"`
	Learned bool   `json:"learned"` // третий верный ответ подряд: ошибка выучена
	Total   int    `json:"total"`
	Done    int    `json:"done"`
	Right   int    `json:"right"`
}

// Answer засчитывает ответ на задание pos сегодняшнего дня и сдвигает повтор ошибки. Засчитывается первый
// ответ: повторный (двойное нажатие) отдаёт тот же итог.
func (s *Store) Answer(ctx context.Context, userID int64, pos int, given string, now time.Time) (Result, error) {
	day := Day(now)
	var res Result
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return res, err
	}
	defer tx.Rollback(ctx)

	var itemID, bankID, slangID *int64
	var topic, wrong, right string
	var prev *string
	var prevOK *bool
	err = tx.QueryRow(ctx, `SELECT item_id, bank_id, slang_id, topic, answer, why, wrong, right_text, given, correct FROM drill_tasks
		WHERE user_id = $1 AND day = $2 AND pos = $3 FOR UPDATE`, userID, day, pos).
		Scan(&itemID, &bankID, &slangID, &topic, &res.Answer, &res.Why, &wrong, &right, &prev, &prevOK)
	if errors.Is(err, pgx.ErrNoRows) {
		return res, ErrNotFound
	}
	if err != nil {
		return res, err
	}
	if prev != nil {
		res.Correct = prevOK != nil && *prevOK
	} else {
		res.Correct = Check(res.Answer, given, topic)
		if _, err := tx.Exec(ctx, `UPDATE drill_tasks SET given = $4, correct = $5, answered_at = $6
			WHERE user_id = $1 AND day = $2 AND pos = $3`, userID, day, pos, given, res.Correct, now); err != nil {
			return res, err
		}
		if slangID != nil {
			if res.Learned, err = rescheduleSlang(ctx, tx, userID, *slangID, res.Correct, day); err != nil {
				return res, err
			}
		} else if res.Learned, err = s.reschedule(ctx, tx, userID, itemID, bankID, res.Correct, day, now, topic, wrong, right, res.Why); err != nil {
			return res, err
		}
	}
	if err := tx.QueryRow(ctx, `SELECT count(*), count(given), count(*) FILTER (WHERE correct) FROM drill_tasks
		WHERE user_id = $1 AND day = $2 AND pos <= $3`, userID, day, PerDay).Scan(&res.Total, &res.Done, &res.Right); err != nil {
		return res, err
	}
	return res, tx.Commit(ctx)
}

// reschedule сдвигает повтор своей ошибки; упражнение банка с неверным ответом становится ошибкой ученика.
func (s *Store) reschedule(ctx context.Context, tx pgx.Tx, userID int64, itemID, bankID *int64, correct bool, day, now time.Time,
	topic, wrong, right, why string) (bool, error) {
	if itemID != nil {
		var streak int
		if err := tx.QueryRow(ctx, `SELECT streak FROM drill_items WHERE id = $1 FOR UPDATE`, *itemID).Scan(&streak); err != nil {
			return false, err
		}
		streak, due, learned := Next(streak, correct, day)
		var learnedOn *time.Time
		if learned {
			learnedOn = &day
		}
		_, err := tx.Exec(ctx, `UPDATE drill_items SET streak = $2, due_on = $3, learned_on = $4 WHERE id = $1`, *itemID, streak, due, learnedOn)
		return learned, err
	}
	if bankID != nil && !correct {
		_, err := tx.Exec(ctx, `INSERT INTO drill_items (user_id, source, bank_id, quote, fix, why, topic, due_on, created_at)
			VALUES ($1, 'bank', $2, $3, $4, $5, $6, $7, $8) ON CONFLICT DO NOTHING`,
			userID, *bankID, wrong, right, why, topic, day.AddDate(0, 0, 1), now)
		return false, err
	}
	return false, nil
}
