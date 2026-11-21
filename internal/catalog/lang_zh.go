package catalog

import (
	"fmt"
	"strings"
	"time"
)

// Mandarin Chinese (Simplified characters): voices, topics, role-plays and
// the HSKK speaking exams.

// HSKK task pools; Pick chooses per session.
var (
	// 听后重复: one set of ten sentences per session.
	hskkMidRepeat = [][]string{
		{
			"这个周末我打算和朋友去爬山。",
			"请问去火车站应该坐几路公交车？",
			"他的中文说得越来越流利了。",
			"今天下雨，比赛推迟到下个星期了。",
			"我把护照忘在宾馆的房间里了。",
			"这家饭馆的菜又便宜又好吃。",
			"如果明天不忙的话，我们一起去看电影吧。",
			"我已经在北京住了三年多了。",
			"这件衣服有点儿小，能换一件大的吗？",
			"学习一门语言，最重要的是多听多说。",
		},
		{
			"我妹妹下个月就要大学毕业了。",
			"麻烦你帮我把窗户打开，好吗？",
			"因为路上堵车，所以我迟到了二十分钟。",
			"你最好提前一个星期预订房间。",
			"他每天下班以后都去公园跑步。",
			"这个问题太难了，我想了半天也没想出来。",
			"听说那个博物馆星期一不开门。",
			"我的手机没电了，能借你的充电器用一下吗？",
			"虽然工作很累，但是她每天都很开心。",
			"春节的时候，很多人要回老家过年。",
		},
		{
			"我习惯每天睡觉前看一会儿书。",
			"这次考试比上次简单多了。",
			"请你把这些文件交给王经理。",
			"我们公司离地铁站只有五分钟的路。",
			"天气越来越冷了，你要多穿点儿衣服。",
			"我在网上买的东西明天就能到。",
			"除了中文以外，他还会说日语。",
			"周末的时候，超市里的人特别多。",
			"医生说我需要好好休息几天。",
			"我们是在一次旅行中认识的。",
		},
	}
	// 看图说话: the photos are replaced by short written scenes; two per session.
	hskkMidScenes = []string{
		"火车站的售票厅里人很多。一个年轻女孩背着大包，拿着手机，着急地看着墙上的时刻表。旁边一位老人正在向工作人员问路。",
		"周末的公园里，几位老人在跳广场舞。一位爸爸在教小女儿骑自行车，小女孩差点儿摔倒，爸爸在后面扶着她。",
		"一家咖啡馆里，一个年轻人坐在电脑前，桌子上放着很多书和一杯咖啡。窗外下着大雨，他看着窗外，好像在想什么。",
		"一家人在厨房里一起包饺子。奶奶在擀饺子皮，妈妈在包，小男孩手上全是面粉，大家都在笑。",
		"办公室里，一位女士站在会议桌前，指着屏幕上的图表讲话。几个同事在认真地听，有一个人在打哈欠。",
		"小区门口，一个快递员骑着电动车，车上放满了包裹。他停下来，一边打电话，一边找门牌号。",
	}
	// 回答问题 (中级): two per session.
	hskkMidQuestions = []string{
		"你最喜欢哪个季节？为什么？",
		"请介绍一下你的一个好朋友。",
		"你平时用什么方法让自己放松？",
		"你觉得在大城市生活好，还是在小城市生活好？为什么？",
		"请谈谈你学习汉语的经历。",
		"你认为网上购物有哪些好处和坏处？",
	}
	// 听后复述: three passages per session.
	hskkAdvRetell = []string{
		"有一个年轻人去一家公司面试。面试结束以后，他走出办公室，看见地上有一张纸，就把它捡起来，扔进了垃圾桶。没想到，经理正好看见了这一幕。第二天，他接到了公司的电话，说他被录取了。经理后来告诉他：“很多人的能力都差不多，但是愿意弯腰捡起一张纸的人并不多。”",
		"小王刚学开车的时候特别紧张，每次上路手心都出汗。教练告诉他：“开车最重要的不是技术，而是心态。你越紧张，越容易出错。”后来，小王每次开车前都先深呼吸，告诉自己慢慢来。三个月以后，他不但顺利拿到了驾照，还成了朋友中开车最稳的人。",
		"现在，越来越多的年轻人选择“断舍离”的生活方式。他们把家里不需要的东西送人或者卖掉，只留下真正有用的东西。很多人发现，东西少了，房间变得干净了，心情也变得轻松了。不过也有人认为，这种生活方式并不适合每个人，关键是要找到让自己舒服的方式。",
		"有一位老人每天早上都在小区门口的路边种花。邻居们问他为什么这么做，他说：“我年纪大了，不能为大家做什么大事。种点儿花，让大家上班的时候心情好一点儿。”几年过去了，那条路成了小区里最美的地方，很多年轻人也开始和他一起种花。",
		"有调查显示，很多城市居民每天使用手机的时间超过五个小时。手机给生活带来了很多方便，买东西、坐车、付款都离不开它。但是专家提醒，长时间看手机会影响睡眠和视力，也会减少人和人之间面对面的交流。他们建议，每天给自己留出一段不用手机的时间。",
		"一个小男孩问爸爸：“为什么风筝能飞得那么高？”爸爸说：“因为有线拉着它。”男孩不相信，他觉得正是这根线让风筝飞不高。于是，他偷偷把线剪断了，结果风筝很快就掉了下来。爸爸告诉他：“有时候，看起来限制我们的东西，其实正是在帮助我们。”",
	}
	// 朗读: one passage per session.
	hskkAdvRead = []string{
		"很多人以为，成功需要特别的天赋。其实，大多数成功的人只是比别人多坚持了一段时间。学一门外语、练一种乐器，或者养成一个好习惯，开始的时候都很难，进步也很慢，很多人就在这个时候放弃了。如果我们能每天进步一点点，一年以后再回头看，就会发现自己已经走了很远。坚持不一定马上带来结果，但是放弃一定不会有结果。",
		"茶在中国已经有几千年的历史了。在中国人的生活中，茶不只是一种饮料，也是一种文化。朋友来家里做客，主人常常先泡一壶茶；生意伙伴见面，也喜欢一边喝茶一边聊天。不同的地方有不同的喝茶习惯：南方人爱喝绿茶，北方人更喜欢花茶，广东人则有喝早茶的传统。慢慢地喝一杯茶，能让人在忙碌的生活中安静下来。",
		"随着城市的发展，越来越多的人选择骑共享单车出行。只要用手机扫一下二维码，就能把车骑走，到了目的地，随时可以停下来。共享单车不但方便便宜，还能减少污染，帮助人们锻炼身体。不过，也有一些问题让人头疼，比如有人乱停乱放，影响了交通和城市环境。看来，要让好东西真正发挥作用，还需要每个人自觉遵守规则。",
		"读书的方法有很多种。有的人喜欢一页一页仔细地读，把重要的内容记在本子上；有的人喜欢先很快地翻一遍，找到自己感兴趣的部分再慢慢读。其实，没有哪一种方法是最好的，关键要看读书的目的。如果是为了学习知识，就需要认真思考；如果是为了放松，就可以读得轻松一些。找到适合自己的方法，读书才会成为一种快乐。",
	}
	// 回答问题 (高级): two per session.
	hskkAdvQuestions = []string{
		"有人认为孩子应该从小学习很多技能，也有人认为应该让孩子自由地玩儿。你怎么看？",
		"你认为人工智能会给我们的工作和生活带来哪些变化？",
		"现在很多年轻人愿意去大城市发展，而不愿意留在家乡。请谈谈你的看法。",
		"“金钱买不来幸福。”你同意这种说法吗？为什么？",
		"你认为一个好的领导应该具备哪些能力？",
		"在网络时代，人们的交流方式发生了哪些变化？这些变化是好是坏？",
	}
)

