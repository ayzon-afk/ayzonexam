-- «Как говорят американцы» (DECISIONS 2026-11-29): живые слова и фразы американского разговорного языка —
-- для понимания и живой речи; в Writing на IELTS их не используют (пометка на каждой карточке). speaking — фраза
-- уместна на Speaking (Part 1). Произношение озвучивается Gemini при первом нажатии и хранится в media (audio_id).

CREATE TABLE slang (
    id       bigserial PRIMARY KEY,
    phrase   text    NOT NULL UNIQUE,
    kind     text    NOT NULL CHECK (kind IN ('slang', 'colloquial')),
    level    text    NOT NULL CHECK (level IN ('A2', 'B1', 'B2')),
    topic    text    NOT NULL CHECK (topic IN ('greetings', 'fillers', 'reactions', 'agree', 'feelings', 'plans', 'people', 'everyday')),
    speaking boolean NOT NULL DEFAULT false,
    meaning  jsonb   NOT NULL, -- перевод: {"ru": …, "uz": …, "en": …}
    usage    jsonb   NOT NULL, -- когда говорят: {"ru": …, "uz": …, "en": …}
    dialog   text    NOT NULL, -- пример: «A: …» и «B: …» по строкам
    audio_id bigint  REFERENCES media (id) ON DELETE SET NULL,
    active   boolean NOT NULL DEFAULT true
);

-- Повторение фраз по расписанию 1–3–7 (drill.Next): фраза попадает сюда бонусным заданием дня или кнопкой
-- «Повторять» на карточке.
CREATE TABLE slang_progress (
    user_id    bigint      NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    slang_id   bigint      NOT NULL REFERENCES slang (id) ON DELETE CASCADE,
    streak     smallint    NOT NULL DEFAULT 0,
    due_on     date        NOT NULL,
    learned_on date,
    created_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (user_id, slang_id)
);

CREATE INDEX slang_progress_due ON slang_progress (user_id, due_on) WHERE learned_on IS NULL;

-- Бонусное 6-е задание дня — фраза из этого раздела.
ALTER TABLE drill_tasks ADD COLUMN slang_id bigint REFERENCES slang (id) ON DELETE SET NULL;

