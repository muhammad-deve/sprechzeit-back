package catalog

import (
	"fmt"
	"time"
)

// Russian: voices, address, topics, role-plays and the ТРКИ (TORFL)
// speaking subtests at levels 1 (B1) and 2 (B2).

func init() {
	Voices[Russian] = []Voice{
		{ID: "Sulafat", Name: "Anna", Native: "Анна", Gender: "f", Desc: Localized{"warm, patient", "warm, geduldig"}, Recommended: true},
		{ID: "Charon", Name: "Dmitry", Native: "Дмитрий", Gender: "m", Desc: Localized{"calm, clear", "ruhig, deutlich"}},
		{ID: "Despina", Name: "Olga", Native: "Ольга", Gender: "f", Desc: Localized{"smooth, friendly", "weich, freundlich"}},
		{ID: "Schedar", Name: "Sergey", Native: "Сергей", Gender: "m", Desc: Localized{"even, composed", "gleichmäßig, gelassen"}},
		{ID: "Leda", Name: "Dasha", Native: "Даша", Gender: "f", Desc: Localized{"young, bright", "jung, hell"}},
		{ID: "Achird", Name: "Ivan", Native: "Иван", Gender: "m", Desc: Localized{"friendly, open", "freundlich, offen"}},
		{ID: "Gacrux", Name: "Tatyana", Native: "Татьяна", Gender: "f", Desc: Localized{"mature, warm", "reif, warm"}},
		{ID: "Puck", Name: "Alexey", Native: "Алексей", Gender: "m", Desc: Localized{"upbeat, quick", "munter, flott"}},
		{ID: "Autonoe", Name: "Irina", Native: "Ирина", Gender: "f", Desc: Localized{"clear, lively", "klar, lebhaft"}},
	}

	Packs[Russian] = Pack{
		Preview: func(v Voice) string {
			return fmt.Sprintf("Привет, я %s! %s познакомиться. О чём хочешь поговорить сегодня?", v.SpokenName(), ruGlad(v))
		},
		Registers: []string{""},
		Greeting: func(_ string, v Voice) string {
			return fmt.Sprintf("Привет! Я %s. %s, что ты здесь.", v.SpokenName(), ruGlad(v))
		},
		Address: func(_ string, exam bool) string {
			if exam {
				return "REGISTER: Address the candidate formally with \"вы\" (\"вас\", \"вам\", plural verb forms) throughout, as an examiner does. Never switch to \"ты\".\n"
			}
			return "REGISTER: Address the learner informally with \"ты\" throughout, as friends do. You do not know the learner's gender: until their own words show it (\"я был\" / \"я была\"), phrase things so that no gendered past-tense or short-adjective form refers to them.\n"
		},
	}

	Topics[Russian] = []Topic{
		{"vykhodnye", Localized{"Your last weekend", "Dein letztes Wochenende"}, "what the learner did last weekend"},
		{"eda", Localized{"Food and cooking", "Essen und Kochen"}, "food, cooking and favourite dishes, including Russian classics like borscht, pelmeni, blini and syrniki"},
		{"dom", Localized{"Where you live", "Wo du wohnst"}, "the learner's town, flat or neighbourhood"},
		{"rabota", Localized{"Work or studies", "Arbeit oder Studium"}, "the learner's job or studies"},
		{"puteshestviya", Localized{"Travel", "Reisen"}, "travel experiences and dream destinations, for example St Petersburg, Lake Baikal or the Trans-Siberian Railway"},
		{"rossiya", Localized{"Life in Russia", "Leben in Russland"}, "everyday life in Russian-speaking countries: the metro, the dacha, the banya, long winters, tea and hospitality"},
		{"prazdniki", Localized{"Holidays and traditions", "Feste und Traditionen"}, "holidays and traditions: New Year as the main family holiday, Maslenitsa with blini, birthdays, and how the learner celebrates at home"},
		{"kultura", Localized{"Books, films and music", "Bücher, Filme und Musik"}, "books, films and music the learner likes, including Russian literature, cinema and songs they may know"},
	}

	Scenarios[Russian] = []Scenario{
		{
			ID:    "kafe",
			Title: Localized{"At a café", "Im Café"},
			Task:  Localized{"Order a main dish and a drink for lunch. Ask what the waiter recommends, ask about one dish's ingredients and pay at the end.", "Bestell zum Mittagessen ein Hauptgericht und ein Getränk. Frag, was der Kellner empfiehlt, frag nach den Zutaten eines Gerichts und bezahle am Ende."},
			Role:  "a friendly waiter in the café «Самовар» on Nevsky Prospekt in St Petersburg, at lunchtime",
			Setting: "Menu: борщ со сметаной 390 ₽, пельмени (говядина и свинина) 450 ₽, блины с творогом 320 ₽, салат «Оливье» 350 ₽, сырники 340 ₽. " +
				"Drinks: чай в чайнике 250 ₽, клюквенный морс 180 ₽, капучино 220 ₽. The business lunch (soup + main + морс) costs 590 ₽ until 16:00. " +
				"The blini with salmon are sold out today. Card and cash accepted; service is not included.",
			Goal: "Greet the guest, offer the menu and the business lunch, take the order, answer questions about dishes, and bring the bill at the end (картой или наличными).",
		},
		{
			ID:      "apteka",
			Title:   Localized{"At the pharmacy", "In der Apotheke"},
			Task:    Localized{"You have a sore throat and a runny nose. Explain your symptoms to the pharmacist, ask what helps and how to take it, and pay.", "Du hast Halsschmerzen und Schnupfen. Beschreib der Apothekerin deine Symptome, frag, was hilft und wie man es nimmt, und bezahle."},
			Role:    "a pharmacist (фармацевт) in a neighbourhood pharmacy in Moscow, attentive and businesslike",
			Setting: "On offer: спрей для горла 420 ₽, леденцы от боли в горле 280 ₽, капли в нос 190 ₽, парацетамол 75 ₽, витамин C 230 ₽. Antibiotics are sold only with a prescription (по рецепту). If the fever is above 38.5 or lasts more than three days, advise seeing a doctor.",
			Goal:    "Ask about the symptoms, temperature and allergies one question at a time, recommend suitable products, explain how to take them, and take payment.",
		},
		{
			ID:      "kvartira",
			Title:   Localized{"Renting a flat", "Wohnung mieten"},
			Task:    Localized{"You are viewing a one-room flat. Ask about the rent, utilities, the deposit and the neighbourhood, and agree on when you could move in.", "Du besichtigst eine Einzimmerwohnung. Frag nach Miete, Nebenkosten, Kaution und Umgebung und vereinbare, wann du einziehen könntest."},
			Role:    "Galina Petrovna (Галина Петровна), a talkative but careful landlady showing her flat in Kazan",
			Setting: "Однокомнатная квартира, 38 м², 5-й этаж девятиэтажного дома, есть лифт, 10 минут пешком до метро «Козья слобода». Rent 28 000 ₽ a month plus utilities (коммуналка) about 3 000–4 000 ₽, more in winter. Deposit (залог) one month's rent. A one-year contract. Furniture and a washing machine included; no pets. Free from the 1st of next month.",
			Goal:    "Show the flat, answer questions honestly, and ask the visitor about their work or studies, who will live there and whether they smoke.",
		},
		{
			ID:      "vokzal",
			Title:   Localized{"Train ticket at the station", "Fahrkarte am Bahnhof"},
			Task:    Localized{"At Leningradsky station in Moscow, buy a ticket to St Petersburg for tomorrow. Compare the options, choose one and ask where and when to board.", "Kauf am Leningrader Bahnhof in Moskau eine Fahrkarte nach Sankt Petersburg für morgen. Vergleiche die Möglichkeiten, entscheide dich und frag, wo und wann du einsteigst."},
			Role:    "a ticket clerk (кассир) at the ticket office of Leningradsky vokzal in Moscow",
			Setting: "Tomorrow's trains: «Сапсан» 13:30 → 17:25, эконом 4 900 ₽, бизнес 11 200 ₽ (few seats left); night train «Красная стрела» 23:55 → 07:55, купе 7 200 ₽, СВ 15 600 ₽; night train 00:44 → 09:13, плацкарт 2 900 ₽, купе 5 100 ₽. A passport is required. Boarding opens 30–40 minutes before departure; the platform is shown on the board.",
			Goal:    "Ask where and when the passenger wants to travel, present the options, answer questions about times, classes and prices, take the passport details, and name the train, carriage (вагон) and seat.",
		},
		{
			ID:      "sobesedovanie",
			Title:   Localized{"Job interview", "Vorstellungsgespräch"},
			Task:    Localized{"Interview for a job you would like. Introduce yourself, talk about your experience and strengths, and ask one question about the job.", "Du hast ein Vorstellungsgespräch für eine Stelle, die dich interessiert. Stell dich vor, sprich über Erfahrung und Stärken und stell eine Frage zur Stelle."},
			Role:    "Elena Viktorovna (Елена Викторовна), HR manager of a mid-sized company in Novosibirsk, conducting a first interview",
			Setting: "Let the candidate name the position in their first answer and adapt to it. The company offers a hybrid schedule, an official contract and a probation period of three months. Professional but friendly; you address the candidate with \"вы\".",
			Goal:    "Ask typical interview questions one at a time: introduction, experience, strengths and weaknesses, why this company, salary expectations, start date. Answer the candidate's questions.",
		},
	}

	ExamIDs[Russian] = []string{"torfl-1", "torfl-2"}
	RegisterExam("torfl-1", buildTORFL1)
	RegisterExam("torfl-2", buildTORFL2)
}

