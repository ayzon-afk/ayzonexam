package drill

import (
	"slices"
	"strings"
)

// Темы ошибок. Порядок — кто побеждает при равенстве: грамматика раньше лексики и пунктуации.
const (
	Agreement    = "agreement"    // согласование подлежащего и сказуемого
	Tenses       = "tenses"       // времена и формы глагола
	Articles     = "articles"     // a, an, the
	Prepositions = "prepositions" // предлоги
	Plurals      = "plurals"      // единственное и множественное число
	WordOrder    = "word_order"   // порядок слов
	Linking      = "linking"      // связки: however, although, but…
	Spelling     = "spelling"     // орфография
	Vocabulary   = "vocabulary"   // выбор слова
	Punctuation  = "punctuation"  // запятые и знаки
)

var Topics = []string{Agreement, Tenses, Articles, Prepositions, Plurals, WordOrder, Linking, Spelling, Vocabulary, Punctuation}

func set(words ...string) map[string]bool {
	m := make(map[string]bool, len(words))
	for _, w := range words {
		m[w] = true
	}
	return m
}

var (
	articleSet = set("a", "an", "the")
	prepSet    = set("in", "on", "at", "to", "for", "of", "with", "by", "from", "about", "into", "onto", "over", "under",
		"during", "through", "between", "among", "towards", "toward", "within", "without", "against", "upon")
	linkSet = set("however", "but", "although", "though", "despite", "moreover", "furthermore", "therefore", "so",
		"because", "since", "while", "whereas", "and", "also", "besides", "nevertheless", "thus", "yet", "firstly",
		"secondly", "finally", "even")
	auxSet = set("will", "would", "have", "has", "had", "been", "be", "being", "am", "is", "are", "was", "were",
		"did", "does", "do", "going", "shall")
	// Пары, где выбор зависит от подлежащего.
	agreePairs = [][2]string{{"is", "are"}, {"was", "were"}, {"has", "have"}, {"does", "do"}, {"doesn't", "don't"},
		{"isn't", "aren't"}, {"wasn't", "weren't"}, {"hasn't", "haven't"}, {"am", "is"}, {"am", "are"}}
	pronounSet = set("he", "she", "it", "everyone", "everybody", "someone", "nobody", "this", "that")
	countSet   = set("many", "several", "few", "two", "three", "four", "five", "ten", "these", "those", "various",
		"both", "some", "all", "most", "other", "lots", "different")
	degreeSet = set("very", "so", "too", "really", "quite", "extremely", "more", "most", "less")
)

// Неправильные глаголы: формы одного глагола — ошибка времени, а не выбора слова.
var irregular = func() map[string]int {
	forms := [][]string{
		{"go", "goes", "went", "gone"}, {"see", "sees", "saw", "seen"}, {"come", "comes", "came"},
		{"take", "takes", "took", "taken"}, {"have", "has", "had"}, {"do", "does", "did", "done"},
		{"make", "makes", "made"}, {"write", "writes", "wrote", "written"}, {"buy", "buys", "bought"},
		{"think", "thinks", "thought"}, {"get", "gets", "got", "gotten"}, {"give", "gives", "gave", "given"},
		{"know", "knows", "knew", "known"}, {"begin", "begins", "began", "begun"}, {"eat", "eats", "ate", "eaten"},
		{"speak", "speaks", "spoke", "spoken"}, {"find", "finds", "found"}, {"tell", "tells", "told"},
		{"say", "says", "said"}, {"leave", "leaves", "left"}, {"meet", "meets", "met"}, {"feel", "feels", "felt"},
		{"become", "becomes", "became"}, {"bring", "brings", "brought"}, {"teach", "teaches", "taught"},
		{"grow", "grows", "grew", "grown"}, {"choose", "chooses", "chose", "chosen"}, {"spend", "spends", "spent"},
		{"build", "builds", "built"}, {"keep", "keeps", "kept"}, {"lose", "loses", "lost"}, {"pay", "pays", "paid"},
		{"run", "runs", "ran"}, {"swim", "swims", "swam", "swum"}, {"drive", "drives", "drove", "driven"},
		{"fall", "falls", "fell", "fallen"}, {"forget", "forgets", "forgot", "forgotten"}, {"be", "was", "were", "been"},
	}
	m := map[string]int{}
	for i, f := range forms {
		for _, w := range f {
			if _, ok := m[w]; !ok {
				m[w] = i + 1
			}
		}
	}
	return m
}()

