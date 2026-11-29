// Package slang — раздел «Как говорят американцы» (DECISIONS 2026-11-29): живые фразы американского
// разговорного языка с переводом, примером и произношением; повторение — по расписанию тренажёра (drill.Next).
package slang

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrNotFound = errors.New("нет такой фразы")

// Item — фраза в списке: перевод на языке ученика.
type Item struct {
	ID       int64  `json:"id"`
	Phrase   string `json:"phrase"`
	Kind     string `json:"kind"` // slang — сленг, colloquial — разговорное
	Level    string `json:"level"`
	Topic    string `json:"topic"`
	Speaking bool   `json:"speaking"` // уместна на Speaking Part 1
	Meaning  string `json:"meaning"`
}

// Card — карточка фразы: переводы на русский и узбекский всегда (так просил владелец), пояснение — на языке
// ученика, состояние повторения ученика.
type Card struct {
	Item
	Translations map[string]string `json:"translations"`
	Usage        string            `json:"usage"`
	Dialog       string            `json:"dialog"`
	Status       string            `json:"status"` // "" — не учит, learning — в повторении, learned — выучена
}

type Store struct{ pool *pgxpool.Pool }

func NewStore(pool *pgxpool.Pool) *Store { return &Store{pool: pool} }

const itemCols = `id, phrase, kind, level, topic, speaking, COALESCE(meaning->>$1, meaning->>'en', '')`

func scanItem(r pgx.CollectableRow) (Item, error) {
	var i Item
	return i, r.Scan(&i.ID, &i.Phrase, &i.Kind, &i.Level, &i.Topic, &i.Speaking, &i.Meaning)
}

// List — все фразы раздела: от простых к сложным; фильтры по уровню и теме — в интерфейсе.
func (s *Store) List(ctx context.Context, lang string) ([]Item, error) {
	rows, err := s.pool.Query(ctx, `SELECT `+itemCols+` FROM slang WHERE active ORDER BY level, id`, lang)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, scanItem)
}

func (s *Store) Card(ctx context.Context, id, userID int64, lang string) (Card, error) {
	var c Card
	var tr []byte
	var learned *time.Time
	var inProgress bool
	err := s.pool.QueryRow(ctx, `SELECT `+itemCols+`, meaning, COALESCE(usage->>$1, usage->>'en', ''), dialog,
			p.user_id IS NOT NULL, p.learned_on
		FROM slang s LEFT JOIN slang_progress p ON p.slang_id = s.id AND p.user_id = $3
		WHERE s.id = $2 AND s.active`, lang, id, userID).
		Scan(&c.ID, &c.Phrase, &c.Kind, &c.Level, &c.Topic, &c.Speaking, &c.Meaning, &tr, &c.Usage, &c.Dialog, &inProgress, &learned)
	if errors.Is(err, pgx.ErrNoRows) {
		return c, ErrNotFound
	}
	if err != nil {
		return c, err
	}
	if err := json.Unmarshal(tr, &c.Translations); err != nil {
		return c, err
	}
	switch {
	case learned != nil:
		c.Status = "learned"
	case inProgress:
		c.Status = "learning"
	}
	return c, nil
}

// Word — слово дня: одно на всех, по кругу по банку. Номер дня — дни с 1970 года по Ташкенту (day — дата).
func (s *Store) Word(ctx context.Context, lang string, day time.Time) (Item, error) {
	rows, err := s.pool.Query(ctx, `SELECT `+itemCols+` FROM slang WHERE active
		ORDER BY id OFFSET (($2::bigint) % GREATEST((SELECT count(*) FROM slang WHERE active), 1)) LIMIT 1`, lang, day.Unix()/86400)
	if err != nil {
		return Item{}, err
	}
	it, err := pgx.CollectExactlyOneRow(rows, scanItem)
	if errors.Is(err, pgx.ErrNoRows) {
		return it, ErrNotFound
	}
	return it, err
}

// Learn ставит фразу в повторение: первый раз — завтра. Уже учит или выучил — ничего не меняется.
func (s *Store) Learn(ctx context.Context, userID, id int64, day time.Time) error {
	tag, err := s.pool.Exec(ctx, `INSERT INTO slang_progress (user_id, slang_id, due_on)
		SELECT $1, id, $3 FROM slang WHERE id = $2 AND active ON CONFLICT DO NOTHING`, userID, id, day.AddDate(0, 0, 1))
	if err == nil && tag.RowsAffected() == 0 {
		var ok bool
		s.pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM slang WHERE id = $1 AND active)`, id).Scan(&ok)
		if !ok {
			return ErrNotFound
		}
	}
	return err
}

// SpeakingWord — живая фраза дня для ответа на Speaking: из уместных на Speaking (speaking), по кругу.
func (s *Store) SpeakingWord(ctx context.Context, lang string, day time.Time) (Item, error) {
	rows, err := s.pool.Query(ctx, `SELECT `+itemCols+` FROM slang WHERE active AND speaking
		ORDER BY id OFFSET (($2::bigint) % GREATEST((SELECT count(*) FROM slang WHERE active AND speaking), 1)) LIMIT 1`, lang, day.Unix()/86400)
	if err != nil {
		return Item{}, err
	}
	it, err := pgx.CollectExactlyOneRow(rows, scanItem)
	if errors.Is(err, pgx.ErrNoRows) {
		return it, ErrNotFound
	}
	return it, err
}
