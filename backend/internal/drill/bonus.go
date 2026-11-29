package drill

import (
	"context"
	"encoding/json"
	"errors"
	"math/rand/v2"
	"time"

	"github.com/jackc/pgx/v5"

	"ayzonexam/internal/slang"
)

// Бонусное 6-е задание дня — фраза «Как говорят американцы»: что она значит, из 4 переводов. В счёт дня и
// серии не входит (день засчитывают 5 заданий), повторяется по тому же расписанию 1–3–7 (slang_progress).

// Bonus — номер бонусного задания в дне.
const Bonus = PerDay + 1

// TopicSlang — тема бонусного задания.
const TopicSlang = "slang"

// pickBonus — фраза дня ученика: та, которой пора повториться; иначе слово дня, если он его ещё не учит; иначе
// первая неизученная (от простых к сложным). nil — фраз нет или все выучены.
func (s *Store) pickBonus(ctx context.Context, userID int64, day time.Time) (*int64, error) {
	var id int64
	err := s.pool.QueryRow(ctx, `SELECT p.slang_id FROM slang_progress p JOIN slang s ON s.id = p.slang_id AND s.active
		WHERE p.user_id = $1 AND p.learned_on IS NULL AND p.due_on <= $2 ORDER BY p.due_on, p.slang_id LIMIT 1`, userID, day).Scan(&id)
	if err == nil {
		return &id, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return nil, err
	}
	if w, err := slang.NewStore(s.pool).Word(ctx, "en", day); err == nil {
		var taken bool
		if err := s.pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM slang_progress WHERE user_id = $1 AND slang_id = $2)`, userID, w.ID).Scan(&taken); err != nil {
			return nil, err
		}
		if !taken {
			return &w.ID, nil
		}
	}
	err = s.pool.QueryRow(ctx, `SELECT id FROM slang s WHERE active
		AND NOT EXISTS (SELECT 1 FROM slang_progress p WHERE p.user_id = $1 AND p.slang_id = s.id) ORDER BY level, id LIMIT 1`, userID).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	return &id, err
}

// bonusTask — задание «что значит фраза»: верный перевод на языке ученика и три чужих.
func (s *Store) bonusTask(ctx context.Context, id int64, lang string, seed uint64) (Task, string, error) {
	var t Task
	var why, dialog string
	err := s.pool.QueryRow(ctx, `SELECT phrase, COALESCE(meaning->>$2, meaning->>'en'), COALESCE(usage->>$2, usage->>'en'), dialog
		FROM slang WHERE id = $1`, id, lang).Scan(&t.Text, &t.Answer, &why, &dialog)
	if err != nil {
		return t, "", err
	}
	rows, err := s.pool.Query(ctx, `SELECT DISTINCT COALESCE(meaning->>$2, meaning->>'en') AS m FROM slang
		WHERE active AND id <> $1 AND COALESCE(meaning->>$2, meaning->>'en') <> $3`, id, lang, t.Answer)
	if err != nil {
		return t, "", err
	}
	others, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return t, "", err
	}
	r := rand.New(rand.NewPCG(seed, uint64(id)))
	r.Shuffle(len(others), func(i, j int) { others[i], others[j] = others[j], others[i] })
	t.Kind, t.Options = KindChoice, append([]string{t.Answer}, others[:min(3, len(others))]...)
	r.Shuffle(len(t.Options), func(i, j int) { t.Options[i], t.Options[j] = t.Options[j], t.Options[i] })
	return t, why + "\n" + dialog, nil
}

// addBonus добавляет к дню бонусное задание, если есть фраза.
func (s *Store) addBonus(ctx context.Context, userID int64, lang string, day time.Time, seed uint64) error {
	id, err := s.pickBonus(ctx, userID, day)
	if err != nil || id == nil {
		return err
	}
	t, why, err := s.bonusTask(ctx, *id, lang, seed)
	if err != nil {
		return err
	}
	body, _ := json.Marshal(t)
	_, err = s.pool.Exec(ctx, `INSERT INTO drill_tasks (user_id, day, pos, slang_id, source, topic, kind, body, answer, wrong, right_text, why)
		VALUES ($1, $2, $3, $4, 'slang', $5, $6, $7, $8, $9, $8, $10) ON CONFLICT DO NOTHING`,
		userID, day, Bonus, *id, TopicSlang, t.Kind, body, t.Answer, t.Text, why)
	return err
}

// rescheduleSlang сдвигает повтор фразы; первый ответ ставит её в повторение.
func rescheduleSlang(ctx context.Context, tx pgx.Tx, userID, slangID int64, correct bool, day time.Time) (bool, error) {
	var streak int
	err := tx.QueryRow(ctx, `SELECT streak FROM slang_progress WHERE user_id = $1 AND slang_id = $2 FOR UPDATE`, userID, slangID).Scan(&streak)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return false, err
	}
	streak, due, learned := Next(streak, correct, day)
	var learnedOn *time.Time
	if learned {
		learnedOn = &day
	}
	_, err = tx.Exec(ctx, `INSERT INTO slang_progress (user_id, slang_id, streak, due_on, learned_on) VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (user_id, slang_id) DO UPDATE SET streak = $3, due_on = $4, learned_on = $5`, userID, slangID, streak, due, learnedOn)
	return learned, err
}
