package api

import (
	"context"
	"errors"
	"net/http"
	"strconv"

	"ayzonexam/internal/bot"
	"ayzonexam/internal/drill"
	"ayzonexam/internal/slang"
	"ayzonexam/internal/users"
)

// «Как говорят американцы» (DECISIONS 2026-11-29): список фраз, карточка, произношение и «Повторять».

func (s *server) listSlang(w http.ResponseWriter, r *http.Request, u users.User) {
	list, err := s.slang.List(r.Context(), u.Lang)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if list == nil {
		list = []slang.Item{}
	}
	var word *slang.Item
	if wd, err := s.slang.Word(r.Context(), u.Lang, drill.Day(s.Now())); err == nil {
		word = &wd
	}
	writeJSON(w, http.StatusOK, map[string]any{"phrases": list, "word": word})
}

// slangWord — слово дня для главной: одна фраза, без всего списка.
func (s *server) slangWord(w http.ResponseWriter, r *http.Request, u users.User) {
	wd, err := s.slang.Word(r.Context(), u.Lang, drill.Day(s.Now()))
	if errors.Is(err, slang.ErrNotFound) {
		writeError(w, http.StatusNotFound, "not_found")
		return
	}
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, wd)
}

func (s *server) getSlang(w http.ResponseWriter, r *http.Request, u users.User) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	s.writeSlang(w, r, u, id)
}

func (s *server) writeSlang(w http.ResponseWriter, r *http.Request, u users.User, id int64) {
	c, err := s.slang.Card(r.Context(), id, u.ID, u.Lang)
	if errors.Is(err, slang.ErrNotFound) {
		writeError(w, http.StatusNotFound, "not_found")
		return
	}
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, c)
}

// slangAudio — адрес записи произношения; первый раз фраза озвучивается и сохраняется. AI не ответил — 503:
// интерфейс прочитает фразу голосом телефона.
func (s *server) slangAudio(w http.ResponseWriter, r *http.Request, _ users.User) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	mid, err := s.slang.Audio(r.Context(), id, s.AI.SpeakPhrase)
	if errors.Is(err, slang.ErrNotFound) {
		writeError(w, http.StatusNotFound, "not_found")
		return
	}
	if err != nil {
		s.Log.Warn("озвучка фразы не вышла", "slang", id, "err", err)
		writeError(w, http.StatusServiceUnavailable, "tts_failed")
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"url": "/media/" + strconv.FormatInt(mid, 10)})
}

// learnSlang ставит фразу в повторение (с завтрашнего дня, бонусным заданием тренажёра).
func (s *server) learnSlang(w http.ResponseWriter, r *http.Request, u users.User) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	err := s.slang.Learn(r.Context(), u.ID, id, drill.Day(s.Now()))
	if errors.Is(err, slang.ErrNotFound) {
		writeError(w, http.StatusNotFound, "not_found")
		return
	}
	if err != nil {
		s.fail(w, r, err)
		return
	}
	s.writeSlang(w, r, u, id)
}

// wordLine — «Слово дня» для утреннего сообщения бота; "" — фраз нет.
func (s *server) wordLine(ctx context.Context, lang string) string {
	wd, err := s.slang.Word(ctx, lang, drill.Day(s.Now()))
	if err != nil {
		return ""
	}
	return bot.Format(bot.T(lang, "slang.word"), map[string]string{"phrase": wd.Phrase, "meaning": wd.Meaning})
}