// ruGlad is "Рада"/"Рад" for the partner's own gender.
func ruGlad(v Voice) string {
	if v.Gender == "f" {
		return "Рада"
	}
	return "Рад"
}

// Task pools for the ТРКИ «Говорение» subtest. The examiner's remarks and
// the card themes are parallel slices: Pick with the same seed keeps them
// together.
var (
	torfl1RemarkThemes = []string{"Свободное время", "Изучение русского языка", "Город и жильё", "Здоровье и спорт"}
	torfl1Remarks      = []string{
		"1) Что вы обычно делаете в выходные? 2) Говорят, в субботу в парке будет концерт. Хотите пойти? 3) Какую музыку вы больше любите: классическую или современную? 4) Как вы думаете, где нам лучше встретиться? 5) У меня нет вашего номера телефона. Какой у вас номер?",
		"1) Здравствуйте! Вы давно изучаете русский язык? 2) А почему вы решили изучать именно русский? 3) Что для вас самое трудное в русском языке? 4) Вы уже бывали в России? Если нет, куда хотели бы поехать? 5) Чем вы планируете заниматься после окончания курсов?",
		"1) Скажите, пожалуйста, вы живёте в центре или на окраине? 2) Как вы обычно добираетесь до работы или до университета? 3) Что вам нравится в вашем районе, а что не нравится? 4) Если бы вы могли переехать, в каком городе вы хотели бы жить? 5) Посоветуйте, пожалуйста, что посмотреть в вашем городе за один день.",
		"1) Вы занимаетесь спортом? 2) Как вы думаете, что важнее для здоровья: спорт или правильное питание? 3) Что вы делаете, когда болеете? 4) Мой друг хочет начать бегать по утрам. Что вы ему посоветуете? 5) Давайте в воскресенье вместе покатаемся на велосипедах. Вы согласны?",
	}
	torfl1Situations = []string{
		"Начните диалог в каждой ситуации. Разговор начинаете вы.\n" +
			"1. Вы хотите пойти в кино с другом. Пригласите его, договоритесь, какой фильм посмотреть и когда встретиться.\n" +
			"2. Вы пришли в магазин и хотите купить подарок маме на день рождения. Обратитесь к продавцу, узнайте цены и выберите подарок.\n" +
			"3. Вы опаздываете на встречу с преподавателем. Позвоните ему, извинитесь и объясните причину.",
		"Начните диалог в каждой ситуации. Разговор начинаете вы.\n" +
			"1. Вы в незнакомом городе и не знаете, как дойти до вокзала. Спросите дорогу у прохожего.\n" +
			"2. Ваш сосед по общежитию заболел. Узнайте, как он себя чувствует, и предложите помощь.\n" +
			"3. Вы хотите записаться на курсы русского языка. Позвоните в языковой центр и узнайте о расписании и цене.",
		"Начните диалог в каждой ситуации. Разговор начинаете вы.\n" +
			"1. Вы хотите снять комнату. Позвоните по объявлению и узнайте о цене и условиях.\n" +
			"2. Вы купили куртку, но дома увидели, что она вам мала. Вернитесь в магазин и попросите её обменять.\n" +
			"3. Ваш друг из другой страны скоро приедет к вам на неделю. Позвоните ему и расскажите, что взять с собой и что вы вместе посмотрите.",
	}
	torfl1Texts = []string{
		"Прочитайте текст. Кратко расскажите, о чём он, и скажите, как вы относитесь к решению героя.\n\n" +
			"Каждое лето Миша ездил к бабушке в деревню. Бабушка жила в маленьком доме с большим садом, где росли яблоки, вишня и малина. Мише нравилось ей помогать: он поливал цветы, собирал ягоды и ходил за молоком к соседке. Вечером они пили чай с вареньем и долго разговаривали.\n" +
			"Когда Миша вырос, он стал программистом и переехал в Москву. Работы было много, и к бабушке он приезжал всё реже. Однажды бабушка позвонила и сказала, что хочет продать дом: ей стало трудно жить одной. Миша долго думал, а потом решил: он купил этот дом и переехал в деревню. Теперь он работает удалённо, бабушка больше не живёт одна, а по вечерам они, как раньше, пьют чай в саду.",
		"Прочитайте текст. Кратко расскажите, о чём он. Как вы думаете, полезно ли такое задание? Что бы вы написали себе в таком письме?\n\n" +
			"Когда Анне было пятнадцать лет, учительница литературы предложила классу необычное задание: написать письмо самому себе через двадцать лет. Письма положили в большую коробку, и учительница обещала их сохранить.\n" +
			"Прошло двадцать лет. Анна давно жила в другом городе, работала врачом и почти забыла о том школьном задании. Но однажды она получила по почте конверт. Внутри было её собственное письмо. «Надеюсь, ты не боишься пробовать новое и всё ещё рисуешь», — писала пятнадцатилетняя Анна. Анна улыбнулась: рисовать она перестала много лет назад. В тот же вечер она купила краски и записалась в художественную студию. А учительнице она отправила длинное письмо со словами благодарности.",
		"Прочитайте текст. Кратко расскажите, что произошло. Как бы вы поступили на месте Олега? Какие отношения у вас с соседями?\n\n" +
			"Когда Олег переехал в новую квартиру, он сразу познакомился с соседом сверху. Точнее, сначала он познакомился с его музыкой: каждый вечер сосед играл на пианино. Олег уставал после работы и хотел отдохнуть, а сверху звучали одни и те же упражнения.\n" +
			"Через неделю Олег решил поговорить с соседом. Дверь открыл пожилой мужчина. Он извинился и рассказал, что всю жизнь мечтал играть на пианино, но начал учиться только в семьдесят лет, когда вышел на пенсию. Олег был так удивлён, что забыл, зачем пришёл. Они договорились, что сосед будет заниматься до восьми вечера. А через месяц они уже занимались вместе: Олег в детстве окончил музыкальную школу и с удовольствием стал помогать соседу.",
	}
	torfl1Topics = []string{
		"Тема: «Мой родной город».\nПлан:\n– где находится ваш город и чем он известен;\n– где вы любите гулять и почему;\n– что изменилось в городе за последние годы;\n– что вы посоветуете посмотреть туристам.",
		"Тема: «Мой друг».\nПлан:\n– как и когда вы познакомились;\n– какой он (она) человек: характер, увлечения;\n– как вы проводите время вместе;\n– почему дружба важна для вас.",
		"Тема: «Изучение иностранных языков».\nПлан:\n– какие языки вы знаете;\n– почему вы начали изучать русский язык;\n– что помогает вам в изучении языка;\n– как вы будете использовать русский язык в будущем.",
		"Тема: «Мой выходной день».\nПлан:\n– когда у вас бывают выходные;\n– как вы обычно проводите выходной день;\n– с кем вы любите проводить свободное время;\n– какой выходной вам особенно запомнился.",
	}

	torfl2RemarkThemes = []string{"Работа и карьера", "Город и экология", "Культура и свободное время"}
	torfl2Remarks      = []string{
		"1) Мне предложили работу в другом городе: зарплата выше, но там у меня нет ни друзей, ни родных. Что бы вы сделали на моём месте? 2) По-моему, сейчас высшее образование уже не так важно, как раньше. Вы согласны? 3) Начальник постоянно звонит мне по вечерам и в выходные. Как вы думаете, это нормально? 4) Говорят, через десять лет многие профессии исчезнут из-за искусственного интеллекта. Вас это беспокоит? 5) Если бы у вас была возможность целый год не работать, чем бы вы занялись?",
		"1) Представляете, в нашем районе хотят вырубить парк и построить торговый центр! Как вам такая новость? 2) Я думаю, что один человек всё равно не может изменить экологическую ситуацию. А вы как считаете? 3) Вы бы согласились платить за продукты больше, если бы их производили без вреда для природы? 4) Как вы относитесь к идее закрыть центр города для автомобилей? 5) Что, по-вашему, в первую очередь нужно изменить в вашем городе?",
		"1) Вчера мы с друзьями ходили на премьеру нового спектакля и, честно говоря, ушли в антракте. С вами такое бывало? 2) Сейчас все смотрят сериалы, а книги читают всё меньше. Как вы думаете, почему? 3) Мне кажется, в музеях скучно, а смотреть картины удобнее в интернете. Вы согласны? 4) Друзья зовут меня в поход на неделю, без телефона и интернета. Вы бы поехали? 5) Какую книгу или фильм вы посоветовали бы человеку, который хочет лучше понять вашу страну?",
	}
	torfl2Films = []string{
		"Представьте, что вы посмотрели фрагмент фильма.\n" +
			"Фрагмент: молодой человек приезжает в маленький северный город, где прошло его детство. Дом, в котором он вырос, пуст, окна заколочены. Пожилая соседка узнаёт его, приглашает к себе на чай и рассказывает, что случилось с его семьёй после их отъезда. В конце фрагмента он стоит на берегу реки и звонит матери.\n" +
			"Задание: расскажите о фрагменте другу, который его не видел, поделитесь впечатлениями и уговорите его посмотреть фильм вместе с вами. Разговор начинаете вы.",
		"Представьте, что вы посмотрели фрагмент фильма.\n" +
			"Фрагмент: большая семья собирается на даче на день рождения бабушки. Все приехали с подарками, но взрослые внуки весь вечер сидят в телефонах. Бабушка молча выключает роутер, достаёт старый фотоальбом, и постепенно все начинают вспоминать смешные семейные истории.\n" +
			"Задание: расскажите о фрагменте другу и обсудите с ним, нужно ли ограничивать телефоны на семейных праздниках. Разговор начинаете вы.",
		"Представьте, что вы посмотрели фрагмент фильма.\n" +
			"Фрагмент: молодая женщина опаздывает на важное собеседование. Метро стоит, такси не приезжает. Незнакомый курьер на самокате предлагает её подвезти. Они едут по утренней Москве и спорят о том, что в жизни важнее — карьера или свобода. Она успевает вовремя, но в последний момент не заходит в здание.\n" +
			"Задание: расскажите о фрагменте другу. Объясните, почему, по-вашему, героиня не пошла на собеседование, и узнайте мнение друга. Разговор начинаете вы.",
	}
	torfl2Texts = []string{
		"Прочитайте текст. Кратко передайте его основное содержание, выразите своё отношение к проблеме и аргументируйте свою позицию.\n\n" +
			"В последние годы многие российские города меняются: широкие проспекты превращаются в бульвары, во дворах появляются детские площадки, а на набережных — велосипедные дорожки. Урбанисты считают, что город должен быть удобен прежде всего для людей, а не для автомобилей. Чем больше места для прогулок, тем чаще жители выходят из дома, знакомятся с соседями, поддерживают местные кафе и магазины.\n" +
			"Однако у таких перемен есть и противники. Водители жалуются, что после сужения дорог пробки стали ещё длиннее. Жители окраин говорят, что деньги тратят в основном на центр, а в их районах по-прежнему нет нормальных тротуаров. Кроме того, многие считают, что новые общественные пространства похожи друг на друга и город теряет своё лицо.\n" +
			"Спор о том, каким должен быть современный город, вряд ли скоро закончится. Ясно одно: решения, которые принимаются сегодня, определят, как мы будем жить через двадцать лет.",
		"Прочитайте текст. Кратко передайте его основное содержание, выразите своё отношение к проблеме и аргументируйте свою позицию.\n\n" +
			"Социологи регулярно сообщают, что люди читают всё меньше. Однако если присмотреться, картина не такая однозначная. Бумажных книг действительно покупают меньше, чем тридцать лет назад, зато растёт популярность электронных книг и особенно аудиокниг. Их слушают в метро, за рулём, во время пробежки.\n" +
			"Учёные спорят, можно ли считать прослушивание книги полноценным чтением. Одни исследования показывают, что текст, прочитанный глазами, запоминается лучше. Другие доказывают, что разница почти незаметна, если человек слушает внимательно. Учителя замечают другую проблему: школьникам всё труднее сосредоточиться на длинном тексте, ведь они привыкли к коротким сообщениям и видео.\n" +
			"При этом в больших городах появляются книжные клубы, литературные фестивали собирают тысячи посетителей, а молодые авторы находят читателей в социальных сетях. Возможно, чтение не исчезает, а просто меняет форму.",
		"Прочитайте текст. Кратко передайте его основное содержание, выразите своё отношение к проблеме и аргументируйте свою позицию.\n\n" +
			"Ещё недавно работа из дома казалась привилегией программистов и фрилансеров. Сегодня удалённо или в гибридном формате работают миллионы людей. Многие сотрудники уверены, что стали работать эффективнее: они не тратят по два часа в день на дорогу, сами планируют свой день и чаще видят семью. Компании, в свою очередь, экономят на аренде офисов и могут нанимать специалистов из любого города страны.\n" +
			"Но психологи предупреждают: граница между работой и личной жизнью постепенно стирается. Люди отвечают на письма поздно вечером, чувствуют себя одинокими и скучают по живому общению с коллегами. Руководители жалуются, что новым сотрудникам трудно влиться в команду, если они ни разу не видели коллег лично.\n" +
			"Поэтому всё больше компаний ищут компромисс: два-три дня в офисе, остальное время — дома. Станет ли такой формат нормой, покажет время.",
	}
	// torfl2Topics and torfl2Discussions are parallel: the discussion
	// continues the theme of the monologue.
	torfl2Topics = []string{
		"Тема: «Роль семьи в жизни современного человека».\nПлан:\n– что такое семья в вашем понимании;\n– как изменилась семья за последние десятилетия;\n– какие традиции есть в вашей семье;\n– может ли что-то заменить человеку семью.",
		"Тема: «Путешествия и туризм».\nПлан:\n– зачем люди путешествуют;\n– как вы предпочитаете путешествовать и почему;\n– плюсы и минусы массового туризма;\n– путешествие, которое вам особенно запомнилось.",
		"Тема: «Образование и успех».\nПлан:\n– что значит быть успешным человеком;\n– помогает ли образование добиться успеха;\n– какое образование ценится в вашей стране;\n– ваш собственный путь.",
	}
	torfl2Discussions = []string{
		"Беседа: Должны ли взрослые дети жить отдельно от родителей?",
		"Беседа: Нужно ли ограничивать число туристов в популярных городах?",
		"Беседа: Должно ли высшее образование быть бесплатным для всех?",
	}
)

