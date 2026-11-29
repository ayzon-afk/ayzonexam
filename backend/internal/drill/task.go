package drill

import (
	"math/rand/v2"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Виды заданий; чередуются по номеру в дне (Build).
const (
	KindFix    = "fix"    // исправь предложение: поле с ошибочной фразой, ученик правит
	KindChoice = "choice" // выбери правильный вариант из 3–4
	KindGap    = "gap"    // вставь пропущенное слово
)

var kinds = []string{KindFix, KindChoice, KindGap}

// Task — задание, как его видит ученик. Answer уходит ему только после ответа.
type Task struct {
	Kind    string   `json:"kind"`
	Text    string   `json:"text"`    // fix — фраза с ошибкой; gap — правильная фраза с «____»
	Wrong   string   `json:"wrong"`   // gap и choice — как было (подсказка); fix — пусто
	Options []string `json:"options"` // choice — варианты
	Answer  string   `json:"-"`
}

const gapMark = "____"

// maxFixWords — длиннее фразу на телефоне не исправить: такое задание станет выбором или пропуском.
const maxFixWords = 30

// Build — задание n-го номера дня из пары «было → стало». Вид — по кругу fix, choice, gap; если этот вид из
// пары не собрать (нет коротких вариантов, нечего пропустить), берётся следующий. seed — порядок вариантов.
func Build(n int, wrong, right, topic string, seed uint64) Task {
	q, f := tokens(wrong), tokens(right)
	regs := diff(q, f)
	for i := range kinds {
		switch kinds[(n+i)%len(kinds)] {
		case KindFix:
			if len(words(q)) <= maxFixWords {
				return Task{Kind: KindFix, Text: wrong, Answer: right, Options: []string{}}
			}
		case KindChoice:
			if opts := options(wrong, right, q, f, regs); len(opts) >= 3 {
				r := rand.New(rand.NewPCG(seed, uint64(n)))
				r.Shuffle(len(opts), func(i, j int) { opts[i], opts[j] = opts[j], opts[i] })
				return Task{Kind: KindChoice, Wrong: wrong, Options: opts, Answer: right}
			}
		case KindGap:
			if t, ok := gap(wrong, right, q, f, regs, topic); ok {
				return t
			}
		}
	}
	return Task{Kind: KindFix, Text: wrong, Answer: right, Options: []string{}}
}

// Замены для неверных вариантов: слово из набора меняется на другое из того же набора.
var swaps = [][]string{
	{"a", "an", "the", ""},
	{"in", "on", "at", "to", "for", "of", "with", "about", "from", "by"},
	{"is", "are", "was", "were"},
	{"has", "have", "had"},
	{"do", "does", "did"},
	{"don't", "doesn't", "didn't"},
}

// options — правильная фраза и до трёх неверных: как было, правильная с другим словом из набора и
// правильная, где исправлен не каждый участок.
func options(wrong, right string, q, f []token, regs []region) []string {
	out := []string{right}
	seen := map[string]bool{norm(right, true): true}
	add := func(s string) {
		if k := norm(s, true); s != "" && !seen[k] && len(out) < 4 {
			seen[k] = true
			out = append(out, s)
		}
	}
	add(wrong)
	for _, r := range regs {
		fixed, was := spanText(right, f, r.fs, r.fe), strings.ToLower(spanText(wrong, q, r.qs, r.qe))
		for _, sw := range swaps {
			if !inSwap(sw, strings.ToLower(fixed)) && !inSwap(sw, was) {
				continue
			}
			for _, alt := range sw {
				if alt != strings.ToLower(fixed) && alt != was {
					add(replace(right, f, r, alt))
				}
			}
		}
	}
	if len(regs) > 1 {
		for _, r := range regs {
			add(replace(right, f, r, spanText(wrong, q, r.qs, r.qe)))
		}
	}
	return out
}

func inSwap(sw []string, w string) bool {
	for _, s := range sw {
		if s == w {
			return true
		}
	}
	return false
}

// gap — правильная фраза с пропуском на месте исправленного участка в 1–2 слова; лучше — участка своей темы.
func gap(wrong, right string, q, f []token, regs []region, topic string) (Task, bool) {
	pick := -1
	for i, r := range regs {
		n := r.fe - r.fs
		if n < 1 || n > 2 || len(words(f[r.fs:r.fe])) != n {
			continue
		}
		if pick < 0 || regionTopic(q, f, r) == topic {
			pick = i
		}
	}
	if pick < 0 {
		return Task{}, false
	}
	r := regs[pick]
	start, end := f[r.fs].start, f[r.fe-1].end
	return Task{Kind: KindGap, Text: right[:start] + gapMark + right[end:], Wrong: wrong, Answer: right[start:end], Options: []string{}}, true
}

func spanText(s string, ts []token, from, to int) string {
	if from >= to {
		return ""
	}
	return s[ts[from].start:ts[to-1].end]
}

// replace — правильная фраза s, где участок r заменён на alt ("" — участок убран).
func replace(s string, f []token, r region, alt string) string {
	var start, end int
	switch {
	case r.fs < r.fe:
		start, end = f[r.fs].start, f[r.fe-1].end
	case r.fs < len(f):
		start, end = f[r.fs].start, f[r.fs].start
	default:
		start, end = len(s), len(s)
	}
	head, tail := s[:start], s[end:]
	switch {
	case alt == "":
		if strings.HasPrefix(tail, " ") {
			tail = tail[1:]
		} else {
			head = strings.TrimSuffix(head, " ")
		}
	case start == end:
		if tail != "" && !strings.HasPrefix(tail, " ") && isWordStart(alt) {
			alt += " "
		}
		if head != "" && !strings.HasSuffix(head, " ") && isWordStart(alt) {
			alt = " " + alt
		}
	}
	out := head + alt + tail
	if start == 0 {
		out = sentenceStart(out, s)
	}
	return out
}

func isWordStart(s string) bool {
	r, _ := utf8.DecodeRuneInString(s)
	return unicode.IsLetter(r) || unicode.IsDigit(r)
}

// sentenceStart: начало изменилось — заглавная буква как у исходной фразы, бывшее первое слово — строчной
// (кроме «I»): «Life is…» → «The life is…».
func sentenceStart(out, orig string) string {
	first, _ := utf8.DecodeRuneInString(orig)
	if !unicode.IsUpper(first) {
		return out
	}
	head, rest, ok := strings.Cut(out, " ")
	if ok {
		origFirst, _, _ := strings.Cut(orig, " ")
		if strings.HasPrefix(rest, origFirst) && origFirst != "I" && !strings.HasPrefix(origFirst, "I'") {
			rest = lowerFirst(rest)
		}
		out = head + " " + rest
	}
	return upperFirst(out)
}

func upperFirst(s string) string {
	r, n := utf8.DecodeRuneInString(s)
	return string(unicode.ToUpper(r)) + s[n:]
}

func lowerFirst(s string) string {
	r, n := utf8.DecodeRuneInString(s)
	return string(unicode.ToLower(r)) + s[n:]
}

// Check — верен ли ответ: регистр, лишние пробелы и вид кавычек не важны; знаки препинания важны только в
// заданиях на пунктуацию.
func Check(answer, given, topic string) bool {
	keep := topic == Punctuation
	return norm(given, keep) != "" && norm(given, keep) == norm(answer, keep)
}

func norm(s string, keepPunct bool) string {
	s = strings.ToLower(strings.NewReplacer("’", "'", "‘", "'", "“", `"`, "”", `"`).Replace(s))
	var b strings.Builder
	for _, t := range tokens(s) {
		w := s[t.start:t.end]
		if !t.word() && (!keepPunct || w == `"`) {
			continue
		}
		if b.Len() > 0 && t.word() {
			b.WriteByte(' ')
		}
		b.WriteString(w)
	}
	return b.String()
}