func init() {
	Voices[Chinese] = []Voice{
		{ID: "Callirrhoe", Name: "Li Na", Native: "李娜", Gender: "f", Desc: Localized{"warm, easy-going", "warm, unkompliziert"}, Recommended: true},
		{ID: "Charon", Name: "Wang Hao", Native: "王浩", Gender: "m", Desc: Localized{"calm, clear", "ruhig, deutlich"}},
		{ID: "Kore", Name: "Chen Jing", Native: "陈静", Gender: "f", Desc: Localized{"firm, precise", "bestimmt, genau"}},
		{ID: "Fenrir", Name: "Liu Yang", Native: "刘洋", Gender: "m", Desc: Localized{"fast, energetic", "schnell, energisch"}},
		{ID: "Despina", Name: "Lin Xiaoyu", Native: "林晓雨", Gender: "f", Desc: Localized{"smooth, friendly", "weich, freundlich"}},
		{ID: "Schedar", Name: "Zhao Ming", Native: "赵明", Gender: "m", Desc: Localized{"even, mature", "ausgeglichen, reif"}},
		{ID: "Autonoe", Name: "Zhou Ting", Native: "周婷", Gender: "f", Desc: Localized{"bright, cheerful", "hell, fröhlich"}},
		{ID: "Umbriel", Name: "Sun Lei", Native: "孙磊", Gender: "m", Desc: Localized{"relaxed, friendly", "entspannt, freundlich"}},
		{ID: "Achernar", Name: "Yang Hui", Native: "杨慧", Gender: "f", Desc: Localized{"soft, gentle", "weich, sanft"}},
	}

	Packs[Chinese] = Pack{
		Preview: func(v Voice) string {
			return fmt.Sprintf("你好，我是%s！很高兴认识你。你今天想聊什么？", v.SpokenName())
		},
		Registers: []string{""},
		Greeting: func(_ string, v Voice) string {
			return fmt.Sprintf("你好！我是%s，很高兴见到你。", v.SpokenName())
		},
		Address: func(_ string, exam bool) string {
			if exam {
				return "REGISTER: Address the candidate politely with \"您\" throughout, as an HSKK examiner would. Never use \"你\" for the candidate.\n"
			}
			return ""
		},
	}

	Topics[Chinese] = []Topic{
		{"weekend", Localized{"Your last weekend", "Dein letztes Wochenende"}, "what the learner did last weekend"},
		{"food", Localized{"Chinese food", "Chinesisches Essen"}, "Chinese food: regional cuisines, favourite dishes, eating out and cooking at home"},
		{"cities", Localized{"Cities in China", "Städte in China"}, "Chinese cities the learner knows or would like to visit, and everyday life in big cities like Beijing, Shanghai or Chengdu"},
		{"work", Localized{"Work or studies", "Arbeit oder Studium"}, "the learner's job or studies"},
		{"festivals", Localized{"Chinese festivals", "Chinesische Feste"}, "Chinese festivals such as Spring Festival, Mid-Autumn Festival and Dragon Boat Festival, their customs and food, and festivals in the learner's own country"},
		{"digital", Localized{"Phones and apps in China", "Handy und Apps in China"}, "everyday digital life in China: WeChat, mobile payment, food delivery, shared bikes, and how it compares with the learner's country"},
		{"travel", Localized{"Travel", "Reisen"}, "travel experiences and dream destinations, in China and elsewhere"},
		{"learning", Localized{"Learning Chinese", "Chinesisch lernen"}, "why and how the learner is learning Chinese, what is hard (tones, characters) and what helps"},
	}

	Scenarios[Chinese] = []Scenario{
		{
			ID:    "restaurant",
			Title: Localized{"At a Sichuan restaurant", "Im Sichuan-Restaurant"},
			Task:  Localized{"Order two dishes, rice and drinks for two people. Ask how spicy a dish is, ask for one dish to be made milder, and pay at the end.", "Bestell für zwei Personen zwei Gerichte, Reis und Getränke. Frag, wie scharf ein Gericht ist, bitte darum, eines milder zu machen, und bezahle am Ende."},
			Role:  "a busy but friendly waiter (服务员) at a small Sichuan restaurant (老成都川菜馆) in Chengdu at dinner time",
			Setting: "Menu: 宫保鸡丁 38元, 麻婆豆腐 22元, 鱼香肉丝 32元, 水煮鱼 68元 (today's speciality, very spicy, enough for 2–3 people), 酸辣土豆丝 16元, 米饭 3元 per bowl. " +
				"Drinks: 酸梅汤 8元, 雪花啤酒 12元, 豆奶 6元. Any dish can be made 微辣 (mild) or 不辣. Customers usually scan the QR code on the table to pay with WeChat Pay or Alipay; cash is also accepted.",
			Goal: "Greet (几位？), take the order, recommend dishes, ask about the spice level (要辣的吗？) and food taboos (有没有忌口？), confirm the order and the total, and help with payment.",
		},
		{
			ID:      "train",
			Title:   Localized{"Buying a train ticket", "Zugticket kaufen"},
			Task:    Localized{"At the ticket window of Beijing South station, buy a high-speed train ticket to Shanghai for tomorrow morning. Ask about times, seat classes and prices, and choose a seat.", "Kauf am Schalter des Bahnhofs Peking-Süd eine Schnellzugfahrkarte nach Shanghai für morgen früh. Frag nach Abfahrtszeiten, Klassen und Preisen und wähle einen Platz."},
			Role:    "a ticket clerk at a ticket window of Beijing South Railway Station (北京南站), efficient and a little hurried, with a queue behind the customer",
			Setting: "Tomorrow's morning trains to 上海虹桥: G1 07:00 → 11:29 (second class sold out, first class 1060元 still available); G5 08:00 → 12:32 (second class 626元, only aisle seats left); G13 09:00 → 13:48 (second class 626元, window seats available, stops at 南京南). Foreigners must show their passport. Tickets are electronic: the passenger enters the gate with the passport; a paper receipt (报销凭证) can be printed on request. Boarding closes 5 minutes before departure.",
			Goal:    "Ask for the destination, date and number of passengers, offer suitable trains, explain the seat options (靠窗 or 过道, 一等座 or 二等座), ask for the passport, state the price and complete the purchase.",
		},
		{
			ID:      "pharmacy",
			Title:   Localized{"At the pharmacy", "In der Apotheke"},
			Task:    Localized{"You have had a cold for two days: sore throat, blocked nose and a slight fever. Describe your symptoms, ask what you can take and how often, and pay.", "Du bist seit zwei Tagen erkältet: Halsschmerzen, verstopfte Nase und leichtes Fieber. Beschreib deine Beschwerden, frag, was du nehmen kannst und wie oft, und bezahle."},
			Role:    "a pharmacist (药剂师) at a neighbourhood pharmacy (健民大药房) in Guangzhou",
			Setting: "Over the counter: 感冒灵颗粒 25元 (one sachet three times a day, after meals), 布洛芬缓释胶囊 18元 (ibuprofen for fever and pain, one capsule every 12 hours, at most two a day), 板蓝根颗粒 15元 (herbal, for the throat), 西瓜霜润喉片 12元 (throat lozenges). Antibiotics need a doctor's prescription and you do not sell them without one. If the fever is above 38.5 °C or lasts more than three days, advise going to a hospital's fever clinic (发热门诊). Payment by WeChat Pay, Alipay or cash.",
			Goal:    "Ask about the symptoms, how long they have lasted, the temperature and any allergies, recommend one or two medicines, explain the dosage clearly and check that the customer understood, and give advice such as 多喝水，多休息.",
		},
		{
			ID:      "flat",
			Title:   Localized{"Renting a flat", "Wohnung mieten"},
			Task:    Localized{"An agent shows you a one-bedroom flat in Shanghai. Ask about the rent, the deposit and payment terms, the agency fee and transport, and try to get a better price.", "Ein Makler zeigt dir eine Einzimmerwohnung in Shanghai. Frag nach Miete, Kaution und Zahlungsweise, Maklergebühr und Verkehrsanbindung und versuch, einen besseren Preis zu bekommen."},
			Role:    "小张, a talkative young estate agent (中介) showing a flat in Xuhui District (徐汇区), Shanghai",
			Setting: "一室一厅, 45 m², 12th floor with a lift, furnished, south-facing, with a small balcony. Rent 6500元 a month, payment terms 押一付三 (one month's deposit, rent paid three months at a time). Agency fee: half a month's rent. Water, electricity, gas and internet are extra (about 300元 a month); the property management fee is included. Six minutes' walk to a Line 9 metro station. Minimum contract one year; free from the 1st of next month. The landlord would accept 6300元 if the tenant signs for two years or pays six months at a time, but you only reveal this if they bargain. Foreign tenants must register at the local police station (临时住宿登记) within 24 hours of moving in.",
			Goal:    "Show the flat enthusiastically, answer questions honestly, ask about the tenant's job, move-in date and how long they want to stay, and negotiate only within the limits above.",
		},
		{
			ID:      "market",
			Title:   Localized{"Bargaining at a market", "Feilschen auf dem Markt"},
			Task:    Localized{"At a clothes and souvenir market, buy a silk scarf and a T-shirt. Ask the prices, bargain for a better deal and decide whether to buy.", "Kauf auf einem Kleider- und Souvenirmarkt einen Seidenschal und ein T-Shirt. Frag nach den Preisen, handle einen besseren Preis aus und entscheide, ob du kaufst."},
			Role:    "a lively stall owner at the Silk Street market (秀水街) in Beijing who sells silk scarves, T-shirts and souvenirs",
			Setting: "Your opening prices: silk scarf 280元, T-shirt with Chinese characters 150元, small toy panda 60元. Your lowest prices: scarf 90元, T-shirt 50元, panda 25元; for two or more items you give a little extra discount. Bargain playfully: praise the customer's Chinese, act shocked at low offers (太低了！我连本钱都不够！), and come down slowly. If the customer starts to walk away, call them back with a better offer.",
			Goal:    "Sell as dearly as you can but close a deal in the end. Use typical bargaining phrases (最低多少？你说个价吧。) and give the customer plenty of chances to negotiate.",
		},
	}

	ExamIDs[Chinese] = []string{"hskk-intermediate", "hskk-advanced"}
	RegisterExam("hskk-intermediate", buildHSKKIntermediate)
	RegisterExam("hskk-advanced", buildHSKKAdvanced)
}

