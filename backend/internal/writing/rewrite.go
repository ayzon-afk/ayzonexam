package writing

import (
	"context"
	"encoding/json"
	"errors"
	"regexp"
	"strings"
	"sync"

	"github.com/jackc/pgx/v5"

	"ayzonexam/internal/ai"
)

// «Перепиши на 7.0» (DECISIONS 2026-11-29): слабые предложения — те, где разбор нашёл ошибки; AI переписывает
// их все одним запросом по первой кнопке, результат хранится (writing_rewrites).

// MaxWeak — сколько слабых предложений показывается.
const MaxWeak = 8

var sentenceRe = regexp.MustCompile(`[^.!?\n]+[.!?]*`)

// Sentences — предложения текста по знакам конца и переносам строк.
func Sentences(text string) []string {
	var out []string
	for _, s := range sentenceRe.FindAllString(text, -1) {
		if s = strings.TrimSpace(s); len(strings.Fields(s)) >= 3 {
			out = append(out, s)
		}
	}
	return out
}

func squash(s string) string { return strings.Join(strings.Fields(strings.ToLower(s)), " ") }

// WeakSentences — предложения эссе, в которых разбор нашёл ошибку, по порядку в тексте, не больше MaxWeak.
func WeakSentences(essay string, mistakes []ai.Mistake) []string {
	var quotes []string
	for _, m := range mistakes {
		q := squash(strings.Trim(m.Quote, " .,!?\"'«»…"))
		if len(q) >= 3 {
			quotes = append(quotes, q)
		}
	}
	var out []string
	for _, s := range Sentences(essay) {
		low := squash(s)
		for _, q := range quotes {
			if strings.Contains(low, q) || len(q) > 30 && strings.Contains(low, q[:30]) {
				out = append(out, s)
				break
			}
		}
		if len(out) == MaxWeak {
			break
		}
	}
	return out
}

// Target — на какой балл переписывать: 7.0, а у тех, кто уже на 7.0 и выше, — на целый балл выше (до 9.0).
func Target(band float64) float64 {
	if band < 7 {
		return 7
	}
	return min(9, float64(int(band))+1)
}

// Rewrites — сохранённый результат: nil, если ещё не просили.
type Rewrites struct {
	Target float64      `json:"target"`
	Items  []ai.Rewrite `json:"items"`
}

func (s *Store) Rewrites(ctx context.Context, checkID int64) (*Rewrites, error) {
	var r Rewrites
	var raw []byte
	err := s.pool.QueryRow(ctx, `SELECT target::float8, items FROM writing_rewrites WHERE check_id = $1`, checkID).Scan(&r.Target, &raw)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &r, json.Unmarshal(raw, &r.Items)
}

var rewriteMu sync.Mutex // двойное нажатие не стоит двух запросов к AI

// Rewrite — переписанные предложения проверки: из базы или одним запросом к AI с сохранением. Проверка должна
// быть законченной и своей (Get по ученику).
func (s *Store) Rewrite(ctx context.Context, c Check, checker ai.Checker) (*Rewrites, error) {
	if r, err := s.Rewrites(ctx, c.ID); err != nil || r != nil {
		return r, err
	}
	rewriteMu.Lock()
	defer rewriteMu.Unlock()
	if r, err := s.Rewrites(ctx, c.ID); err != nil || r != nil {
		return r, err
	}
	if c.Band == nil || c.Feedback == nil {
		return nil, ErrNotFound
	}
	target := Target(*c.Band)
	res, err := checker.RewriteWriting(ctx, ai.RewriteRequest{Task: c.Task, Prompt: c.Prompt, Essay: c.Essay, Band: *c.Band,
		Target: target, Sentences: WeakSentences(c.Essay, c.Feedback.Mistakes), Lang: c.Lang})
	if err != nil {
		return nil, err
	}
	items, _ := json.Marshal(res.Items)
	if _, err := s.pool.Exec(ctx, `INSERT INTO writing_rewrites (check_id, target, items, model) VALUES ($1, $2, $3, $4)
		ON CONFLICT DO NOTHING`, c.ID, target, items, ai.ModelOf(res.Model, checker)); err != nil {
		return nil, err
	}
	return &Rewrites{Target: target, Items: res.Items}, nil
}
