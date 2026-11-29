package api

import (
	"context"
	"strconv"
	"strings"
	"time"

	"ayzonexam/internal/bot"
	"ayzonexam/internal/users"
)

// Тренажёр Speaking в боте: /speaking или «Ещё вопрос» → часть → случайный вопрос банка → ответ голосовым
// (botVoice по состоянию speaking:<id>) → итог с разбором и снова «Ещё вопрос».

// prepTime — подготовка к карточке Part 2, как на экзамене (тест ставит короче).
var prepTime = time.Minute

func (s *Server) speakingPick(ctx context.Context, u users.User) {
	buttons := [][]bot.Button{{{Text: "Part 1", Data: "sp:1"}, {Text: "Part 2", Data: "sp:2"}, {Text: "Part 3", Data: "sp:3"}}}
	if _, err := s.Msg.Send(ctx, u.TelegramID, bot.T(u.Lang, "speaking.pick"), buttons); err != nil {
		s.Log.Warn("бот: выбор части Speaking не отправлен", "err", err)
	}
}

// speakingCallback — кнопки тренажёра: sp:1…sp:3 — вопрос этой части, sp:more — снова выбор части.
func (s *Server) speakingCallback(ctx context.Context, c *bot.Callback) {
	if err := s.Msg.AnswerCallback(ctx, c.ID, ""); err != nil {
		s.Log.Warn("бот: callback без ответа", "err", err)
	}
	usr, err := s.botUser(ctx, &c.From)
	if err != nil {
		s.Log.Error("бот: ученик не найден", "err", err)
		return
	}
	if usr.BlockedAt != nil {
		return
	}
	if c.Data == "sp:more" {
		s.speakingPick(ctx, usr)
		return
	}
	part, _ := strconv.Atoi(strings.TrimPrefix(c.Data, "sp:"))
	if part < 1 || part > 3 {
		return
	}
	list, err := s.speaking.Random(ctx, part, 1)
	if err != nil || len(list) == 0 {
		if err != nil {
			s.Log.Error("бот: вопрос Speaking не выбран", "err", err)
		}
		s.say(ctx, usr.TelegramID, usr.Lang, "speaking.noquestions", nil, "-")
		return
	}
	q := list[0]
	state := "speaking:" + strconv.FormatInt(q.ID, 10)
	s.setState(ctx, usr, state)
	if part != 2 {
		s.say(ctx, usr.TelegramID, usr.Lang, "speaking.ask", map[string]string{"q": q.Text}, "-")
		return
	}
	s.say(ctx, usr.TelegramID, usr.Lang, "speaking.card", map[string]string{"q": q.Text}, "-")
	// Через минуту — «Время! Говорите», если ученик ещё не ответил и не взял другой вопрос. Сервер
	// перезапустился за эту минуту — напоминания не будет, ответить можно и без него.
	tgID := usr.TelegramID
	time.AfterFunc(prepTime, func() {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		u, err := s.Users.ByTelegram(ctx, tgID)
		if err == nil && u.BotState == state {
			s.say(ctx, u.TelegramID, u.Lang, "speaking.go", nil, "-")
		}
	})
}