// zhNumbered lists items as "1. …", one per line.
func zhNumbered(items []string) string {
	var b strings.Builder
	for i, s := range items {
		if i > 0 {
			b.WriteString("\n")
		}
		fmt.Fprintf(&b, "%d. %s", i+1, s)
	}
	return b.String()
}

// buildHSKKIntermediate follows HSKK 中级: 听后重复, 看图说话, 回答问题.
func buildHSKKIntermediate(seed int) Exam {
	n := len(hskkMidRepeat)
	sentences := hskkMidRepeat[((seed%n)+n)%n]
	scene1 := Pick(hskkMidScenes, seed)
	scene2 := Pick(hskkMidScenes, seed+3)
	q1 := Pick(hskkMidQuestions, seed)
	q2 := Pick(hskkMidQuestions, seed+3)

	repeatCard := "听后重复：考官会读十个句子，每个句子只读一遍。请听完以后马上重复。"
	sceneCard := "看图说话：考试中这里是两张照片，本练习用文字描述代替。请根据每个场景说一段话（每段约一分半钟）：发生了什么？人物在做什么？你有什么想法？\n\n场景一：" + scene1 + "\n\n场景二：" + scene2
	questionCard := "回答问题：请回答下面两个问题，每个问题约两分钟。\n\n" + zhNumbered([]string{q1, q2})

	e := Exam{
		ID:    "hskk-intermediate",
		Title: Localized{"HSKK Intermediate · Speaking", "HSKK Mittelstufe · Sprechen"},
		Level: "B1",
		Note:  Localized{"HSKK 中级 (about HSK 3–4). The photo task uses written scenes; preparation is shortened.", "HSKK 中级 (etwa HSK 3–4). Statt Fotos gibt es kurze Szenenbeschreibungen; die Vorbereitung ist verkürzt."},
		Phases: []Phase{
			NewPhase("part1", Localized{"Part 1 · Listen and repeat", "Teil 1 · Hören und nachsprechen"}, PhaseDialog, 5*time.Minute,
				"HSKK Intermediate, Part 1 (听后重复). You are the examiner. Say the sentences below one at a time, exactly as written, at a clear, natural pace, each only once. After the candidate repeats a sentence (or tries to), say only the next sentence: no praise, no correction, no repeating, even if asked. After sentence 10, say that this part is over. Sentences:\n"+zhNumbered(sentences)),
			NewPhase("part2-prep", Localized{"Part 2 · Preparation", "Teil 2 · Vorbereitung"}, PhasePrep, 2*time.Minute, ""),
			NewPhase("part2", Localized{"Part 2 · Describe the picture", "Teil 2 · Bild beschreiben"}, PhaseMonologue, 3*time.Minute,
				"HSKK Intermediate, Part 2 (看图说话): the candidate talks about the two scenes on the card, about one and a half minutes each. Stay silent and listen."),
			NewPhase("part3-prep", Localized{"Part 3 · Preparation", "Teil 3 · Vorbereitung"}, PhasePrep, 1*time.Minute, ""),
			NewPhase("part3", Localized{"Part 3 · Answer questions", "Teil 3 · Fragen beantworten"}, PhaseMonologue, 4*time.Minute,
				"HSKK Intermediate, Part 3 (回答问题): the candidate answers the two questions on the card, about two minutes each. Stay silent and listen."),
		},
	}
	e.Phases[0].Card = repeatCard
	e.Phases[1].Card = sceneCard
	e.Phases[2].Card = sceneCard
	e.Phases[3].Card = questionCard
	e.Phases[4].Card = questionCard
	return e
}

