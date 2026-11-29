package drill

import (
	"strings"
	"testing"
	"time"
)

func TestClassify(t *testing.T) {
	cases := []struct{ quote, fix, want string }{
		{"In nowadays the technology are developing very fast", "Nowadays, technology is developing very fast", Agreement},
		{"She is best student in our class.", "She is the best student in our class.", Articles},
		{"I want to become a engineer.", "I want to become an engineer.", Articles},
		{"It depends of the weather.", "It depends on the weather.", Prepositions},
		{"We discussed about the problem.", "We discussed the problem.", Prepositions},
		{"I have seen him yesterday.", "I saw him yesterday.", Tenses},
		{"Yesterday I go to the cinema.", "Yesterday I went to the cinema.", Tenses},
		{"Last year she visit her grandmother.", "Last year she visited her grandmother.", Tenses},
		{"He go to school by bus.", "He goes to school by bus.", Agreement},
		{"My friends lives in Samarkand.", "My friends live in Samarkand.", Agreement},
		{"She don't like coffee.", "She doesn’t like coffee.", Agreement},
		{"I have two brother.", "I have two brothers.", Plurals},
		{"It is one of the best city in the world.", "It is one of the best cities in the world.", Plurals},
		{"Can you tell me where is the station?", "Can you tell me where the station is?", WordOrder},
		{"Although it was raining, but we went out.", "Although it was raining, we went out.", Linking},
		{"I recieved a letter.", "I received a letter.", Spelling},
		{"I did a mistake.", "I made a mistake.", Vocabulary},
		{"The film was very bored.", "The film was very boring.", Vocabulary},
		{"However I disagree.", "However, I disagree.", Punctuation},
		{"Same text.", "same text", ""},
	}
	for _, c := range cases {
		if got := Classify(c.quote, c.fix); got != c.want {
			t.Errorf("%q → %q: %q, ждали %q", c.quote, c.fix, got, c.want)
		}
	}
}

func TestBuildKinds(t *testing.T) {
	wrong, right := "Technology are changing our lives.", "Technology is changing our lives."
	fix := Build(0, wrong, right, Agreement, 1)
	if fix.Kind != KindFix || fix.Text != wrong || fix.Answer != right {
		t.Fatalf("исправь: %+v", fix)
	}
	choice := Build(1, wrong, right, Agreement, 1)
	if choice.Kind != KindChoice || len(choice.Options) < 3 || len(choice.Options) > 4 || !has(choice.Options, right) || !has(choice.Options, wrong) {
		t.Fatalf("выбор: %+v", choice)
	}
	gap := Build(2, wrong, right, Agreement, 1)
	if gap.Kind != KindGap || gap.Text != "Technology ____ changing our lives." || gap.Answer != "is" || gap.Wrong != wrong {
		t.Fatalf("пропуск: %+v", gap)
	}
	// Слово убрано — пропуска нет, вместо него выбор.
	if g := Build(2, "The life is full of surprises.", "Life is full of surprises.", Articles, 1); g.Kind == KindGap {
		t.Fatalf("пропуск на месте убранного слова: %+v", g)
	}
	// Вариант с артиклем в начале фразы — с заглавной, бывшее первое слово — строчной.
	c := Build(1, "Sun rises in the east.", "The sun rises in the east.", Articles, 3)
	for _, o := range c.Options {
		if o != strings.ToUpper(o[:1])+o[1:] || strings.Contains(o, " Sun") {
			t.Fatalf("варианты: %q", c.Options)
		}
	}
}

func TestCheck(t *testing.T) {
	if !Check("Nowadays, technology is developing.", "nowadays technology is developing", Agreement) {
		t.Fatal("регистр и запятые не важны")
	}
	if Check("However, I disagree.", "However I disagree.", Punctuation) {
		t.Fatal("в пунктуации запятая важна")
	}
	if !Check("She doesn't like coffee.", "She doesn’t like coffee", Agreement) {
		t.Fatal("вид апострофа не важен")
	}
	if Check("is", "  ", Agreement) {
		t.Fatal("пустой ответ — неверно")
	}
}

func TestNext(t *testing.T) {
	day := time.Date(2026, 11, 29, 0, 0, 0, 0, time.UTC)
	streak, due, learned := Next(0, true, day)
	if streak != 1 || due != day.AddDate(0, 0, 3) || learned {
		t.Fatalf("1-й верный: %d %v %v", streak, due, learned)
	}
	streak, due, _ = Next(streak, true, day)
	if streak != 2 || due != day.AddDate(0, 0, 7) {
		t.Fatalf("2-й верный: %d %v", streak, due)
	}
	if _, _, learned = Next(streak, true, day); !learned {
		t.Fatal("3 верных подряд — выучена")
	}
	if streak, due, _ = Next(2, false, day); streak != 0 || due != day.AddDate(0, 0, 1) {
		t.Fatalf("ошибся: %d %v", streak, due)
	}
}

func TestCount(t *testing.T) {
	today := time.Date(2026, 11, 29, 0, 0, 0, 0, time.UTC)
	d := func(n int) string { return key(today.AddDate(0, 0, -n)) }
	// Сегодня ещё не сделано — серия от вчера; замороженный день не прибавляет и не рвёт.
	days := map[string]string{d(1): "done", d(2): "frozen", d(3): "done", d(5): "done"}
	if n, ok := Count(days, today); n != 2 || ok {
		t.Fatalf("серия %d, сегодня %v", n, ok)
	}
	days[d(0)] = "done"
	if n, ok := Count(days, today); n != 3 || !ok {
		t.Fatalf("с сегодняшним: %d %v", n, ok)
	}
	if n, _ := Count(map[string]string{d(2): "done"}, today); n != 0 {
		t.Fatal("вчера пропущено — серии нет")
	}
}

func TestDay(t *testing.T) {
	// 20:30 UTC — уже следующий день в Ташкенте.
	if d := Day(time.Date(2026, 11, 29, 20, 30, 0, 0, time.UTC)); d.Format(time.DateOnly) != "2026-11-30" {
		t.Fatal(d)
	}
}

func has(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}
