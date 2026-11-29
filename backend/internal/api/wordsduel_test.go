package api

import (
	"encoding/json"
	"fmt"
	"testing"
)

// Дуэль на словах: только другу; вопросы — сначала фразы, которые оба учили; значения — по-английски.
func TestWordsDuel(t *testing.T) {
	h := newHandler(t, Deps{})
	ctx := t.Context()
	a, b := initData(9901, ""), initData(9902, "")
	// Друзья — после принятой дуэли по ссылке.
	d := do(t, h, "POST", "/api/duels", a, `{}`)
	do(t, h, "POST", fmt.Sprintf("/api/duels/%v/play", d.body["id"]), b, "")
	var aid, bid int64
	pool.QueryRow(ctx, `SELECT id FROM users WHERE telegram_id = 9901`).Scan(&aid)
	pool.QueryRow(ctx, `SELECT id FROM users WHERE telegram_id = 9902`).Scan(&bid)

	shared := []string{"no cap", "I'm down", "lowkey", "my bad"}
	for _, p := range shared {
		for _, u := range []int64{aid, bid} {
			pool.Exec(ctx, `INSERT INTO slang_progress (user_id, slang_id, due_on) SELECT $1, id, '2026-11-16' FROM slang WHERE phrase = $2`, u, p)
		}
	}

	if r := do(t, h, "POST", "/api/duels", a, `{"mode":"words"}`); r.code != 400 {
		t.Fatalf("на словах — только другу: %d", r.code)
	}
	if r := do(t, h, "POST", "/api/duels", a, fmt.Sprintf(`{"friend_id":%d,"mode":"chess"}`, bid)); r.code != 400 {
		t.Fatalf("неизвестный режим: %d", r.code)
	}
	r := do(t, h, "POST", "/api/duels", a, fmt.Sprintf(`{"friend_id":%d,"mode":"words"}`, bid))
	if r.code != 200 || r.body["mode"] != "words" {
		t.Fatalf("вызов на словах: %d %s", r.code, r.raw)
	}
	var raw []byte
	pool.QueryRow(ctx, `SELECT questions FROM duels WHERE id = $1`, int64(r.body["id"].(float64))).Scan(&raw)
	var qs []struct {
		Q       string
		Options []string
		Answer  int
	}
	json.Unmarshal(raw, &qs)
	if len(qs) != 20 {
		t.Fatalf("вопросов %d", len(qs))
	}
	got := map[string]string{}
	for _, q := range qs {
		if len(q.Options) != 4 || q.Answer < 0 || q.Answer > 3 {
			t.Fatalf("вопрос: %+v", q)
		}
		got[q.Q] = q.Options[q.Answer]
	}
	for _, p := range shared {
		if got[p] == "" {
			t.Errorf("общей фразы %q нет в дуэли", p)
		}
	}
	if got["no cap"] != "no lie, for real" {
		t.Fatalf("значение по-английски: %q", got["no cap"])
	}
}
