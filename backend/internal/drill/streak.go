package drill

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
)

// Серия дней: день засчитан, когда сделаны все задания тренажёра за этот день. Серия идёт от сегодня, если
// сегодня уже засчитан, иначе от вчера: до вечера несделанный сегодняшний день её не обнуляет.

// Streak — серия ученика и его настройки напоминаний.
type Streak struct {
	Days       int  `json:"days"`
	Today      bool `json:"today"`  // сегодня уже засчитан
	Remind     bool `json:"remind"` // напоминания ботом включены
	Freeze     bool `json:"freeze"` // заморозка серии включена на сервере (STREAK_FREEZE)
	Freezes    int  `json:"freezes"`
	UsedFreeze bool `json:"used_freeze"` // вчерашний пропуск только что закрыт заморозкой
}

// maxStreakDays — дальше назад серия не считается: хватит на год с запасом.
const maxStreakDays = 400

// Streak считает серию на сегодня. freeze — заморозка включена: пропущенный вчерашний день закрывается
// заморозкой, если она есть, а позавчера серия ещё шла.
func (s *Store) Streak(ctx context.Context, userID int64, now time.Time, freeze bool) (Streak, error) {
	today := Day(now)
	st := Streak{Freeze: freeze}
	if err := s.pool.QueryRow(ctx, `SELECT drill_remind, streak_freezes FROM users WHERE id = $1`, userID).Scan(&st.Remind, &st.Freezes); err != nil {
		return st, err
	}
	days, err := s.days(ctx, userID, today)
	if err != nil {
		return st, err
	}
	yesterday, before := today.AddDate(0, 0, -1), today.AddDate(0, 0, -2)
	if freeze && st.Freezes > 0 && days[key(yesterday)] == "" && days[key(before)] != "" {
		tag, err := s.pool.Exec(ctx, `WITH f AS (UPDATE users SET streak_freezes = streak_freezes - 1 WHERE id = $1 AND streak_freezes > 0 RETURNING id)
			INSERT INTO streak_frozen (user_id, day) SELECT id, $2 FROM f ON CONFLICT DO NOTHING`, userID, yesterday)
		if err != nil {
			return st, err
		}
		if tag.RowsAffected() > 0 {
			days[key(yesterday)], st.UsedFreeze = "frozen", true
			st.Freezes--
		}
	}
	st.Days, st.Today = Count(days, today)
	return st, nil
}

// days — засчитанные (done) и замороженные (frozen) дни ученика за последний год.
func (s *Store) days(ctx context.Context, userID int64, today time.Time) (map[string]string, error) {
	from := today.AddDate(0, 0, -maxStreakDays)
	rows, err := s.pool.Query(ctx, `SELECT day, 'done' FROM drill_tasks WHERE user_id = $1 AND day >= $2 AND pos <= $3
			GROUP BY day HAVING count(*) = count(given)
		UNION ALL
		SELECT day, 'frozen' FROM streak_frozen WHERE user_id = $1 AND day >= $2`, userID, from, PerDay)
	if err != nil {
		return nil, err
	}
	out := map[string]string{}
	var day time.Time
	var kind string
	_, err = pgx.ForEachRow(rows, []any{&day, &kind}, func() error {
		if out[key(day)] != "done" {
			out[key(day)] = kind
		}
		return nil
	})
	return out, err
}

// Count — длина серии по дням: засчитанный день прибавляет 1, замороженный не прибавляет, но и не рвёт.
func Count(days map[string]string, today time.Time) (int, bool) {
	done := days[key(today)] == "done"
	d := today
	if !done {
		d = today.AddDate(0, 0, -1)
	}
	n := 0
	for i := 0; i < maxStreakDays; i++ {
		switch days[key(d)] {
		case "done":
			n++
		case "frozen":
		default:
			return n, done
		}
		d = d.AddDate(0, 0, -1)
	}
	return n, done
}

func key(d time.Time) string { return d.Format(time.DateOnly) }

// SetRemind включает или выключает напоминания ботом.
func (s *Store) SetRemind(ctx context.Context, userID int64, on bool) error {
	_, err := s.pool.Exec(ctx, `UPDATE users SET drill_remind = $2 WHERE id = $1`, userID, on)
	return err
}
