package drill

import (
	"context"
	"slices"
	"time"

	"github.com/jackc/pgx/v5"
)

// PerDay — заданий в день.
const PerDay = 5

// Темы, которыми добирается день новичка без своих ошибок: частые ошибки тех, кто говорит по-узбекски и по-русски.
var starter = []string{Articles, Prepositions, Tenses, Agreement, Plurals, WordOrder, Vocabulary, Linking, Punctuation, Spelling}

// weakTopics — сколько самых частых тем ученика берётся для добора из банка.
const weakTopics = 3

type pick struct {
	itemID, bankID *int64
	source, topic  string
	wrong, right   string
	why            string
}

// pickDay — что войдёт в день: сначала ошибки, которым пора повториться; не хватает — упражнения банка по
// самым частым темам ученика; банк кончился — ошибки, чей повтор ещё впереди.
func (s *Store) pickDay(ctx context.Context, userID int64, lang string, day time.Time) ([]pick, error) {
	picks, err := s.items(ctx, userID, `due_on <= $2 ORDER BY due_on, id`, day, PerDay)
	if err != nil || len(picks) == PerDay {
		return picks, err
	}
	order, mine, err := s.topicOrder(ctx, userID)
	if err != nil {
		return nil, err
	}
	taken := map[string]bool{}
	for _, p := range picks {
		taken[norm(p.wrong, true)] = true
	}
	more, err := s.bank(ctx, userID, lang, order, min(weakTopics, mine), PerDay-len(picks), taken)
	if err != nil {
		return nil, err
	}
	picks = append(picks, more...)
	if len(picks) < PerDay {
		later, err := s.items(ctx, userID, `due_on > $2 ORDER BY due_on, id`, day, PerDay-len(picks))
		if err != nil {
			return nil, err
		}
		picks = append(picks, later...)
	}
	return picks, nil
}

func (s *Store) items(ctx context.Context, userID int64, where string, day time.Time, limit int) ([]pick, error) {
	rows, err := s.pool.Query(ctx, `SELECT id, bank_id, source, topic, quote, fix, why FROM drill_items
		WHERE user_id = $1 AND learned_on IS NULL AND `+where+` LIMIT $3`, userID, day, limit)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (pick, error) {
		var p pick
		var id int64
		err := r.Scan(&id, &p.bankID, &p.source, &p.topic, &p.wrong, &p.right, &p.why)
		p.itemID = &id
		return p, err
	})
}

// topicOrder — темы ученика от самой частой (по невыученным ошибкам из разборов), затем остальные; mine —
// сколько тем в начале списка — его собственные.
func (s *Store) topicOrder(ctx context.Context, userID int64) (order []string, mine int, err error) {
	rows, err := s.pool.Query(ctx, `SELECT topic FROM drill_items WHERE user_id = $1 AND source <> 'bank' AND learned_on IS NULL
		GROUP BY topic ORDER BY count(*) DESC, topic`, userID)
	if err != nil {
		return nil, 0, err
	}
	own, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return nil, 0, err
	}
	order = slices.Clone(own)
	for _, t := range starter {
		if !slices.Contains(order, t) {
			order = append(order, t)
		}
	}
	return order, len(own), nil
}

// bank — упражнения банка по темам order: по кругу из weak первых тем (у новичка их нет — сразу из всех), внутри
// темы — сначала невиданные, потом давно виденные. Упражнение, на котором ученик уже ошибся, приходит как его
// ошибка (drill_items), а не отсюда.
// taken — фразы, уже взятые в день: та же фраза из банка второй раз не придёт.
func (s *Store) bank(ctx context.Context, userID int64, lang string, order []string, weak, need int, taken map[string]bool) ([]pick, error) {
	rows, err := s.pool.Query(ctx, `SELECT b.id, b.topic, b.wrong, b.right_text, COALESCE(b.why->>$2, b.why->>'en', '')
		FROM drill_bank b
		LEFT JOIN LATERAL (SELECT max(day) AS last FROM drill_tasks t WHERE t.user_id = $1 AND t.bank_id = b.id) seen ON true
		WHERE b.active AND NOT EXISTS (SELECT 1 FROM drill_items i WHERE i.user_id = $1 AND i.bank_id = b.id)
		ORDER BY seen.last NULLS FIRST, b.id`, userID, lang)
	if err != nil {
		return nil, err
	}
	list, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (pick, error) {
		p := pick{source: "bank"}
		var id int64
		err := r.Scan(&id, &p.topic, &p.wrong, &p.right, &p.why)
		p.bankID = &id
		return p, err
	})
	if err != nil {
		return nil, err
	}
	byTopic := map[string][]pick{}
	for _, p := range list {
		if taken[norm(p.wrong, true)] {
			continue
		}
		byTopic[p.topic] = append(byTopic[p.topic], p)
	}
	var out []pick
	// Сначала по кругу из самых частых тем, потом — из всех.
	for _, circle := range [][]string{order[:weak], order} {
		for len(out) < need {
			took := false
			for _, t := range circle {
				if len(out) < need && len(byTopic[t]) > 0 {
					out = append(out, byTopic[t][0])
					byTopic[t] = byTopic[t][1:]
					took = true
				}
			}
			if !took {
				break
			}
		}
	}
	return out, nil
}
