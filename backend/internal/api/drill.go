package api

import (
	"errors"
	"net/http"
	"strconv"
	"unicode/utf8"

	"ayzonexam/internal/drill"
	"ayzonexam/internal/users"
)

// Тренажёр «Мои ошибки» (DECISIONS 2026-11-29): 5 заданий в день из ошибок разборов Writing и Speaking.

// drillDay — задания дня и серия: карточка на главной показывает обе.
type drillDay struct {
	drill.DayView
	Streak drill.Streak `json:"streak"`
}

func (s *server) getDrill(w http.ResponseWriter, r *http.Request, u users.User) {
	v, err := s.drill.Today(r.Context(), u.ID, u.Lang, s.Now())
	if err != nil {
		s.fail(w, r, err)
		return
	}
	st, err := s.drill.Streak(r.Context(), u.ID, s.Now(), s.StreakFreeze)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, drillDay{v, st})
}

func (s *server) answerDrill(w http.ResponseWriter, r *http.Request, u users.User) {
	pos, err := strconv.Atoi(r.PathValue("pos"))
	if err != nil || pos < 1 {
		writeError(w, http.StatusNotFound, "not_found")
		return
	}
	var b struct {
		Answer string `json:"answer"`
	}
	if !readJSON(w, r, &b, 4<<10) {
		return
	}
	if utf8.RuneCountInString(b.Answer) > 500 {
		writeError(w, http.StatusBadRequest, "too_long")
		return
	}
	res, err := s.drill.Answer(r.Context(), u.ID, pos, b.Answer, s.Now())
	if errors.Is(err, drill.ErrNotFound) {
		writeError(w, http.StatusNotFound, "not_found")
		return
	}
	if err != nil {
		s.fail(w, r, err)
		return
	}
	// Последнее задание дня засчитывает день — серия в ответе уже с ним.
	st, err := s.drill.Streak(r.Context(), u.ID, s.Now(), s.StreakFreeze)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, struct {
		drill.Result
		Streak drill.Streak `json:"streak"`
	}{res, st})
}

func (s *server) drillStreak(w http.ResponseWriter, r *http.Request, u users.User) {
	st, err := s.drill.Streak(r.Context(), u.ID, s.Now(), s.StreakFreeze)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, st)
}

// drillRemind включает и выключает напоминания ботом (профиль; в боте — кнопка и /remind).
func (s *server) drillRemind(w http.ResponseWriter, r *http.Request, u users.User) {
	var b struct {
		On bool `json:"on"`
	}
	if !readJSON(w, r, &b, 1<<10) {
		return
	}
	if err := s.drill.SetRemind(r.Context(), u.ID, b.On); err != nil {
		s.fail(w, r, err)
		return
	}
	s.drillStreak(w, r, u)
}

func (s *server) drillSummary(w http.ResponseWriter, r *http.Request, u users.User) {
	sum, err := s.drill.Summary(r.Context(), u.ID, s.Now())
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if sum.Topics == nil {
		sum.Topics = []drill.TopicStat{}
	}
	writeJSON(w, http.StatusOK, sum)
}