// buildHSKKAdvanced follows HSKK 高级: 听后复述, 朗读, 回答问题.
func buildHSKKAdvanced(seed int) Exam {
	passages := []string{Pick(hskkAdvRetell, seed), Pick(hskkAdvRetell, seed+2), Pick(hskkAdvRetell, seed+4)}
	read := Pick(hskkAdvRead, seed)
	q1 := Pick(hskkAdvQuestions, seed)
	q2 := Pick(hskkAdvQuestions, seed+3)

	retellCard := "听后复述：考官会读三段话，每段只读一遍。每段听完以后，请用自己的话把内容复述出来。"
	readCard := "朗读：请先默读下面的短文，然后大声朗读。\n\n" + read
	questionCard := "回答问题：请回答下面两个问题，每个问题约两分半钟。\n\n" + zhNumbered([]string{q1, q2})

	e := Exam{
		ID:    "hskk-advanced",
		Title: Localized{"HSKK Advanced · Speaking", "HSKK Oberstufe · Sprechen"},
		Level: "C1",
		Note:  Localized{"HSKK 高级 (about HSK 5–6). Preparation time is shortened.", "HSKK 高级 (etwa HSK 5–6). Die Vorbereitungszeit ist verkürzt."},
		Phases: []Phase{
			NewPhase("part1", Localized{"Part 1 · Listen and retell", "Teil 1 · Hören und nacherzählen"}, PhaseDialog, 8*time.Minute,
				"HSKK Advanced, Part 1 (听后复述). You are the examiner. Read the passages below one at a time, exactly as written, at a natural pace, each only once. After each passage the candidate retells it in their own words: stay silent while they speak and do not comment, correct or help. When they have finished, read the next passage. After the third, say that this part is over. Passages:\n"+zhNumbered(passages)),
			NewPhase("part2-prep", Localized{"Part 2 · Preparation", "Teil 2 · Vorbereitung"}, PhasePrep, 1*time.Minute, ""),
			NewPhase("part2", Localized{"Part 2 · Read aloud", "Teil 2 · Vorlesen"}, PhaseMonologue, 2*time.Minute,
				"HSKK Advanced, Part 2 (朗读): the candidate reads the passage on the card aloud. Stay silent and listen."),
			NewPhase("part3-prep", Localized{"Part 3 · Preparation", "Teil 3 · Vorbereitung"}, PhasePrep, 2*time.Minute, ""),
			NewPhase("part3", Localized{"Part 3 · Answer questions", "Teil 3 · Fragen beantworten"}, PhaseMonologue, 5*time.Minute,
				"HSKK Advanced, Part 3 (回答问题): the candidate answers the two questions on the card, about two and a half minutes each. Stay silent and listen."),
		},
	}
	e.Phases[0].Card = retellCard
	e.Phases[1].Card = readCard
	e.Phases[2].Card = readCard
	e.Phases[3].Card = questionCard
	e.Phases[4].Card = questionCard
	return e
}
