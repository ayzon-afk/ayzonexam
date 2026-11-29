package api

import (
	"strings"
	"testing"
	"time"

	"ayzonexam/internal/ai"
	"ayzonexam/internal/bot"
	"ayzonexam/internal/speaking"
)

// Тренажёр Speaking в боте: /speaking → часть → вопрос банка → голосовое по этому вопросу → итог с разбором
// и кнопкой «Ещё вопрос»; Part 2 — минута подготовки и «Время!».
func TestBotSpeakingPractice(t *testing.T) {
	msg := &fakeBotAPI{next: 7000}
	h := newHandler(t, Deps{Msg: msg})
	ctx := t.Context()
	from := `"from":{"id":9987,"first_name":"Aziz","language_code":"ru"},"chat":{"id":9987,"type":"private"}`
	if !h.HandleUpdate(ctx, update(t, `{"message":{"message_id":1,`+from+`,"text":"/speaking"}}`)) {
		t.Fatal("/speaking не обработан")
	}
	if len(msg.sent) != 1 || len(msg.sent[0].buttons) != 1 || msg.sent[0].buttons[0][1].Data != "sp:2" {
		t.Fatalf("выбор части: %+v", msg.sent)
	}
	// Part 1 — вопрос сразу, бот ждёт голосовое по нему.
	h.HandleUpdate(ctx, update(t, `{"callback_query":{"id":"a","from":{"id":9987,"language_code":"ru"},"data":"sp:1"}}`))
	var state string
	pool.QueryRow(ctx, `SELECT bot_state FROM users WHERE telegram_id = 9987`).Scan(&state)
	if !strings.HasPrefix(state, "speaking:") || !strings.Contains(strings.Join(msg.users, "|"), "speaking.ask") {
		t.Fatalf("вопрос Part 1: состояние %q, сообщения %v", state, msg.users)
	}
	h.HandleUpdate(ctx, update(t, `{"message":{"message_id":2,`+from+`,"voice":{"file_id":"v","duration":50}}}`))
	var part int
	pool.QueryRow(ctx, `SELECT (c.questions->0->>'part')::int FROM speaking_checks c JOIN users u ON u.id = c.user_id
		WHERE u.telegram_id = 9987 AND c.source = 'bot'`).Scan(&part)
	if part != 1 {
		t.Fatalf("проверка не по вопросу Part 1: часть %d", part)
	}
	// Итог — с баллами критериев и кнопкой «Ещё вопрос» (ответ пришёл в бот). Очередь здесь не крутится: она
	// общая для всех тестов и доделала бы чужие проверки.
	res, _ := ai.Fake{}.GradeSpeaking(ctx, ai.SpeakingRequest{Questions: []ai.SpeakingQuestion{{Part: 1}}, Audio: []ai.Audio{{Data: webm}}})
	res.Mistakes = []ai.Mistake{{Quote: "I am agree", Fix: "I agree"}, {Quote: "", Fix: "x"}}
	rep := speaking.Report(6.5, res, true)
	if !rep.More || rep.FC == 0 || len(rep.Fixes) != 1 || speaking.Report(6.5, res, false).More {
		t.Fatalf("итог: %+v", rep)
	}
	text := bot.SpeakingText("ru", rep)
	if !strings.Contains(text, "Беглость") || !strings.Contains(text, "Произношение") {
		t.Fatalf("текст итога: %s", text)
	}

	// Part 2 — карточка, через время подготовки «Время! Говорите».
	prepTime = 50 * time.Millisecond
	defer func() { prepTime = time.Minute }()
	h.HandleUpdate(ctx, update(t, `{"callback_query":{"id":"b","from":{"id":9987,"language_code":"ru"},"data":"sp:2"}}`))
	deadline := time.Now().Add(3 * time.Second)
	for !strings.Contains(strings.Join(msg.usersCopy(), "|"), "speaking.go") {
		if time.Now().After(deadline) {
			t.Fatalf("нет «Время!»: %v", msg.usersCopy())
		}
		time.Sleep(20 * time.Millisecond)
	}
	if !strings.Contains(strings.Join(msg.usersCopy(), "|"), "speaking.card") {
		t.Fatal("нет карточки Part 2")
	}
}

func (f *fakeBotAPI) usersCopy() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]string(nil), f.users...)
}

// Короткий разбор: не длиннее сообщения Telegram, исправления «как сказал → как лучше».
func TestSpeakingText(t *testing.T) {
	r := &bot.SpeakingReport{Band: 6.5, FC: 7, LR: 6, GRA: 6, PR: 7, Summary: strings.Repeat("Good. ", 1000),
		Fixes: [][2]string{{"I am agree", "I agree"}}}
	text := bot.SpeakingText("en", r)
	if n := len([]rune(text)); n > 4096 {
		t.Fatalf("длина %d", n)
	}
	r.Summary = "Clear answer."
	text = bot.SpeakingText("en", r)
	if !strings.Contains(text, "band 6.5") || !strings.Contains(text, "❌ I am agree\n✅ I agree") {
		t.Fatalf("текст: %s", text)
	}
}