INSERT INTO slang (phrase, kind, level, topic, speaking, meaning, usage, dialog) VALUES
('wassup', 'slang', 'A2', 'greetings', false,
  jsonb_build_object('ru', 'как дела? чё как?', 'uz', 'qalaysan? nima gap?', 'en', 'what''s up? how are you?'),
  jsonb_build_object('ru', 'Приветствие друзьям, очень неформально', 'uz', 'Do‘stlar bilan juda norasmiy salomlashish', 'en', 'Very casual greeting with friends'),
  'A: Wassup, man?
B: Not much, just chilling.'),
('what''s up?', 'colloquial', 'A2', 'greetings', false,
  jsonb_build_object('ru', 'как дела? что нового?', 'uz', 'nima gap? qalaysan?', 'en', 'how are you? what''s new?'),
  jsonb_build_object('ru', 'Приветствие знакомым', 'uz', 'Tanishlar bilan salomlashish', 'en', 'Casual greeting'),
  'A: Hey, what''s up?
B: Nothing much. You?'),
('hey', 'colloquial', 'A2', 'greetings', true,
  jsonb_build_object('ru', 'привет', 'uz', 'salom', 'en', 'hi'),
  jsonb_build_object('ru', 'Привет знакомому человеку', 'uz', 'Tanish odamga salom', 'en', 'Casual hello'),
  'A: Hey, Sara!
B: Oh, hey! How are you?'),
('long time no see', 'colloquial', 'A2', 'greetings', false,
  jsonb_build_object('ru', 'сто лет не виделись', 'uz', 'ko‘rishmaganimizga ancha bo‘ldi', 'en', 'we haven''t met for a long time'),
  jsonb_build_object('ru', 'При встрече после долгого перерыва', 'uz', 'Uzoq vaqtdan keyin uchrashganda', 'en', 'When you meet after a long time'),
  'A: Long time no see! How have you been?
B: Great, thanks! Busy with exams.'),
('how''s it going?', 'colloquial', 'A2', 'greetings', false,
  jsonb_build_object('ru', 'как дела? как жизнь?', 'uz', 'ishlar qalay?', 'en', 'how are you?'),
  jsonb_build_object('ru', 'Дружеское «как дела»', 'uz', 'Do‘stona «ishlar qalay»', 'en', 'Friendly "how are you"'),
  'A: How''s it going?
B: Pretty good, thanks.'),
('what''s new?', 'colloquial', 'A2', 'greetings', false,
  jsonb_build_object('ru', 'что нового?', 'uz', 'nima yangiliklar?', 'en', 'any news?'),
  jsonb_build_object('ru', 'Спросить о новостях', 'uz', 'Yangiliklarni so‘rash', 'en', 'Asking for news'),
  'A: What''s new?
B: I got a new job!'),
('see ya', 'colloquial', 'A2', 'greetings', false,
  jsonb_build_object('ru', 'увидимся', 'uz', 'ko‘rishguncha', 'en', 'see you'),
  jsonb_build_object('ru', 'Прощание с друзьями', 'uz', 'Do‘stlar bilan xayrlashish', 'en', 'Saying bye to friends'),
  'A: I gotta go. See ya!
B: See ya tomorrow!'),
('catch you later', 'colloquial', 'B1', 'greetings', false,
  jsonb_build_object('ru', 'до скорого', 'uz', 'keyinroq ko‘rishamiz', 'en', 'see you later'),
  jsonb_build_object('ru', 'Прощание, когда скоро увидитесь', 'uz', 'Tez orada ko‘rishadiganda xayrlashish', 'en', 'Bye, when you''ll meet again soon'),
  'A: I have class now.
B: Okay, catch you later!'),
('take care', 'colloquial', 'A2', 'greetings', false,
  jsonb_build_object('ru', 'береги себя', 'uz', 'o‘zingni ehtiyot qil', 'en', 'look after yourself'),
  jsonb_build_object('ru', 'Тёплое прощание', 'uz', 'Iliq xayrlashuv', 'en', 'Warm goodbye'),
  'A: Bye, Mom!
B: Take care, sweetie.'),
('yo', 'slang', 'B1', 'greetings', false,
  jsonb_build_object('ru', 'эй, привет', 'uz', 'hey, salom', 'en', 'hey'),
  jsonb_build_object('ru', 'Очень неформально, среди своих', 'uz', 'Juda norasmiy, o‘zaro', 'en', 'Very casual, among friends'),
  'A: Yo, Mike! Over here!
B: Yo! What''s good?'),
('what''s good?', 'slang', 'B1', 'greetings', false,
  jsonb_build_object('ru', 'как жизнь?', 'uz', 'nima gap?', 'en', 'how are things?'),
  jsonb_build_object('ru', 'Приветствие у молодёжи', 'uz', 'Yoshlar orasida salomlashish', 'en', 'Greeting among young people'),
  'A: What''s good, bro?
B: All good, man.'),
('I''m good', 'colloquial', 'A2', 'greetings', true,
  jsonb_build_object('ru', 'у меня всё хорошо', 'uz', 'yaxshiman', 'en', 'I''m fine'),
  jsonb_build_object('ru', 'Ответ на «как дела»', 'uz', '«Qalaysan»ga javob', 'en', 'Reply to "how are you"'),
  'A: How are you?
B: I''m good, thanks. And you?'),
('not much', 'colloquial', 'A2', 'greetings', false,
  jsonb_build_object('ru', 'да ничего особенного', 'uz', 'hech narsa, o‘zim', 'en', 'nothing special'),
  jsonb_build_object('ru', 'Ответ на «what''s up?»', 'uz', '«What''s up?»ga javob', 'en', 'Reply to "what''s up?"'),
  'A: What''s up?
B: Not much. Just studying.'),
('nice to meet you', 'colloquial', 'A2', 'greetings', true,
  jsonb_build_object('ru', 'приятно познакомиться', 'uz', 'tanishganimdan xursandman', 'en', 'pleased to meet you'),
  jsonb_build_object('ru', 'При знакомстве', 'uz', 'Tanishganda', 'en', 'When you meet someone new'),
  'A: I''m Jake.
B: Nice to meet you, Jake. I''m Aziz.'),
('gotta go', 'colloquial', 'A2', 'greetings', false,
  jsonb_build_object('ru', 'мне пора', 'uz', 'ketishim kerak', 'en', 'I have to go'),
  jsonb_build_object('ru', 'Когда нужно уходить', 'uz', 'Ketish kerak bo‘lganda', 'en', 'When you need to leave'),
  'A: Gotta go, my bus is here.
B: Okay, bye!'),
('hey there', 'colloquial', 'A2', 'greetings', false,
  jsonb_build_object('ru', 'привет (дружелюбно)', 'uz', 'salom (samimiy)', 'en', 'hello'),
  jsonb_build_object('ru', 'Дружелюбное приветствие', 'uz', 'Samimiy salom', 'en', 'Friendly hello'),
  'A: Hey there! Need any help?
B: Just looking, thanks.'),
('like', 'colloquial', 'A2', 'fillers', false,
  jsonb_build_object('ru', 'типа, как бы', 'uz', 'go‘yo, masalan', 'en', 'kind of; for example'),
  jsonb_build_object('ru', 'Слово-пауза в живой речи', 'uz', 'Jonli nutqdagi to‘ldiruvchi so‘z', 'en', 'Filler word in speech'),
  'A: How was the party?
B: It was, like, really crowded.'),
('you know', 'colloquial', 'A2', 'fillers', true,
  jsonb_build_object('ru', 'ну, знаешь', 'uz', 'bilasanmi', 'en', 'as you know'),
  jsonb_build_object('ru', 'Пауза, чтобы подумать', 'uz', 'O‘ylab olish uchun pauza', 'en', 'Filler while thinking'),
  'A: Why do you like it?
B: It''s, you know, relaxing.'),
('I mean', 'colloquial', 'B1', 'fillers', true,
  jsonb_build_object('ru', 'то есть, я имею в виду', 'uz', 'ya’ni, demoqchimanki', 'en', 'what I mean is'),
  jsonb_build_object('ru', 'Чтобы уточнить мысль', 'uz', 'Fikrni aniqlashtirish uchun', 'en', 'To explain or correct yourself'),
  'A: Do you like the city?
B: Yeah. I mean, it''s noisy, but I love it.'),
('kinda', 'colloquial', 'A2', 'fillers', true,
  jsonb_build_object('ru', 'вроде, немного', 'uz', 'biroz, qandaydir', 'en', 'kind of; a bit'),
  jsonb_build_object('ru', 'Смягчить слово', 'uz', 'So‘zni yumshatish', 'en', 'To soften what you say'),
  'A: Are you tired?
B: Kinda. I slept late.'),
('sorta', 'colloquial', 'B1', 'fillers', false,
  jsonb_build_object('ru', 'типа, отчасти', 'uz', 'qisman, biroz', 'en', 'sort of; partly'),
  jsonb_build_object('ru', 'Когда «не совсем»', 'uz', '«Unchalik emas» deganda', 'en', 'When it''s "not exactly"'),
  'A: Do you understand it?
B: Sorta. Can you explain again?'),
('to be honest', 'colloquial', 'A2', 'fillers', true,
  jsonb_build_object('ru', 'честно говоря', 'uz', 'rostini aytsam', 'en', 'honestly'),
  jsonb_build_object('ru', 'Перед искренним мнением', 'uz', 'Samimiy fikrdan oldin', 'en', 'Before an honest opinion'),
  'A: Do you like jazz?
B: To be honest, not really.'),
('honestly', 'colloquial', 'A2', 'fillers', true,
  jsonb_build_object('ru', 'честно', 'uz', 'rostdan', 'en', 'truly; frankly'),
  jsonb_build_object('ru', 'Подчеркнуть искренность', 'uz', 'Samimiylikni ta’kidlash', 'en', 'To stress you''re sincere'),
  'A: Was it hard?
B: Honestly, it was easier than I thought.'),
('actually', 'colloquial', 'A2', 'fillers', true,
  jsonb_build_object('ru', 'вообще-то, на самом деле', 'uz', 'aslida', 'en', 'in fact'),
  jsonb_build_object('ru', 'Поправить или удивить', 'uz', 'Tuzatish yoki hayratlantirish uchun', 'en', 'To correct or surprise'),
  'A: You''re from Tashkent?
B: Actually, I''m from Bukhara.'),
('basically', 'colloquial', 'B1', 'fillers', true,
  jsonb_build_object('ru', 'короче, по сути', 'uz', 'qisqasi, aslida', 'en', 'in short'),
  jsonb_build_object('ru', 'Подвести итог', 'uz', 'Xulosa qilish uchun', 'en', 'To sum something up'),
  'A: What happened?
B: Basically, we missed the train.'),
('well', 'colloquial', 'A2', 'fillers', true,
  jsonb_build_object('ru', 'ну', 'uz', 'xo‘sh', 'en', 'um; so'),
  jsonb_build_object('ru', 'Начать ответ, подумать', 'uz', 'Javobni boshlash, o‘ylab olish', 'en', 'To start an answer'),
  'A: Do you cook?
B: Well, I can make eggs.'),
('I guess', 'colloquial', 'A2', 'fillers', true,
  jsonb_build_object('ru', 'наверное, пожалуй', 'uz', 'shekilli, menimcha', 'en', 'I suppose'),
  jsonb_build_object('ru', 'Неуверенное мнение', 'uz', 'Ishonchsiz fikr', 'en', 'A not-so-sure opinion'),
  'A: Is it a good idea?
B: I guess so.'),
('I''d say', 'colloquial', 'B1', 'fillers', true,
  jsonb_build_object('ru', 'я бы сказал', 'uz', 'men aytardimki', 'en', 'in my opinion'),
  jsonb_build_object('ru', 'Мягко дать оценку', 'uz', 'Yumshoq baho berish', 'en', 'To give an opinion gently'),
  'A: How long does it take?
B: I''d say about an hour.'),
('or something', 'colloquial', 'B1', 'fillers', false,
  jsonb_build_object('ru', 'или типа того', 'uz', 'yoki shunga o‘xshash', 'en', 'or something similar'),
  jsonb_build_object('ru', 'Когда точно не помнишь', 'uz', 'Aniq eslamaganda', 'en', 'When you''re not exact'),
  'A: Where''s he?
B: At the gym or something.'),
('and stuff', 'colloquial', 'B1', 'fillers', false,
  jsonb_build_object('ru', 'и всё такое', 'uz', 'va hokazo', 'en', 'and similar things'),
  jsonb_build_object('ru', 'Вместо «и так далее»', 'uz', '«Va hokazo» o‘rniga', 'en', 'Instead of "and so on"'),
  'A: What do you do on weekends?
B: Watch movies and stuff.'),
('stuff', 'colloquial', 'A2', 'fillers', false,
  jsonb_build_object('ru', 'вещи, всякое', 'uz', 'narsalar', 'en', 'things'),
  jsonb_build_object('ru', 'Вместо things', 'uz', 'Things o‘rniga', 'en', 'Instead of "things"'),
  'A: What''s in the bag?
B: Just some stuff for school.'),
('pretty', 'colloquial', 'A2', 'fillers', true,
  jsonb_build_object('ru', 'довольно', 'uz', 'ancha', 'en', 'quite; fairly'),
  jsonb_build_object('ru', 'Перед прилагательным: pretty good', 'uz', 'Sifatdan oldin: pretty good', 'en', 'Before adjectives: pretty good'),
  'A: How was the test?
B: Pretty easy, actually.'),
('super', 'colloquial', 'A2', 'fillers', false,
  jsonb_build_object('ru', 'очень, супер', 'uz', 'juda, o‘ta', 'en', 'very'),
  jsonb_build_object('ru', 'Вместо very', 'uz', 'Very o‘rniga', 'en', 'Instead of "very"'),
  'A: How''s the new phone?
B: Super fast!'),
('totally', 'colloquial', 'A2', 'fillers', false,
  jsonb_build_object('ru', 'полностью, абсолютно', 'uz', 'mutlaqo, butunlay', 'en', 'completely'),
  jsonb_build_object('ru', 'Сильное «да» или усиление', 'uz', 'Kuchli «ha» yoki kuchaytirish', 'en', 'Strong yes or "completely"'),
  'A: That was a great game!
B: Totally!'),
('literally', 'slang', 'B1', 'fillers', false,
  jsonb_build_object('ru', 'буквально, реально', 'uz', 'rostdan, tom ma’noda', 'en', 'really; truly'),
  jsonb_build_object('ru', 'Усиление, часто не буквально', 'uz', 'Kuchaytirish, ko‘pincha tom ma’noda emas', 'en', 'For emphasis, often not literal'),
  'A: Are you hungry?
B: I''m literally starving.'),
('so yeah', 'colloquial', 'B1', 'fillers', false,
  jsonb_build_object('ru', 'вот так вот', 'uz', 'xullas, shunaqa', 'en', 'so that''s it'),
  jsonb_build_object('ru', 'Закончить рассказ', 'uz', 'Hikoyani tugatish', 'en', 'To end a story'),
  'A: And then?
B: We went home. So yeah.'),
('no way!', 'colloquial', 'A2', 'reactions', false,
  jsonb_build_object('ru', 'да ладно! не может быть!', 'uz', 'bo‘lishi mumkin emas!', 'en', 'I can''t believe it!'),
  jsonb_build_object('ru', 'Удивление', 'uz', 'Hayratlanish', 'en', 'Surprise'),
  'A: I won the contest!
B: No way! Congrats!'),
('for real?', 'slang', 'A2', 'reactions', false,
  jsonb_build_object('ru', 'серьёзно? правда?', 'uz', 'rostdanmi?', 'en', 'really?'),
  jsonb_build_object('ru', 'Переспросить, удивившись', 'uz', 'Hayron bo‘lib qayta so‘rash', 'en', 'Asking if it''s true'),
  'A: The test is cancelled.
B: For real?'),
('seriously?', 'colloquial', 'A2', 'reactions', false,
  jsonb_build_object('ru', 'серьёзно?', 'uz', 'jiddiymi?', 'en', 'really?'),
  jsonb_build_object('ru', 'Удивление или раздражение', 'uz', 'Hayrat yoki norozilik', 'en', 'Surprise or annoyance'),
  'A: The bus is late again.
B: Seriously?'),
('that''s sick!', 'slang', 'B1', 'reactions', false,
  jsonb_build_object('ru', 'это круто!', 'uz', 'zo‘r-ku!', 'en', 'that''s great!'),
  jsonb_build_object('ru', 'Восторг у молодёжи', 'uz', 'Yoshlarning hayajoni', 'en', 'Excitement among young people'),
  'A: I got tickets to the concert.
B: That''s sick!'),
('awesome', 'colloquial', 'A2', 'reactions', false,
  jsonb_build_object('ru', 'классно, отлично', 'uz', 'zo‘r, ajoyib', 'en', 'great'),
  jsonb_build_object('ru', 'Похвала, радость', 'uz', 'Maqtov, xursandlik', 'en', 'Praise, joy'),
  'A: We''re going to the beach.
B: Awesome!'),
('cool', 'colloquial', 'A2', 'reactions', true,
  jsonb_build_object('ru', 'круто; ладно', 'uz', 'zo‘r; mayli', 'en', 'nice; okay'),
  jsonb_build_object('ru', 'Одобрение или «ок»', 'uz', 'Ma’qullash yoki «xo‘p»', 'en', 'Approval or "okay"'),
  'A: Let''s meet at six.
B: Cool.'),
('dope', 'slang', 'B1', 'reactions', false,
  jsonb_build_object('ru', 'крутой, классный', 'uz', 'zo‘r, ajoyib', 'en', 'very good'),
  jsonb_build_object('ru', 'Похвала, сленг', 'uz', 'Maqtov, sleng', 'en', 'Praise, slang'),
  'A: Check out my new shoes.
B: Dope!'),
('lit', 'slang', 'B2', 'reactions', false,
  jsonb_build_object('ru', 'огонь, очень весело', 'uz', 'juda qiziqarli', 'en', 'exciting, fun'),
  jsonb_build_object('ru', 'Про вечеринку, событие', 'uz', 'Ziyofat, tadbir haqida', 'en', 'About a party or event'),
  'A: How was the party?
B: It was lit!'),
('that''s crazy', 'colloquial', 'B1', 'reactions', false,
  jsonb_build_object('ru', 'с ума сойти', 'uz', 'aqlga sig‘maydi', 'en', 'that''s unbelievable'),
  jsonb_build_object('ru', 'Сильное удивление', 'uz', 'Kuchli hayrat', 'en', 'Strong surprise'),
  'A: He ran 40 km today.
B: That''s crazy!'),
('oh my God', 'colloquial', 'A2', 'reactions', false,
  jsonb_build_object('ru', 'о боже', 'uz', 'voy xudoyim', 'en', 'wow'),
  jsonb_build_object('ru', 'Удивление, эмоции', 'uz', 'Hayrat, his-tuyg‘u', 'en', 'Surprise, emotion'),
  'A: I''m getting married!
B: Oh my God! Congrats!'),
('wow', 'colloquial', 'A2', 'reactions', true,
  jsonb_build_object('ru', 'ого', 'uz', 'voy', 'en', 'amazing'),
  jsonb_build_object('ru', 'Удивление', 'uz', 'Hayrat', 'en', 'Surprise'),
  'A: I scored 8.0.
B: Wow, well done!'),
('yikes', 'slang', 'B1', 'reactions', false,
  jsonb_build_object('ru', 'ой, жуть', 'uz', 'voy, dahshat', 'en', 'oh no'),
  jsonb_build_object('ru', 'Неловкость, испуг', 'uz', 'Noqulaylik, qo‘rquv', 'en', 'Embarrassment or fear'),
  'A: I called my teacher "Mom".
B: Yikes!'),
('oops', 'colloquial', 'A2', 'reactions', false,
  jsonb_build_object('ru', 'упс, ой', 'uz', 'voy', 'en', 'a small mistake'),
  jsonb_build_object('ru', 'Маленькая ошибка', 'uz', 'Kichik xato', 'en', 'Small mistake'),
  'A: You dropped your pen.
B: Oops, thanks.'),
('my bad', 'slang', 'A2', 'reactions', false,
  jsonb_build_object('ru', 'моя вина, сорри', 'uz', 'aybim, kechir', 'en', 'my mistake'),
  jsonb_build_object('ru', 'Легко признать вину', 'uz', 'Aybni yengil tan olish', 'en', 'Casually admit a mistake'),
  'A: You took my seat.
B: Oh, my bad!'),
('no big deal', 'colloquial', 'A2', 'reactions', false,
  jsonb_build_object('ru', 'ничего страшного', 'uz', 'hechqisi yo‘q', 'en', 'it''s not important'),
  jsonb_build_object('ru', 'Успокоить', 'uz', 'Tinchlantirish', 'en', 'To say it''s okay'),
  'A: Sorry I''m late.
B: No big deal.'),
('that sucks', 'slang', 'B1', 'reactions', false,
  jsonb_build_object('ru', 'отстой, жаль', 'uz', 'yomon bo‘pti', 'en', 'that''s bad'),
  jsonb_build_object('ru', 'Сочувствие плохой новости', 'uz', 'Yomon xabarga hamdardlik', 'en', 'Sympathy for bad news'),
  'A: I lost my phone.
B: Oh, that sucks.'),
('bummer', 'slang', 'B1', 'reactions', false,
  jsonb_build_object('ru', 'облом, обидно', 'uz', 'attang, afsus', 'en', 'that''s disappointing'),
  jsonb_build_object('ru', 'Мелкое разочарование', 'uz', 'Kichik hafsalasizlik', 'en', 'Small disappointment'),
  'A: The café is closed.
B: Bummer.'),
('I can''t even', 'slang', 'B2', 'reactions', false,
  jsonb_build_object('ru', 'у меня нет слов', 'uz', 'gapirishga so‘z yo‘q', 'en', 'I''m too emotional to react'),
  jsonb_build_object('ru', 'Сильные эмоции, шутливо', 'uz', 'Kuchli his, hazil bilan', 'en', 'Strong emotion, jokingly'),
  'A: Look at this cute puppy!
B: I can''t even!'),
('fair enough', 'colloquial', 'B1', 'reactions', true,
  jsonb_build_object('ru', 'справедливо, понятно', 'uz', 'to‘g‘ri, tushunarli', 'en', 'that''s reasonable'),
  jsonb_build_object('ru', 'Принять довод', 'uz', 'Dalilni qabul qilish', 'en', 'To accept a point'),
  'A: I can''t come, I''m sick.
B: Fair enough.'),
('good for you', 'colloquial', 'A2', 'reactions', false,
  jsonb_build_object('ru', 'молодец, рад за тебя', 'uz', 'barakalla, xursandman', 'en', 'I''m happy for you'),
  jsonb_build_object('ru', 'Похвалить друга', 'uz', 'Do‘stni maqtash', 'en', 'Praising a friend'),
  'A: I passed my driving test!
B: Good for you!'),
('nice', 'colloquial', 'A2', 'reactions', true,
  jsonb_build_object('ru', 'классно', 'uz', 'zo‘r', 'en', 'good'),
  jsonb_build_object('ru', 'Короткое одобрение', 'uz', 'Qisqa ma’qullash', 'en', 'Short approval'),
  'A: I finished my essay.
B: Nice!'),
('whatever', 'colloquial', 'B1', 'reactions', false,
  jsonb_build_object('ru', 'без разницы, всё равно', 'uz', 'baribir', 'en', 'I don''t care'),
  jsonb_build_object('ru', 'Безразличие (может звучать грубо)', 'uz', 'Befarqlik (qo‘pol eshitilishi mumkin)', 'en', 'Not caring (can sound rude)'),
  'A: Pizza or burgers?
B: Whatever. You choose.'),
('yeah', 'colloquial', 'A2', 'agree', true,
  jsonb_build_object('ru', 'да', 'uz', 'ha', 'en', 'yes'),
  jsonb_build_object('ru', 'Обычное «да» в разговоре', 'uz', 'Suhbatdagi oddiy «ha»', 'en', 'Everyday "yes"'),
  'A: Are you coming tonight?
B: Yeah, I''ll be there at eight.'),
('no cap', 'slang', 'B2', 'agree', false,
  jsonb_build_object('ru', 'без шуток, реально', 'uz', 'hazilsiz, rostdan', 'en', 'no lie, for real'),
  jsonb_build_object('ru', 'Молодёжный сленг: «я не вру»', 'uz', 'Yoshlar slengi: «yolg‘on emas»', 'en', 'Youth slang: "I''m not lying"'),
  'A: This is the best burger ever, no cap.
B: For real, it''s amazing.'),
('I''m down', 'slang', 'B1', 'agree', false,
  jsonb_build_object('ru', 'я в деле, я за', 'uz', 'men tayyorman, qo‘shilaman', 'en', 'I''m in'),
  jsonb_build_object('ru', 'Согласиться на план', 'uz', 'Rejaga rozi bo‘lish', 'en', 'Agreeing to a plan'),
  'A: Wanna get pizza later?
B: I''m down.'),
('sure', 'colloquial', 'A2', 'agree', true,
  jsonb_build_object('ru', 'конечно', 'uz', 'albatta', 'en', 'of course'),
  jsonb_build_object('ru', 'Вежливое согласие', 'uz', 'Muloyim rozilik', 'en', 'Polite yes'),
  'A: Can you help me?
B: Sure!'),
('sure thing', 'colloquial', 'A2', 'agree', false,
  jsonb_build_object('ru', 'без проблем', 'uz', 'albatta, bemalol', 'en', 'of course'),
  jsonb_build_object('ru', 'Охотно согласиться', 'uz', 'Bajonidil rozi bo‘lish', 'en', 'Happily agree'),
  'A: Can I borrow your charger?
B: Sure thing.'),
('yep', 'colloquial', 'A2', 'agree', false,
  jsonb_build_object('ru', 'ага', 'uz', 'ha', 'en', 'yes'),
  jsonb_build_object('ru', 'Короткое «да»', 'uz', 'Qisqa «ha»', 'en', 'Short "yes"'),
  'A: Ready?
B: Yep, let''s go.'),
('nope', 'colloquial', 'A2', 'agree', false,
  jsonb_build_object('ru', 'неа', 'uz', 'yo‘q', 'en', 'no'),
  jsonb_build_object('ru', 'Короткое «нет»', 'uz', 'Qisqa «yo‘q»', 'en', 'Short "no"'),
  'A: Did you see my keys?
B: Nope.'),
('nah', 'slang', 'A2', 'agree', false,
  jsonb_build_object('ru', 'не, неа', 'uz', 'yo‘q-e', 'en', 'no'),
  jsonb_build_object('ru', 'Неформальное «нет»', 'uz', 'Norasmiy «yo‘q»', 'en', 'Informal "no"'),
  'A: Want some coffee?
B: Nah, I''m good.'),
('totally agree', 'colloquial', 'A2', 'agree', true,
  jsonb_build_object('ru', 'полностью согласен', 'uz', 'to‘liq qo‘shilaman', 'en', 'I agree completely'),
  jsonb_build_object('ru', 'Сильное согласие', 'uz', 'Kuchli rozilik', 'en', 'Strong agreement'),
  'A: This city needs more parks.
B: Totally agree.'),
('you got it', 'colloquial', 'A2', 'agree', false,
  jsonb_build_object('ru', 'понял, сделаю', 'uz', 'xo‘p, bo‘ladi', 'en', 'okay, I''ll do it'),
  jsonb_build_object('ru', 'Ответ на просьбу', 'uz', 'Iltimosga javob', 'en', 'Answer to a request'),
  'A: Two coffees, please.
B: You got it.'),
('deal', 'colloquial', 'A2', 'agree', false,
  jsonb_build_object('ru', 'договорились', 'uz', 'kelishdik', 'en', 'agreed'),
  jsonb_build_object('ru', 'Принять предложение', 'uz', 'Taklifni qabul qilish', 'en', 'Accepting an offer'),
  'A: I''ll cook, you wash up.
B: Deal!'),
('fine by me', 'colloquial', 'B1', 'agree', false,
  jsonb_build_object('ru', 'я не против', 'uz', 'men qarshi emasman', 'en', 'I''m okay with it'),
  jsonb_build_object('ru', 'Согласие без возражений', 'uz', 'E’tirozsiz rozilik', 'en', 'Agree with no problem'),
  'A: Can we leave at five?
B: Fine by me.'),
('I''m in', 'colloquial', 'A2', 'agree', false,
  jsonb_build_object('ru', 'я с вами', 'uz', 'men ham qo‘shilaman', 'en', 'count me in'),
  jsonb_build_object('ru', 'Присоединиться к плану', 'uz', 'Rejaga qo‘shilish', 'en', 'To join a plan'),
  'A: We''re playing football. Join us?
B: I''m in!'),
('count me in', 'colloquial', 'B1', 'agree', false,
  jsonb_build_object('ru', 'я в деле, записывай меня', 'uz', 'meni ham qo‘sh', 'en', 'include me'),
  jsonb_build_object('ru', 'Присоединиться к плану', 'uz', 'Rejaga qo‘shilish', 'en', 'To join a plan'),
  'A: Movie night on Friday?
B: Count me in.'),
('count me out', 'colloquial', 'B1', 'agree', false,
  jsonb_build_object('ru', 'я пас', 'uz', 'menga hisoblama', 'en', 'don''t include me'),
  jsonb_build_object('ru', 'Отказаться от плана', 'uz', 'Rejadan voz kechish', 'en', 'To say no to a plan'),
  'A: Hiking at 5 a.m.?
B: Count me out.'),
('not really', 'colloquial', 'A2', 'agree', true,
  jsonb_build_object('ru', 'не особо', 'uz', 'unchalik emas', 'en', 'not much; no'),
  jsonb_build_object('ru', 'Мягкое «нет»', 'uz', 'Yumshoq «yo‘q»', 'en', 'Soft "no"'),
  'A: Do you like horror films?
B: Not really.'),
('I don''t think so', 'colloquial', 'A2', 'agree', true,
  jsonb_build_object('ru', 'вряд ли, не думаю', 'uz', 'unday deb o‘ylamayman', 'en', 'probably not'),
  jsonb_build_object('ru', 'Вежливое несогласие', 'uz', 'Muloyim norozilik', 'en', 'Polite disagreement'),
  'A: Is it going to rain?
B: I don''t think so.'),
('you''re right', 'colloquial', 'A2', 'agree', true,
  jsonb_build_object('ru', 'ты прав', 'uz', 'haqsan', 'en', 'that''s correct'),
  jsonb_build_object('ru', 'Признать правоту', 'uz', 'Haqlikni tan olish', 'en', 'To agree someone is right'),
  'A: We should leave now.
B: You''re right.'),
('exactly', 'colloquial', 'A2', 'agree', true,
  jsonb_build_object('ru', 'вот именно', 'uz', 'aynan', 'en', 'that''s right'),
  jsonb_build_object('ru', 'Сильное согласие', 'uz', 'Kuchli rozilik', 'en', 'Strong agreement'),
  'A: So we need more practice?
B: Exactly.'),
('I hear you', 'colloquial', 'B2', 'agree', false,
  jsonb_build_object('ru', 'понимаю тебя', 'uz', 'seni tushunaman', 'en', 'I understand you'),
  jsonb_build_object('ru', 'Показать понимание', 'uz', 'Tushunishni bildirish', 'en', 'To show you understand'),
  'A: I''m so tired of this.
B: I hear you.'),
('same', 'slang', 'A2', 'agree', false,
  jsonb_build_object('ru', 'у меня так же', 'uz', 'menda ham', 'en', 'me too'),
  jsonb_build_object('ru', 'Короткое «я тоже»', 'uz', 'Qisqa «men ham»', 'en', 'Short "me too"'),
  'A: I''m so hungry.
B: Same.'),
('same here', 'colloquial', 'A2', 'agree', true,
  jsonb_build_object('ru', 'я тоже', 'uz', 'men ham', 'en', 'me too'),
  jsonb_build_object('ru', 'Согласие: у меня то же самое', 'uz', 'Rozilik: menda ham shunday', 'en', 'Me too'),
  'A: I love summer.
B: Same here.'),
('tell me about it', 'colloquial', 'B1', 'agree', false,
  jsonb_build_object('ru', 'и не говори', 'uz', 'gapirma, bilaman', 'en', 'I know exactly'),
  jsonb_build_object('ru', 'Согласие с жалобой', 'uz', 'Shikoyatga qo‘shilish', 'en', 'Agreeing with a complaint'),
  'A: This traffic is terrible.
B: Tell me about it.'),
('chill', 'slang', 'A2', 'feelings', false,
  jsonb_build_object('ru', 'спокойный; отдыхать', 'uz', 'xotirjam; dam olmoq', 'en', 'relaxed; to relax'),
  jsonb_build_object('ru', 'Про спокойствие, отдых', 'uz', 'Xotirjamlik, dam olish haqida', 'en', 'About being relaxed'),
  'A: What are you doing?
B: Just chilling at home.'),
('chill out', 'slang', 'B1', 'feelings', false,
  jsonb_build_object('ru', 'остынь, успокойся', 'uz', 'tinchlan', 'en', 'calm down'),
  jsonb_build_object('ru', 'Успокоить друга', 'uz', 'Do‘stni tinchlantirish', 'en', 'To calm a friend'),
  'A: I can''t find my passport!
B: Chill out, it''s in your bag.'),
('lowkey', 'slang', 'B2', 'feelings', false,
  jsonb_build_object('ru', 'немного, по секрету', 'uz', 'sal-pal, yashirincha', 'en', 'a little, secretly'),
  jsonb_build_object('ru', 'Тихо признаться в чём-то', 'uz', 'Biror narsani sekin tan olish', 'en', 'To quietly admit something'),
  'A: Do you like this song?
B: Lowkey, yeah. It''s catchy.'),
('highkey', 'slang', 'B2', 'feelings', false,
  jsonb_build_object('ru', 'очень, открыто', 'uz', 'juda, ochiqchasiga', 'en', 'openly, very much'),
  jsonb_build_object('ru', 'Сильно и не скрывая', 'uz', 'Kuchli va yashirmasdan', 'en', 'Strongly and openly'),
  'A: Are you excited?
B: Highkey excited!'),
('stressed out', 'colloquial', 'B1', 'feelings', true,
  jsonb_build_object('ru', 'в стрессе', 'uz', 'stressda, asabiy', 'en', 'very worried'),
  jsonb_build_object('ru', 'Когда много давления', 'uz', 'Bosim ko‘p bo‘lganda', 'en', 'Under a lot of pressure'),
  'A: You look tired.
B: I''m stressed out about exams.'),
('freaking out', 'slang', 'B1', 'feelings', false,
  jsonb_build_object('ru', 'в панике, психую', 'uz', 'vahimaga tushyapman', 'en', 'very anxious'),
  jsonb_build_object('ru', 'Сильное волнение', 'uz', 'Kuchli hayajon', 'en', 'Very nervous or scared'),
  'A: The interview is tomorrow.
B: I''m freaking out!'),
('I''m beat', 'slang', 'B1', 'feelings', false,
  jsonb_build_object('ru', 'я без сил', 'uz', 'charchab ketdim', 'en', 'I''m very tired'),
  jsonb_build_object('ru', 'Сильная усталость', 'uz', 'Qattiq charchoq', 'en', 'Very tired'),
  'A: Wanna go out?
B: No, I''m beat.'),
('I''m starving', 'colloquial', 'A2', 'feelings', false,
  jsonb_build_object('ru', 'умираю с голоду', 'uz', 'qornim juda och', 'en', 'I''m very hungry'),
  jsonb_build_object('ru', 'Сильный голод', 'uz', 'Kuchli ochlik', 'en', 'Very hungry'),
  'A: Lunch?
B: Yes, I''m starving!'),
('pumped', 'slang', 'B1', 'feelings', false,
  jsonb_build_object('ru', 'в восторге, заряжен', 'uz', 'juda hayajonda', 'en', 'very excited'),
  jsonb_build_object('ru', 'Перед событием', 'uz', 'Tadbirdan oldin', 'en', 'Before an event'),
  'A: Ready for the game?
B: I''m so pumped!'),
('bored to death', 'colloquial', 'B1', 'feelings', false,
  jsonb_build_object('ru', 'умираю от скуки', 'uz', 'zerikib o‘lyapman', 'en', 'very bored'),
  jsonb_build_object('ru', 'Сильная скука', 'uz', 'Qattiq zerikish', 'en', 'Very bored'),
  'A: How''s the lecture?
B: I''m bored to death.'),
('over it', 'slang', 'B1', 'feelings', false,
  jsonb_build_object('ru', 'надоело, уже всё равно', 'uz', 'jonimga tegdi', 'en', 'tired of it'),
  jsonb_build_object('ru', 'Когда что-то надоело', 'uz', 'Biror narsa jonga tekkanda', 'en', 'When you''re tired of something'),
  'A: Still upset about the test?
B: Nah, I''m over it.'),
('feeling blue', 'colloquial', 'B2', 'feelings', false,
  jsonb_build_object('ru', 'грустный', 'uz', 'kayfiyatim yo‘q', 'en', 'sad'),
  jsonb_build_object('ru', 'Грусть', 'uz', 'G‘amginlik', 'en', 'Sadness'),
  'A: Why so quiet?
B: Just feeling blue today.'),
('on cloud nine', 'colloquial', 'B2', 'feelings', false,
  jsonb_build_object('ru', 'на седьмом небе', 'uz', 'boshim osmonga yetdi', 'en', 'very happy'),
  jsonb_build_object('ru', 'Огромная радость', 'uz', 'Katta xursandlik', 'en', 'Very happy'),
  'A: You got the scholarship?
B: Yes! I''m on cloud nine.'),
('I''m so done', 'slang', 'B1', 'feelings', false,
  jsonb_build_object('ru', 'с меня хватит', 'uz', 'bas, charchadim', 'en', 'I''ve had enough'),
  jsonb_build_object('ru', 'Когда устал от чего-то', 'uz', 'Biror narsadan charchaganda', 'en', 'Had enough of something'),
  'A: One more page?
B: No, I''m so done.'),
('vibe', 'slang', 'B1', 'feelings', false,
  jsonb_build_object('ru', 'атмосфера, настроение', 'uz', 'muhit, kayfiyat', 'en', 'feeling, atmosphere'),
  jsonb_build_object('ru', 'Про место, людей, музыку', 'uz', 'Joy, odamlar, musiqa haqida', 'en', 'About a place, people or music'),
  'A: How''s the café?
B: It has a great vibe.'),
('mood', 'slang', 'B2', 'feelings', false,
  jsonb_build_object('ru', 'это про меня', 'uz', 'xuddi men', 'en', 'that''s exactly how I feel'),
  jsonb_build_object('ru', 'Реакция на картинку или пост', 'uz', 'Rasm yoki postga munosabat', 'en', 'Reaction to a post'),
  'A: Look, a cat sleeping all day.
B: Mood.'),
('not gonna lie', 'slang', 'B1', 'feelings', false,
  jsonb_build_object('ru', 'не буду врать, честно', 'uz', 'yolg‘on aytmayman', 'en', 'honestly'),
  jsonb_build_object('ru', 'Перед честным признанием', 'uz', 'Samimiy e’tirofdan oldin', 'en', 'Before an honest confession'),
  'A: How was my cake?
B: Not gonna lie, it was a bit dry.'),
('I''m all ears', 'colloquial', 'B2', 'feelings', false,
  jsonb_build_object('ru', 'я весь внимание', 'uz', 'quloqim senda', 'en', 'I''m listening'),
  jsonb_build_object('ru', 'Готов слушать', 'uz', 'Tinglashga tayyor', 'en', 'Ready to listen'),
  'A: I have some news.
B: I''m all ears.'),
('gonna', 'colloquial', 'A2', 'plans', false,
  jsonb_build_object('ru', 'собираюсь', 'uz', '-moqchiman', 'en', 'going to'),
  jsonb_build_object('ru', 'Так в речи звучит going to', 'uz', 'Nutqda going to shunday eshitiladi', 'en', 'Spoken form of "going to"'),
  'A: What are you doing tonight?
B: I''m gonna watch a movie.'),
('wanna', 'colloquial', 'A2', 'plans', false,
  jsonb_build_object('ru', 'хочу; хочешь', 'uz', 'xohlayman; xohlaysanmi', 'en', 'want to'),
  jsonb_build_object('ru', 'Так в речи звучит want to', 'uz', 'Nutqda want to shunday eshitiladi', 'en', 'Spoken form of "want to"'),
  'A: Wanna grab lunch?
B: Sure!'),
('gotta', 'colloquial', 'A2', 'plans', false,
  jsonb_build_object('ru', 'надо, должен', 'uz', 'kerak', 'en', 'have got to'),
  jsonb_build_object('ru', 'Так в речи звучит have got to', 'uz', 'Nutqda have got to shunday eshitiladi', 'en', 'Spoken form of "have got to"'),
  'A: Let''s stay longer.
B: Sorry, I gotta go.'),
('hang out', 'colloquial', 'A2', 'plans', true,
  jsonb_build_object('ru', 'проводить время, тусоваться', 'uz', 'vaqt o‘tkazmoq', 'en', 'spend time together'),
  jsonb_build_object('ru', 'Провести время с друзьями', 'uz', 'Do‘stlar bilan vaqt o‘tkazish', 'en', 'Spend time with friends'),
  'A: What do you do on weekends?
B: I hang out with my friends.'),
('grab a bite', 'colloquial', 'B1', 'plans', false,
  jsonb_build_object('ru', 'перекусить', 'uz', 'biror narsa yeb olmoq', 'en', 'eat something quickly'),
  jsonb_build_object('ru', 'Быстро поесть', 'uz', 'Tez ovqatlanish', 'en', 'Eat quickly'),
  'A: Wanna grab a bite?
B: Yeah, I''m hungry.'),
('grab a coffee', 'colloquial', 'A2', 'plans', false,
  jsonb_build_object('ru', 'выпить кофе', 'uz', 'kofe ichib olmoq', 'en', 'have a coffee'),
  jsonb_build_object('ru', 'Встретиться за кофе', 'uz', 'Kofe ustida uchrashish', 'en', 'Meet for coffee'),
  'A: Let''s grab a coffee after class.
B: Sounds good.'),
('sounds good', 'colloquial', 'A2', 'plans', false,
  jsonb_build_object('ru', 'звучит хорошо, давай', 'uz', 'yaxshi, kelishdik', 'en', 'that''s a good plan'),
  jsonb_build_object('ru', 'Согласие на план', 'uz', 'Rejaga rozilik', 'en', 'Agree to a plan'),
  'A: Meet at 7?
B: Sounds good.'),
('let''s do it', 'colloquial', 'A2', 'plans', false,
  jsonb_build_object('ru', 'давай сделаем это', 'uz', 'qani, qildik', 'en', 'let''s start'),
  jsonb_build_object('ru', 'Энергичное согласие', 'uz', 'G‘ayratli rozilik', 'en', 'Energetic yes'),
  'A: Should we try the new café?
B: Let''s do it!'),
('what are you up to?', 'colloquial', 'B1', 'plans', false,
  jsonb_build_object('ru', 'чем занят?', 'uz', 'nima qilyapsan?', 'en', 'what are you doing?'),
  jsonb_build_object('ru', 'Спросить о планах', 'uz', 'Rejalar haqida so‘rash', 'en', 'Ask about plans'),
  'A: What are you up to this weekend?
B: Nothing special.'),
('rain check', 'colloquial', 'B2', 'plans', false,
  jsonb_build_object('ru', 'давай в другой раз', 'uz', 'boshqa safar', 'en', 'let''s do it another time'),
  jsonb_build_object('ru', 'Отложить приглашение', 'uz', 'Taklifni keyinga qoldirish', 'en', 'Postpone an invitation'),
  'A: Dinner tonight?
B: Can I take a rain check?'),
('hit the road', 'colloquial', 'B1', 'plans', false,
  jsonb_build_object('ru', 'отправляться в путь', 'uz', 'yo‘lga chiqmoq', 'en', 'leave'),
  jsonb_build_object('ru', 'Пора уходить или ехать', 'uz', 'Ketish vaqti', 'en', 'Time to leave'),
  'A: It''s late.
B: Yeah, let''s hit the road.'),
('hit the books', 'colloquial', 'B1', 'plans', true,
  jsonb_build_object('ru', 'засесть за учёбу', 'uz', 'darsga o‘tirmoq', 'en', 'study hard'),
  jsonb_build_object('ru', 'Серьёзно учиться', 'uz', 'Jiddiy o‘qish', 'en', 'Study seriously'),
  'A: Coming to the party?
B: No, I have to hit the books.'),
('hit the gym', 'colloquial', 'B1', 'plans', false,
  jsonb_build_object('ru', 'сходить в зал', 'uz', 'sport zalga bormoq', 'en', 'go to the gym'),
  jsonb_build_object('ru', 'Пойти тренироваться', 'uz', 'Mashg‘ulotga borish', 'en', 'Go to work out'),
  'A: Free after work?
B: I''m gonna hit the gym.'),
('let''s bounce', 'slang', 'B2', 'plans', false,
  jsonb_build_object('ru', 'погнали отсюда', 'uz', 'ketdik', 'en', 'let''s leave'),
  jsonb_build_object('ru', 'Уйти, сленг', 'uz', 'Ketish, sleng', 'en', 'Leave, slang'),
  'A: This party is boring.
B: Yeah, let''s bounce.'),
('I''m on my way', 'colloquial', 'A2', 'plans', false,
  jsonb_build_object('ru', 'я уже еду', 'uz', 'yo‘ldaman', 'en', 'I''m coming'),
  jsonb_build_object('ru', 'Сообщить, что едешь', 'uz', 'Kelayotganingni aytish', 'en', 'Say you''re coming'),
  'A: Where are you?
B: I''m on my way!'),
('running late', 'colloquial', 'B1', 'plans', false,
  jsonb_build_object('ru', 'опаздываю', 'uz', 'kechikyapman', 'en', 'I''m late'),
  jsonb_build_object('ru', 'Предупредить об опоздании', 'uz', 'Kechikishni ogohlantirish', 'en', 'Warn you''re late'),
  'A: Are you here?
B: Sorry, I''m running late.'),
('last minute', 'colloquial', 'B1', 'plans', true,
  jsonb_build_object('ru', 'в последний момент', 'uz', 'oxirgi daqiqada', 'en', 'very late, just in time'),
  jsonb_build_object('ru', 'Про срочные дела', 'uz', 'Shoshilinch ishlar haqida', 'en', 'About urgent things'),
  'A: Did you prepare?
B: No, I did it last minute.'),
('make it', 'colloquial', 'B1', 'plans', false,
  jsonb_build_object('ru', 'успеть, прийти', 'uz', 'ulgurmoq, kelmoq', 'en', 'arrive; attend'),
  jsonb_build_object('ru', 'Успеть или прийти', 'uz', 'Ulgurish yoki kelish', 'en', 'Arrive or attend'),
  'A: Can you come to my party?
B: Sorry, I can''t make it.'),
('dude', 'slang', 'A2', 'people', false,
  jsonb_build_object('ru', 'чувак', 'uz', 'oshna', 'en', 'man, friend'),
  jsonb_build_object('ru', 'Обращение к другу', 'uz', 'Do‘stga murojaat', 'en', 'Calling a friend'),
  'A: Dude, look at this!
B: Whoa, cool!'),
('bro', 'slang', 'A2', 'people', false,
  jsonb_build_object('ru', 'братан', 'uz', 'og‘ayni', 'en', 'brother, friend'),
  jsonb_build_object('ru', 'Обращение к другу', 'uz', 'Do‘stga murojaat', 'en', 'Calling a friend'),
  'A: Thanks, bro.
B: Anytime.'),
('buddy', 'colloquial', 'A2', 'people', false,
  jsonb_build_object('ru', 'приятель', 'uz', 'do‘stim', 'en', 'friend'),
  jsonb_build_object('ru', 'Дружеское обращение', 'uz', 'Do‘stona murojaat', 'en', 'Friendly way to call someone'),
  'A: Hey, buddy, how are you?
B: Good, man!'),
('guys', 'colloquial', 'A2', 'people', false,
  jsonb_build_object('ru', 'ребята', 'uz', 'bolalar, do‘stlar', 'en', 'everyone'),
  jsonb_build_object('ru', 'Обращение к группе (и к девушкам тоже)', 'uz', 'Guruhga murojaat (qizlarga ham)', 'en', 'Talking to a group (any gender)'),
  'A: Hey guys, dinner''s ready!
B: Coming!'),
('y''all', 'slang', 'B1', 'people', false,
  jsonb_build_object('ru', 'вы все', 'uz', 'hammangiz', 'en', 'you all'),
  jsonb_build_object('ru', 'Юг США: «вы все»', 'uz', 'AQSh janubi: «hammangiz»', 'en', 'Southern US: "you all"'),
  'A: Are y''all coming?
B: Yeah, wait for us!'),
('BFF', 'slang', 'B1', 'people', false,
  jsonb_build_object('ru', 'лучший друг навсегда', 'uz', 'eng yaqin do‘st', 'en', 'best friend forever'),
  jsonb_build_object('ru', 'Про лучшего друга', 'uz', 'Eng yaqin do‘st haqida', 'en', 'About a best friend'),
  'A: Who''s that?
B: That''s Lola, my BFF.'),
('bestie', 'slang', 'B1', 'people', false,
  jsonb_build_object('ru', 'лучший друг, лучшая подруга', 'uz', 'eng yaqin do‘st, dugona', 'en', 'best friend'),
  jsonb_build_object('ru', 'Ласково о лучшем друге', 'uz', 'Eng yaqin do‘st haqida mehr bilan', 'en', 'Sweet word for a best friend'),
  'A: Coffee, bestie?
B: Always!'),
('crush', 'slang', 'B1', 'people', false,
  jsonb_build_object('ru', 'симпатия, влюблённость', 'uz', 'yoqtirgan odam', 'en', 'someone you like romantically'),
  jsonb_build_object('ru', 'Тайная симпатия', 'uz', 'Yashirin yoqtirish', 'en', 'A secret romantic interest'),
  'A: Why are you smiling?
B: My crush texted me!'),
('squad', 'slang', 'B2', 'people', false,
  jsonb_build_object('ru', 'своя компания друзей', 'uz', 'do‘stlar davrasi', 'en', 'group of friends'),
  jsonb_build_object('ru', 'Своя компания', 'uz', 'O‘z davrang', 'en', 'Your group of friends'),
  'A: Who''s coming?
B: The whole squad!'),
('folks', 'colloquial', 'B1', 'people', false,
  jsonb_build_object('ru', 'родители; люди', 'uz', 'ota-onam; odamlar', 'en', 'parents; people'),
  jsonb_build_object('ru', 'Про родителей или людей', 'uz', 'Ota-ona yoki odamlar haqida', 'en', 'About parents or people'),
  'A: Where are you going?
B: To visit my folks.'),
('kid', 'colloquial', 'A2', 'people', true,
  jsonb_build_object('ru', 'ребёнок', 'uz', 'bola', 'en', 'child'),
  jsonb_build_object('ru', 'Разговорно о ребёнке', 'uz', 'Bola haqida so‘zlashuvda', 'en', 'Informal for "child"'),
  'A: How many kids do you have?
B: Two.'),
('roomie', 'slang', 'B1', 'people', false,
  jsonb_build_object('ru', 'сосед по комнате', 'uz', 'xonadosh', 'en', 'roommate'),
  jsonb_build_object('ru', 'Про соседа по жилью', 'uz', 'Xonadosh haqida', 'en', 'About a roommate'),
  'A: Who cooked?
B: My roomie did.'),
('newbie', 'colloquial', 'B1', 'people', false,
  jsonb_build_object('ru', 'новичок', 'uz', 'yangi boshlovchi', 'en', 'beginner'),
  jsonb_build_object('ru', 'Про новичка', 'uz', 'Yangi odam haqida', 'en', 'About a beginner'),
  'A: Can you help? I''m a newbie.
B: Sure, no problem.'),
('cool guy', 'colloquial', 'A2', 'people', false,
  jsonb_build_object('ru', 'классный парень', 'uz', 'zo‘r yigit', 'en', 'nice person'),
  jsonb_build_object('ru', 'Хорошо отозваться о человеке', 'uz', 'Odam haqida yaxshi fikr', 'en', 'Saying someone is nice'),
  'A: What''s your teacher like?
B: He''s a cool guy.'),
('be into', 'colloquial', 'B1', 'people', true,
  jsonb_build_object('ru', 'увлекаться, нравиться', 'uz', 'qiziqmoq, yoqtirmoq', 'en', 'to like; be interested in'),
  jsonb_build_object('ru', 'Про увлечения', 'uz', 'Qiziqishlar haqida', 'en', 'About hobbies'),
  'A: What music are you into?
B: I''m into hip-hop.'),
('a big fan of', 'colloquial', 'A2', 'people', true,
  jsonb_build_object('ru', 'большой поклонник', 'uz', 'katta muxlisi', 'en', 'really like'),
  jsonb_build_object('ru', 'Сказать, что очень нравится', 'uz', 'Juda yoqishini aytish', 'en', 'Say you really like something'),
  'A: Do you like football?
B: I''m a big fan of it.'),
('he''s into her', 'slang', 'B1', 'people', false,
  jsonb_build_object('ru', 'он на неё запал', 'uz', 'u qizni yoqtirib qolgan', 'en', 'he likes her'),
  jsonb_build_object('ru', 'Про симпатию', 'uz', 'Yoqtirish haqida', 'en', 'About liking someone'),
  'A: Why does he always sit next to her?
B: He''s into her.'),
('the boss', 'colloquial', 'A2', 'people', false,
  jsonb_build_object('ru', 'начальник', 'uz', 'boshliq', 'en', 'the manager'),
  jsonb_build_object('ru', 'Про руководителя', 'uz', 'Rahbar haqida', 'en', 'About your manager'),
  'A: Who decides?
B: The boss does.'),
('thanks a lot', 'colloquial', 'A2', 'everyday', false,
  jsonb_build_object('ru', 'спасибо большое', 'uz', 'katta rahmat', 'en', 'thank you very much'),
  jsonb_build_object('ru', 'Благодарность', 'uz', 'Minnatdorchilik', 'en', 'Thanks'),
  'A: Here''s your bag.
B: Thanks a lot!'),
('no worries', 'colloquial', 'A2', 'everyday', false,
  jsonb_build_object('ru', 'не за что, без проблем', 'uz', 'arzimaydi, hechqisi yo‘q', 'en', 'it''s okay'),
  jsonb_build_object('ru', 'Ответ на «спасибо» или «извини»', 'uz', '«Rahmat» yoki «kechir»ga javob', 'en', 'Reply to thanks or sorry'),
  'A: Sorry, I forgot.
B: No worries.'),
('anytime', 'colloquial', 'A2', 'everyday', false,
  jsonb_build_object('ru', 'обращайся', 'uz', 'har doim marhamat', 'en', 'you''re welcome'),
  jsonb_build_object('ru', 'Ответ на «спасибо»', 'uz', '«Rahmat»ga javob', 'en', 'Reply to thanks'),
  'A: Thanks for the help!
B: Anytime.'),
('you bet', 'colloquial', 'B1', 'everyday', false,
  jsonb_build_object('ru', 'ещё бы, конечно', 'uz', 'albatta-da', 'en', 'of course'),
  jsonb_build_object('ru', 'Охотное «да»', 'uz', 'Bajonidil «ha»', 'en', 'Enthusiastic yes'),
  'A: Are you coming?
B: You bet!'),
('my pleasure', 'colloquial', 'A2', 'everyday', false,
  jsonb_build_object('ru', 'с удовольствием', 'uz', 'mamnuniyat bilan', 'en', 'you''re welcome'),
  jsonb_build_object('ru', 'Вежливый ответ на «спасибо»', 'uz', '«Rahmat»ga muloyim javob', 'en', 'Polite reply to thanks'),
  'A: Thank you for dinner.
B: My pleasure.'),
('hold on', 'colloquial', 'A2', 'everyday', false,
  jsonb_build_object('ru', 'подожди', 'uz', 'kutib tur', 'en', 'wait'),
  jsonb_build_object('ru', 'Попросить подождать', 'uz', 'Kutib turishni so‘rash', 'en', 'Ask to wait'),
  'A: Are you ready?
B: Hold on, one sec.'),
('one sec', 'colloquial', 'A2', 'everyday', false,
  jsonb_build_object('ru', 'секунду', 'uz', 'bir soniya', 'en', 'one second'),
  jsonb_build_object('ru', 'Попросить подождать', 'uz', 'Kutishni so‘rash', 'en', 'Ask for a moment'),
  'A: Can we go?
B: One sec, I need my keys.'),
('my treat', 'colloquial', 'B1', 'everyday', false,
  jsonb_build_object('ru', 'я угощаю', 'uz', 'men mehmon qilaman', 'en', 'I''ll pay'),
  jsonb_build_object('ru', 'Предложить заплатить', 'uz', 'To‘lashni taklif qilish', 'en', 'Offer to pay'),
  'A: How much is it?
B: Don''t worry, my treat.'),
('it''s on me', 'colloquial', 'B1', 'everyday', false,
  jsonb_build_object('ru', 'я плачу', 'uz', 'men to‘layman', 'en', 'I''ll pay'),
  jsonb_build_object('ru', 'Угостить', 'uz', 'Mehmon qilish', 'en', 'Offer to pay'),
  'A: Let''s split the bill.
B: No, it''s on me.'),
('broke', 'slang', 'B1', 'everyday', false,
  jsonb_build_object('ru', 'на мели, без денег', 'uz', 'pulsiz qoldim', 'en', 'having no money'),
  jsonb_build_object('ru', 'Когда нет денег', 'uz', 'Pul yo‘q bo‘lganda', 'en', 'When you have no money'),
  'A: Wanna go shopping?
B: Can''t, I''m broke.'),
('bucks', 'slang', 'A2', 'everyday', false,
  jsonb_build_object('ru', 'баксы, доллары', 'uz', 'dollar', 'en', 'dollars'),
  jsonb_build_object('ru', 'Разговорно о долларах', 'uz', 'Dollar haqida so‘zlashuvda', 'en', 'Informal for dollars'),
  'A: How much was it?
B: Twenty bucks.'),
('a rip-off', 'slang', 'B1', 'everyday', false,
  jsonb_build_object('ru', 'грабёж, слишком дорого', 'uz', 'juda qimmat, shilish', 'en', 'too expensive'),
  jsonb_build_object('ru', 'Про завышенную цену', 'uz', 'Oshirilgan narx haqida', 'en', 'About a price that''s too high'),
  'A: This coffee is ten dollars!
B: What a rip-off.'),
('a steal', 'colloquial', 'B1', 'everyday', false,
  jsonb_build_object('ru', 'очень дёшево, даром', 'uz', 'juda arzon', 'en', 'a very good price'),
  jsonb_build_object('ru', 'Выгодная покупка', 'uz', 'Foydali xarid', 'en', 'A very cheap buy'),
  'A: Only five dollars?
B: Yeah, it''s a steal!'),
('I''m full', 'colloquial', 'A2', 'everyday', false,
  jsonb_build_object('ru', 'я наелся', 'uz', 'to‘ydim', 'en', 'I ate enough'),
  jsonb_build_object('ru', 'После еды', 'uz', 'Ovqatdan keyin', 'en', 'After eating'),
  'A: More soup?
B: No thanks, I''m full.'),
('yummy', 'colloquial', 'A2', 'everyday', false,
  jsonb_build_object('ru', 'вкусно', 'uz', 'mazali', 'en', 'tasty'),
  jsonb_build_object('ru', 'Про вкусную еду', 'uz', 'Mazali ovqat haqida', 'en', 'About tasty food'),
  'A: How''s the plov?
B: Yummy!'),
('to go', 'colloquial', 'A2', 'everyday', false,
  jsonb_build_object('ru', 'с собой (о еде)', 'uz', 'olib ketish uchun', 'en', 'takeaway'),
  jsonb_build_object('ru', 'Заказ еды с собой', 'uz', 'Ovqatni olib ketish', 'en', 'Ordering takeaway'),
  'A: For here or to go?
B: To go, please.'),
('the check', 'colloquial', 'A2', 'everyday', false,
  jsonb_build_object('ru', 'счёт в кафе', 'uz', 'hisob', 'en', 'the bill'),
  jsonb_build_object('ru', 'Попросить счёт', 'uz', 'Hisob so‘rash', 'en', 'Asking for the bill'),
  'A: Can we get the check, please?
B: Sure, one moment.'),
('what''s the deal with', 'colloquial', 'B2', 'everyday', false,
  jsonb_build_object('ru', 'что там с…?', 'uz', '…ga nima bo‘ldi?', 'en', 'what''s happening with…?'),
  jsonb_build_object('ru', 'Спросить о чём-то странном', 'uz', 'G‘alati narsa haqida so‘rash', 'en', 'Asking about something strange'),
  'A: What''s the deal with the long line?
B: New iPhone today.'),
('I''m good, thanks', 'colloquial', 'A2', 'everyday', false,
  jsonb_build_object('ru', 'мне не надо, спасибо', 'uz', 'kerak emas, rahmat', 'en', 'no, thank you'),
  jsonb_build_object('ru', 'Вежливо отказаться', 'uz', 'Muloyim rad etish', 'en', 'Politely say no'),
  'A: Want some tea?
B: I''m good, thanks.'),
('no problem', 'colloquial', 'A2', 'everyday', true,
  jsonb_build_object('ru', 'без проблем', 'uz', 'muammo yo‘q', 'en', 'it''s okay'),
  jsonb_build_object('ru', 'Ответ на просьбу или «спасибо»', 'uz', 'Iltimos yoki «rahmat»ga javob', 'en', 'Reply to a request or thanks'),
  'A: Thanks for waiting.
B: No problem.');
