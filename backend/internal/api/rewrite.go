package api

import (
	"errors"
	"net/http"

	"ayzonexam/internal/ai"
	"ayzonexam/internal/users"
	"ayzonexam/internal/writing"
)

// «Перепиши на 7.0» (DECISIONS 2026-11-29): GET — слабые предложения и, если уже есть, переписанные; POST —
// переписать (первый раз — один запрос к AI, дальше — из базы).

type rewriteView struct {
	Target    float64      `json:"target"`
	Sentences []string     `json:"sentences"` // слабые предложения: где разбор нашёл ошибки
	Items     []ai.Rewrite `json:"items"`     // null — ещё не переписаны
}

// rewriteCheck — своя законченная проверка с баллом; иначе ответ уже записан и ok = false.
func (s *server) rewriteCheck(w http.ResponseWriter, r *http.Request, u users.User) (writing.Check, bool) {
	id, ok := pathID(w, r)
	if !ok {
		return writing.Check{}, false
	}
	c, err := s.Writing.Get(r.Context(), u.ID, id)
	if errors.Is(err, writing.ErrNotFound) {
		writeError(w, http.StatusNotFound, "not_found")
		return c, false
	}
	if err != nil {
		s.fail(w, r, err)
		return c, false
	}
	if c.Status != writing.StatusDone || c.Band == nil || c.Feedback == nil {
		writeError(w, http.StatusConflict, "not_ready")
		return c, false
	}
	return c, true
}

func (s *server) getRewrite(w http.ResponseWriter, r *http.Request, u users.User) {
	c, ok := s.rewriteCheck(w, r, u)
	if !ok {
		return
	}
	v := rewriteView{Target: writing.Target(*c.Band), Sentences: writing.WeakSentences(c.Essay, c.Feedback.Mistakes)}
	saved, err := s.Writing.Rewrites(r.Context(), c.ID)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if saved != nil {
		v.Target, v.Items = saved.Target, saved.Items
	}
	if v.Sentences == nil {
		v.Sentences = []string{}
	}
	writeJSON(w, http.StatusOK, v)
}

func (s *server) postRewrite(w http.ResponseWriter, r *http.Request, u users.User) {
	c, ok := s.rewriteCheck(w, r, u)
	if !ok {
		return
	}
	res, err := s.Writing.Rewrite(r.Context(), c, s.AI)
	if err != nil {
		s.Log.Warn("переписать на балл выше не вышло", "check", c.ID, "err", err)
		writeError(w, http.StatusServiceUnavailable, "ai_failed")
		return
	}
	sentences := writing.WeakSentences(c.Essay, c.Feedback.Mistakes)
	if sentences == nil {
		sentences = []string{}
	}
	writeJSON(w, http.StatusOK, rewriteView{Target: res.Target, Sentences: sentences, Items: res.Items})
}
