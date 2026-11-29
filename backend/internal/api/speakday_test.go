package api

import (
	"fmt"
	"strings"
	"testing"
	"time"
)

// Speaking дня: вопрос Part 1 и живая фраза в утреннем сообщении; «Ответить голосом» — бот ждёт голосовое по
// этому вопросу, как после /speaking; того, кто пишет в поддержку, не перебивает.
func TestSpeakingOfDay(t *testing.T) {
	c := &clock{t: time.Date(2026, 12, 25, 4, 30, 0, 0, time.UTC)} // 09:30 по Ташкенту, свой день рассылки
	msg := &fakeBotAPI{}
	h := newHandler(t, Deps{Now: c.now, Msg: msg})
	ctx := t.Context()
	const tg, busy = 9701, 9702
	for _, id := range []int64{tg, busy} {
		do(t, h, "PATCH", "/api/me", initDataAt(id, c.now()), `{"goal_band":7,"onboarded":true}`)
	}
	if err := h.SendDaily(ctx); err != nil {
		t.Fatal(err)
	}
	var mine *sentMsg
	for i := range msg.sent {
		if msg.sent[i].chat == tg {
			mine = &msg.sent[i]
		}
	}
	if mine == nil || !strings.Contains(mine.text, "Speaking дня: ") || !strings.Contains(mine.text, "Попробуй в ответе: «") {
		t.Fatalf("утро: %+v", mine)
	}
	data := ""
	for _, row := range mine.buttons {
		if strings.HasPrefix(row[0].Data, "sd:") {
			data = row[0].Data
		}
	}
	var part int
	pool.QueryRow(ctx, `SELECT part FROM speaking_questions WHERE id = $1`, strings.TrimPrefix(data, "sd:")).Scan(&part)
	if part != 1 {
		t.Fatalf("кнопка ответа: %q, часть %d", data, part)
	}
	press := func(who int64, d string) {
		h.HandleUpdate(ctx, update(t, fmt.Sprintf(`{"callback_query":{"id":"cb","data":%q,"from":{"id":%d,"first_name":"A"}}}`, d, who)))
	}
	state := func(who int64) string {
		var s string
		pool.QueryRow(ctx, `SELECT bot_state FROM users WHERE telegram_id = $1`, who).Scan(&s)
		return s
	}
	press(tg, "sd:999999")
	if state(tg) != "" {
		t.Fatal("чужой вопрос не принимается")
	}
	press(tg, data)
	if state(tg) != "speaking:"+strings.TrimPrefix(data, "sd:") || !strings.Contains(strings.Join(msg.usersCopy(), "|"), fmt.Sprintf("%d:speaking.ask", tg)) {
		t.Fatalf("ждём голосовое: %q %v", state(tg), msg.usersCopy())
	}
	pool.Exec(ctx, `UPDATE users SET bot_state = 'help' WHERE telegram_id = $1`, busy)
	press(busy, data)
	if state(busy) != "help" {
		t.Fatal("поддержку не перебиваем")
	}
}