// Classify — тема ошибки по паре «как написал → как правильно». "" — фразы не различаются.
func Classify(quote, fix string) string {
	q, f := tokens(quote), tokens(fix)
	// Точка в конце: AI часто цитирует кусок без неё — это не ошибка ученика.
	regs := slices.DeleteFunc(diff(q, f), func(r region) bool {
		return r.qe == len(q) && r.fe == len(f) && endOnly(q[r.qs:r.qe]) && endOnly(f[r.fs:r.fe])
	})
	if len(regs) == 0 {
		return ""
	}
	qw, fw := words(q), words(f)
	if len(qw) == len(fw) && !slices.Equal(qw, fw) {
		a, b := slices.Clone(qw), slices.Clone(fw)
		slices.Sort(a)
		slices.Sort(b)
		if slices.Equal(a, b) {
			return WordOrder
		}
	}
	count := map[string]int{}
	for _, r := range regs {
		count[regionTopic(q, f, r)]++
	}
	best, most := Punctuation, 0
	for _, t := range Topics {
		if t != Punctuation && count[t] > most {
			best, most = t, count[t]
		}
	}
	return best
}

func regionTopic(q, f []token, r region) string {
	minus, plus := words(q[r.qs:r.qe]), words(f[r.fs:r.fe])
	all := append(slices.Clone(minus), plus...)
	switch {
	case len(all) == 0:
		return Punctuation
	case within(all, articleSet):
		return Articles
	case within(all, prepSet):
		return Prepositions
	case within(all, linkSet):
		return Linking
	}
	if len(minus) == 1 && len(plus) == 1 {
		a, b := minus[0], plus[0]
		for _, p := range agreePairs {
			if a == p[0] && b == p[1] || a == p[1] && b == p[0] {
				return Agreement
			}
		}
		if plural(a, b) || plural(b, a) {
			return pluralTopic(q, f, r)
		}
		if ia, ib := irregular[a], irregular[b]; ia != 0 && ia == ib {
			return Tenses
		}
		if sameStem(a, b) {
			if r.fs > 0 && degreeSet[f[r.fs-1].low] {
				return Vocabulary // very bored → very boring: прилагательное, не время
			}
			return Tenses
		}
		if len(a) >= 4 && len(b) >= 4 && distance(a, b) <= 2 {
			return Spelling
		}
		return Vocabulary
	}
	for _, w := range all {
		if auxSet[w] {
			return Tenses
		}
	}
	return Vocabulary
}

func endOnly(ts []token) bool {
	for _, t := range ts {
		if t.low != "." && t.low != "!" && t.low != "?" {
			return false
		}
	}
	return true
}

func within(ws []string, s map[string]bool) bool {
	for _, w := range ws {
		if !s[w] {
			return false
		}
	}
	return true
}

// plural: many — без -s; one → ones, city → cities, childrens → children (лишнее -s тоже ошибка числа).
func plural(one, many string) bool {
	return many == one+"s" || many == one+"es" ||
		strings.HasSuffix(one, "y") && many == one[:len(one)-1]+"ies"
}

// pluralTopic: «-s» после he/she/it или после подлежащего во множественном — согласование, иначе — число.
func pluralTopic(q, f []token, r region) string {
	prev := ""
	if r.fs > 0 {
		prev = f[r.fs-1].low
	} else if r.qs > 0 {
		prev = q[r.qs-1].low
	}
	switch {
	case countSet[prev] || articleSet[prev]:
		return Plurals
	case pronounSet[prev] || len(prev) > 3 && strings.HasSuffix(prev, "s") && !strings.HasSuffix(prev, "ss"):
		return Agreement
	}
	return Plurals
}

// sameStem: visit → visited, play → playing — одна основа, разные окончания глагола.
func sameStem(a, b string) bool {
	stem := func(w string) string {
		for _, end := range []string{"ing", "ed", "es", "s"} {
			if s, ok := strings.CutSuffix(w, end); ok && len(s) >= 3 {
				return strings.TrimSuffix(s, "e")
			}
		}
		return strings.TrimSuffix(w, "e")
	}
	return a != b && stem(a) == stem(b)
}

// distance — расстояние Левенштейна: сколько букв поменять, чтобы из a получилось b.
func distance(a, b string) int {
	ra, rb := []rune(a), []rune(b)
	prev := make([]int, len(rb)+1)
	for j := range prev {
		prev[j] = j
	}
	for i := 1; i <= len(ra); i++ {
		cur := make([]int, len(rb)+1)
		cur[0] = i
		for j := 1; j <= len(rb); j++ {
			cost := 1
			if ra[i-1] == rb[j-1] {
				cost = 0
			}
			cur[j] = min(prev[j]+1, cur[j-1]+1, prev[j-1]+cost)
		}
		prev = cur
	}
	return prev[len(rb)]
}
