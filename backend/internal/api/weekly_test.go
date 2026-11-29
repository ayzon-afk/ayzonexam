package api

import (
	"fmt"
	"strings"
	"testing"
	"time"
)

// Недельный отчёт: в воскресенье в 20:00 — итоги недели вместо вечернего напоминания (оно — строкой в отчёте);
// кто за неделю не занимался, ничего не получает.
func TestWeeklyReport(t *testing.T) {
	ctx := t.Context()
	// Суббота 02.01.2027, полдень по Ташкенту: A делает все 5 заданий дня.
	c := &clock{t: time.Date(2027, 1, 2, 7, 0, 0, 0, time.UTC)}
	msg := &fakeBotAPI{}
	h := newHandler(t, Deps{Now: c.now, Msg: msg})
	const a, b = 9801, 9802
	for _, tg := range []int64{a, b} {
		do(t, h, "PATCH", "/api/me", initDataAt(tg, c.now()), `{"goal_band":7,"onboarded":true}`)
	}
	var uid int64
	pool.QueryRow(ctx, `SELECT id FROM users WHERE telegram_id = $1`, a).Scan(&uid)
	auth := initDataAt(a, c.now())
	do(t, h, "GET", "/api/drill", auth, "")
	for i := 1; i <= 5; i++ {
		do(t, h, "POST", fmt.Sprintf("/api/drill/%d/answer", i), auth, `{"answer":"x"}`)
	}
	// Writing две недели назад (TA и GRA 5) и в пятницу (6); одна фраза выучена на неделе.
	ins := `INSERT INTO writing_checks (user_id, task, essay, words, source, lang, status, band, ta, cc, lr, gra, run_after, created_at, finished_at)
		VALUES ($1, 'task2', 'e', 250, 'text', 'ru', 'done', $2, $3, $3, $3, $3, $4, $4, $4)`
	for _, w := range []struct {
		score int
		at    time.Time
	}{{5, time.Date(2026, 12, 20, 7, 0, 0, 0, time.UTC)}, {6, time.Date(2027, 1, 1, 7, 0, 0, 0, time.UTC)}} {
		if _, err := pool.Exec(ctx, ins, uid, float64(w.score), w.score, w.at); err != nil {
			t.Fatal(err)
		}
	}
	pool.Exec(ctx, `INSERT INTO slang_progress (user_id, slang_id, streak, due_on, learned_on) SELECT $1, min(id), 3, '2027-01-01', '2027-01-01' FROM slang`, uid)

	// Воскресенье 03.01.2027, 20:30 по Ташкенту.
	c.add(24*time.Hour + 8*time.Hour + 30*time.Minute)
	if err := h.SendEvening(ctx); err != nil {
		t.Fatal(err)
	}
	var text string
	for _, m := range msg.sent {
		switch m.chat {
		case a:
			text = m.text
		case b:
			t.Fatalf("без занятий за неделю отчёт не нужен: %q", m.text)
		}
	}
	for _, want := range []string{"Итоги недели", "Занимался дней: 2 из 7", "Заданий тренажёра: 5", "Writing: TA 5.0 → 6.0", "GRA 5.0 → 6.0",
		"Новых фраз выучено: 1", "Серия: 1 дн.", "Сегодня осталось заданий: 5"} {
		if !strings.Contains(text, want) {
			t.Errorf("в отчёте нет %q:\n%s", want, text)
		}
	}
	n := len(msg.sent)
	if h.SendEvening(ctx); len(msg.sent) != n {
		t.Fatal("второй раз за вечер не шлём")
	}
}