const (
	ruRemarksBrief = "ТРКИ Speaking, task 1 (responding to remarks). You are the examiner acting as the candidate's conversation partner. Say the five remarks below one at a time, in this order, and wait for the candidate's answer after each one. Between remarks react only with a very short acknowledgement (a few words at most); do not lead the conversation or add questions of your own. If an answer is only one or two words, you may once ask «А почему?». Remarks: "
	ruStartBrief   = "ТРКИ Speaking, task 2 (starting a dialogue). The candidate must open every conversation. After your short introduction, stop and wait: do not speak first. Play the other person in each situation (friend, shop assistant, teacher, clerk…), answer naturally for two or three short turns and leave the initiative to the candidate. When a situation is resolved, say «Спасибо. Следующая ситуация.» and wait for the candidate to begin the next one."
)

func buildTORFL1(seed int) Exam {
	theme := Pick(torfl1RemarkThemes, seed)
	remarks := Pick(torfl1Remarks, seed)
	situations := Pick(torfl1Situations, seed+1)
	text := Pick(torfl1Texts, seed+2)
	topic := Pick(torfl1Topics, seed+3)
	e := Exam{
		ID:    "torfl-1",
		Title: Localized{"ТРКИ-1 (TORFL-1) · Speaking", "ТРКИ-1 (TORFL-1) · Sprechen"},
		Level: "B1",
		Note:  Localized{"Russian state test, level B1. Shorter preparation times than the real exam.", "Russische Staatsprüfung, Niveau B1. Kürzere Vorbereitungszeiten als in der echten Prüfung."},
		Phases: []Phase{
			NewPhase("task1", Localized{"Part 1 · Responding to remarks", "Teil 1 · Auf Äußerungen reagieren"}, PhaseDialog, 3*time.Minute,
				ruRemarksBrief+remarks),
			NewPhase("task2", Localized{"Part 2 · Starting a dialogue", "Teil 2 · Ein Gespräch beginnen"}, PhaseDialog, 4*time.Minute,
				ruStartBrief+" Keep your replies simple, at B1 level."),
			NewPhase("task3-prep", Localized{"Part 3 · Reading the text", "Teil 3 · Text lesen"}, PhasePrep, 2*time.Minute, ""),
			NewPhase("task3", Localized{"Part 3 · Retelling the text", "Teil 3 · Text nacherzählen"}, PhaseMonologue, 3*time.Minute,
				"ТРКИ-1 task 3: the candidate retells the text on the card and answers its questions. Stay silent and listen."),
			NewPhase("task4-prep", Localized{"Part 4 · Preparation", "Teil 4 · Vorbereitung"}, PhasePrep, 1*time.Minute, ""),
			NewPhase("task4", Localized{"Part 4 · Talking about a topic", "Teil 4 · Über ein Thema sprechen"}, PhaseMonologue, 3*time.Minute,
				"ТРКИ-1 task 4: the candidate speaks on the topic, following the plan on the card. Stay silent and listen."),
		},
	}
	e.Phases[0].Card = "Примите участие в диалоге. Ответьте собеседнику полными предложениями.\nТема: «" + theme + "»."
	e.Phases[1].Card = situations
	e.Phases[2].Card = text
	e.Phases[3].Card = text
	e.Phases[4].Card = topic
	e.Phases[5].Card = topic
	return e
}

