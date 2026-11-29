package social

import (
	"context"
	"errors"
	"math/rand/v2"
	"time"

	"github.com/jackc/pgx/v5"
)

// Дуэль на словах (DECISIONS 2026-11-29): вопросы — фразы «Как говорят американцы», которые оба игрока уже
// учили (slang_progress): «что значит» из 4 значений по-английски — одинаково для обоих, какой бы ни был язык
// интерфейса. Общих мало — добираются фразы, которые учил хоть один, потом самые простые. Только другу
// напрямую: при вызове ссылкой соперник неизвестен, и общих фраз не узнать.

const (
	ModeSynonyms = "synonyms"
	ModeWords    = "words"

	WordsQuestions = 20 // вопросов в дуэли на словах: фраз в банке меньше, чем синонимов
)

var ErrNoWords = errors.New("фраз для дуэли нет")

type phrase struct {
	id      int64
	text    string
	meaning string
}

// CreateWordsDuel — вызов другу на фразах, которые оба учили.
func (s *Store) CreateWordsDuel(ctx context.Context, challenger, opponent int64, now time.Time) (Duel, error) {
	qs, err := s.wordsQuestions(ctx, challenger, opponent)
	if err != nil {
		return Duel{}, err
	}
	return s.create(ctx, Duel{ChallengerID: challenger, OpponentID: &opponent, Mode: ModeWords, Questions: qs}, now)
}

// wordsQuestions — до WordsQuestions фраз: сначала общие, потом чьи-то одни, потом простые; порядок случайный.
func (s *Store) wordsQuestions(ctx context.Context, a, b int64) ([]Question, error) {
	rows, err := s.pool.Query(ctx, `SELECT s.id, s.phrase, s.meaning->>'en',
			(SELECT count(*) FROM slang_progress p WHERE p.slang_id = s.id AND p.user_id IN ($1, $2)) AS who
		FROM slang s WHERE s.active ORDER BY who DESC, s.level, s.id`, a, b)
	if err != nil {
		return nil, err
	}
	type row struct {
		p   phrase
		who int
	}
	all, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (row, error) {
		var x row
		return x, r.Scan(&x.p.id, &x.p.text, &x.p.meaning, &x.who)
	})
	if err != nil {
		return nil, err
	}
	if len(all) < 4 {
		return nil, ErrNoWords
	}
	// Внутри каждой группы (оба учили, один учил, никто) — случайно, группы — по порядку.
	for start := 0; start < len(all); {
		end := start
		for end < len(all) && all[end].who == all[start].who {
			end++
		}
		rand.Shuffle(end-start, func(i, j int) { all[start+i], all[start+j] = all[start+j], all[start+i] })
		start = end
	}
	pool := make([]phrase, len(all))
	for i, x := range all {
		pool[i] = x.p
	}
	n := min(WordsQuestions, len(pool))
	qs := make([]Question, 0, n)
	for i := range n {
		opts := []string{pool[i].meaning}
		for _, j := range rand.Perm(len(pool)) {
			if len(opts) == 4 {
				break
			}
			if j != i && !contains(opts, pool[j].meaning) {
				opts = append(opts, pool[j].meaning)
			}
		}
		rand.Shuffle(len(opts), func(x, y int) { opts[x], opts[y] = opts[y], opts[x] })
		ans := 0
		for k, o := range opts {
			if o == pool[i].meaning {
				ans = k
			}
		}
		qs = append(qs, Question{Q: pool[i].text, Options: opts, Answer: ans})
	}
	rand.Shuffle(len(qs), func(x, y int) { qs[x], qs[y] = qs[y], qs[x] })
	return qs, nil
}

func contains(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}