func buildTORFL2(seed int) Exam {
	theme := Pick(torfl2RemarkThemes, seed)
	remarks := Pick(torfl2Remarks, seed)
	film := Pick(torfl2Films, seed+1)
	text := Pick(torfl2Texts, seed+2)
	topic := Pick(torfl2Topics, seed+3)
	disc := Pick(torfl2Discussions, seed+3)
	e := Exam{
		ID:    "torfl-2",
		Title: Localized{"ТРКИ-2 (TORFL-2) · Speaking", "ТРКИ-2 (TORFL-2) · Sprechen"},
		Level: "B2",
		Note:  Localized{"Russian state test, level B2. The video task is a written film scene.", "Russische Staatsprüfung, Niveau B2. Die Videoaufgabe ist als geschriebene Filmszene gestellt."},
		Phases: []Phase{
			NewPhase("task1", Localized{"Part 1 · Responding to remarks", "Teil 1 · Auf Äußerungen reagieren"}, PhaseDialog, 3*time.Minute,
				ruRemarksBrief+remarks+" Expect developed answers that show an opinion or a reaction."),
			NewPhase("task2", Localized{"Part 2 · Starting a dialogue about a film", "Teil 2 · Ein Gespräch über einen Film beginnen"}, PhaseDialog, 4*time.Minute,
				"ТРКИ-2 Speaking, task 2 (starting a dialogue; in the real exam the candidate watches a video clip, here the scene is described on the card). After your short introduction, stop and wait: the candidate speaks first. Play a friend who has not seen the film: ask what happened, be a little sceptical, give your own view when asked, and let the candidate lead and persuade you."),
			NewPhase("task3-prep", Localized{"Part 3 · Reading the text", "Teil 3 · Text lesen"}, PhasePrep, 2*time.Minute, ""),
			NewPhase("task3", Localized{"Part 3 · Summarising the text", "Teil 3 · Text zusammenfassen"}, PhaseMonologue, 3*time.Minute,
				"ТРКИ-2 task 3: the candidate summarises the text on the card and states and argues their position. Stay silent and listen."),
			NewPhase("task4-prep", Localized{"Part 4 · Preparation", "Teil 4 · Vorbereitung"}, PhasePrep, 1*time.Minute, ""),
			NewPhase("task4", Localized{"Part 4 · Talking about a topic", "Teil 4 · Über ein Thema sprechen"}, PhaseMonologue, 3*time.Minute,
				"ТРКИ-2 task 4: the candidate speaks on the topic, following the plan on the card. Stay silent and listen."),
			NewPhase("task5", Localized{"Part 5 · Discussion", "Teil 5 · Diskussion"}, PhaseDialog, 4*time.Minute,
				"ТРКИ-2 discussion: talk with the candidate about the question on the card, which continues the topic of part 4. Take a clear position, give arguments, challenge the candidate's points politely, and ask them to justify and give examples. Keep your turns short so the candidate speaks most of the time.").AsDiscussion(),
		},
	}
	e.Phases[0].Card = "Примите участие в диалоге. Ответьте собеседнику, выразите своё мнение или отношение.\nТема: «" + theme + "»."
	e.Phases[1].Card = film
	e.Phases[2].Card = text
	e.Phases[3].Card = text
	e.Phases[4].Card = topic
	e.Phases[5].Card = topic
	e.Phases[6].Card = disc
	return e
}
