// Package catalog holds the fixed product content: voices, role-play
// scenarios, exam formats, conversation topics and level guidance.
package catalog

import (
	"fmt"
	"strings"
	"time"
)

type Lang string

const (
	English Lang = "en"
	Spanish Lang = "es"
	Chinese Lang = "zh"
	German  Lang = "de"
	Russian Lang = "ru"
)

// Languages are the practice languages, in the order the setup screen shows them.
var Languages = []Lang{English, Spanish, Chinese, German, Russian}

var langNames = map[Lang]string{
	English: "English",
	Spanish: "Spanish",
	Chinese: "Mandarin Chinese (Simplified characters)",
	German:  "German",
	Russian: "Russian",
}

func (l Lang) Valid() bool { _, ok := langNames[l]; return ok }

// Name of the language in English (used inside prompts).
func (l Lang) Name() string { return langNames[l] }

// STTCode is the speech-recognition (Deepgram) language code.
func (l Lang) STTCode() string {
	if l == Chinese {
		return "zh-CN"
	}
	return string(l)
}

// Pack is the language-specific behaviour of a practice language. Each
// language registers one in Packs (see lang_*.go).
type Pack struct {
	// Preview is what a voice says when the learner plays its sample.
	Preview func(v Voice) string
	// Registers lists the cached greeting variants: "du"/"sie" for German,
	// a single "" for languages without a choice of address.
	Registers []string
	// Greeting is the short line that plays the moment a session starts.
	Greeting func(register string, v Voice) string
	// Address is the system-prompt line on how to address the learner
	// (informal/formal), or "" when nothing needs saying.
	Address func(register string, exam bool) string
}

// Packs holds the Pack of every practice language.
var Packs = map[Lang]Pack{}

// examBuilders are exams registered by the per-language files.
var examBuilders = map[string]func(seed int) Exam{}

// RegisterExam adds an exam format; BuildExam(id) then calls build.
func RegisterExam(id string, build func(seed int) Exam) {
	examBuilders[id] = build
}

// LevelAuto lets the partner work out the learner's level during the
// session instead of the learner choosing one.
const LevelAuto = "auto"

var Levels = []string{LevelAuto, "A1", "A2", "B1", "B2", "C1", "C2"}

func ValidLevel(l string) bool {
	for _, x := range Levels {
		if x == l {
			return true
		}
	}
	return false
}

// UILanguages are the interface languages (code → English name). The
// end-of-session report is written in the learner's interface language.
// Keep in sync with front/src/locales/languages.ts.
var UILanguages = map[string]string{
	"en": "English", "ar": "Arabic", "bn": "Bengali", "zh": "Simplified Chinese", "nl": "Dutch",
	"tl": "Filipino", "fr": "French", "de": "German", "hi": "Hindi", "id": "Indonesian",
	"it": "Italian", "ja": "Japanese", "kk": "Kazakh", "ko": "Korean", "ms": "Malay",
	"mr": "Marathi", "fa": "Persian", "pl": "Polish", "pt": "Brazilian Portuguese", "ru": "Russian",
	"es": "Spanish", "sw": "Swahili", "ta": "Tamil", "te": "Telugu", "th": "Thai",
	"tr": "Turkish", "uk": "Ukrainian", "ur": "Urdu", "uz": "Uzbek (Latin script)", "vi": "Vietnamese",
}

// Localized is a UI string in English and German. Other interface languages
// translate the English text (front/src/locales/dict/*.ts, "content").
type Localized struct {
	EN string `json:"en"`
	DE string `json:"de"`
}

type Voice struct {
	ID   string `json:"id"`   // Gemini prebuilt voice name
	Name string `json:"name"` // human name shown in the UI, in Latin letters
	// Native is the name in the language's own script (李娜, Анна), used
	// when the partner speaks; empty when Name is already native.
	Native string    `json:"native,omitempty"`
	Gender string    `json:"gender"`
	Desc   Localized `json:"desc"`
	// Recommended marks the default partner, so newcomers need not choose.
	Recommended bool `json:"recommended,omitempty"`
}

// Voices per target language: nine each (a 3×3 grid), chosen to be clearly
// distinct from each other. The first one is the recommended default.
var Voices = map[Lang][]Voice{
	German: {
		{ID: "Sulafat", Name: "Lena", Gender: "f", Desc: Localized{"warm, patient", "warm, geduldig"}, Recommended: true},
		{ID: "Charon", Name: "Jonas", Gender: "m", Desc: Localized{"calm, clear", "ruhig, deutlich"}},
		{ID: "Kore", Name: "Katrin", Gender: "f", Desc: Localized{"firm, precise", "bestimmt, genau"}},
		{ID: "Puck", Name: "Felix", Gender: "m", Desc: Localized{"upbeat, quick", "munter, flott"}},
		{ID: "Aoede", Name: "Mia", Gender: "f", Desc: Localized{"light, relaxed", "leicht, locker"}},
		{ID: "Orus", Name: "Lukas", Gender: "m", Desc: Localized{"firm, confident", "fest, selbstsicher"}},
		{ID: "Algieba", Name: "Matthias", Gender: "m", Desc: Localized{"smooth, low", "weich, tief"}},
		{ID: "Leda", Name: "Nele", Gender: "f", Desc: Localized{"young, bright", "jung, hell"}},
		{ID: "Vindemiatrix", Name: "Sabine", Gender: "f", Desc: Localized{"gentle, unhurried", "sanft, gemächlich"}},
	},
	English: {
		{ID: "Achernar", Name: "Grace", Gender: "f", Desc: Localized{"soft, calm", "weich, ruhig"}, Recommended: true},
		{ID: "Iapetus", Name: "Daniel", Gender: "m", Desc: Localized{"clear, steady", "klar, gleichmäßig"}},
		{ID: "Zephyr", Name: "Hannah", Gender: "f", Desc: Localized{"bright, lively", "hell, lebhaft"}},
		{ID: "Fenrir", Name: "Leo", Gender: "m", Desc: Localized{"fast, energetic", "schnell, energisch"}},
		{ID: "Gacrux", Name: "Margaret", Gender: "f", Desc: Localized{"mature, warm", "reif, warm"}},
		{ID: "Sadaltager", Name: "Oliver", Gender: "m", Desc: Localized{"measured, knowledgeable", "bedacht, kundig"}},
		{ID: "Laomedeia", Name: "Ruby", Gender: "f", Desc: Localized{"upbeat, cheerful", "fröhlich, munter"}},
		{ID: "Zubenelgenubi", Name: "Sam", Gender: "m", Desc: Localized{"casual, laid-back", "lässig, entspannt"}},
		{ID: "Alnilam", Name: "Henry", Gender: "m", Desc: Localized{"firm, assured", "fest, sicher"}},
	},
}

// SpokenName is the name the partner uses for itself.
func (v Voice) SpokenName() string {
	if v.Native != "" {
		return v.Native
	}
	return v.Name
}

func FindVoice(lang Lang, id string) (Voice, bool) {
	for _, v := range Voices[lang] {
		if v.ID == id {
			return v, true
		}
	}
	return Voice{}, false
}

func init() {
	Packs[English] = Pack{
		Preview: func(v Voice) string {
			return fmt.Sprintf("Hi, I'm %s! Nice to meet you. What would you like to talk about today?", v.Name)
		},
		Registers: []string{""},
		Greeting: func(_ string, v Voice) string {
			return fmt.Sprintf("Hi there! I'm %s. Great to have you here.", v.Name)
		},
		Address: func(string, bool) string { return "" },
	}
	Packs[German] = Pack{
		Preview: func(v Voice) string {
			return fmt.Sprintf("Hallo, ich bin %s! Schön, dass du da bist. Worüber möchtest du heute sprechen?", v.Name)
		},
		Registers: []string{"du", "sie"},
		Greeting: func(register string, v Voice) string {
			if register == "sie" {
				return fmt.Sprintf("Guten Tag! Ich bin %s. Schön, dass Sie da sind.", v.Name)
			}
			return fmt.Sprintf("Hallo! Ich bin %s. Schön, dass du da bist.", v.Name)
		},
		Address: func(register string, exam bool) string {
			if register == "sie" || exam {
				return "REGISTER: Address the learner formally with \"Sie\" (and \"Ihr/Ihnen\") throughout. Never switch to \"du\".\n"
			}
			return "REGISTER: Address the learner informally with \"du\" throughout.\n"
		},
	}
}

// PreviewText is what a voice says when the learner clicks it.
func PreviewText(lang Lang, v Voice) string {
	return Packs[lang].Preview(v)
}

// GreetingKey identifies a cached opening greeting.
type GreetingKey struct {
	Lang     Lang
	Register string // "du", "sie" (German) or ""
}

func GreetingKeys() []GreetingKey {
	var keys []GreetingKey
	for _, l := range Languages {
		for _, r := range Packs[l].Registers {
			keys = append(keys, GreetingKey{l, r})
		}
	}
	return keys
}

// GreetingText is the short, pre-generated line that plays the moment a
// session starts. The mode-specific opener follows it.
func GreetingText(k GreetingKey, v Voice) string {
	return Packs[k.Lang].Greeting(k.Register, v)
}

// AddressRule is the system-prompt line on how to address the learner.
func AddressRule(lang Lang, register string, exam bool) string {
	if p, ok := Packs[lang]; ok && p.Address != nil {
		return p.Address(register, exam)
	}
	return ""
}

// HasRegister reports whether the learner picks informal or formal address.
func HasRegister(lang Lang) bool { return len(Packs[lang].Registers) > 1 }

// LevelGuide returns the prompt guidance for a CEFR level.
func LevelGuide(level string) string {
	switch level {
	case "A1":
		return "The learner is a beginner (CEFR A1). Use only very common everyday words, present tense, and sentences of at most 8 words. One idea per sentence. Ask simple, concrete questions that can be answered with a few words. If the learner seems lost, offer two options to choose from."
	case "A2":
		return "The learner is elementary (CEFR A2). Use common everyday vocabulary, simple present and past (Perfekt in German), short sentences of at most 12 words. Ask concrete questions about routines, experiences and plans."
	case "B1":
		return "The learner is intermediate (CEFR B1). Use natural everyday language with some common idioms, connectors (because, although, weil, obwohl) and all basic tenses. Ask open questions that invite reasons and short stories."
	case "B2":
		return "The learner is upper-intermediate (CEFR B2). Speak naturally with varied vocabulary and complex sentences. Ask for opinions, comparisons and justifications, and occasionally challenge a point politely."
	case "C2":
		return "The learner is proficient (CEFR C2, near-native). Speak exactly as you would with an educated native speaker: full native pace, rich idiom, irony, register shifts and complex abstract topics. Challenge their arguments, ask for subtle distinctions and expect precise, sophisticated language."
	case LevelAuto:
		return "The learner has not chosen a level: work it out from how they speak and adapt continuously. Open with a clear, friendly question at about CEFR B1. After each answer, adjust: if they answer with single words, struggle or make basic errors, simplify (shorter sentences, everyday words, offer choices); if they answer fluently with complex sentences, raise the level (richer vocabulary, idioms, abstract and opinion questions). Always aim one small step above what they just showed. Never mention the level or that you are assessing them."
	default:
		return "The learner is advanced (CEFR C1). Speak like an articulate native speaker: idiomatic, nuanced, with abstract topics welcome. Push for precision, hypotheticals and well-structured arguments."
	}
}

// SpeechStyle is the TTS delivery direction for a level.
func SpeechStyle(level string) string {
	switch level {
	case "A1":
		return "Speak slowly and very clearly, like a patient teacher, with short pauses between phrases. Warm and encouraging."
	case "A2":
		return "Speak slowly and clearly with a friendly, encouraging tone."
	case "B1":
		return "Speak at a calm, natural pace in a friendly conversational tone."
	case "B2", LevelAuto:
		return "Speak at a natural conversational pace, relaxed and friendly."
	default:
		return "Speak at a lively, natural native pace, relaxed and engaged."
	}
}

// Topic is a suggested free-conversation topic.
type Topic struct {
	ID    string    `json:"id"`
	Label Localized `json:"label"`
	// Prompt describes the topic to the conversation partner.
	Prompt string `json:"-"`
}

var Topics = map[Lang][]Topic{
	German: {
		{"wochenende", Localized{"Your last weekend", "Dein letztes Wochenende"}, "what the learner did last weekend"},
		{"essen", Localized{"Food and cooking", "Essen und Kochen"}, "food, cooking and favourite dishes"},
		{"wohnen", Localized{"Where you live", "Wo du wohnst"}, "the learner's town, flat or neighbourhood"},
		{"arbeit", Localized{"Work or studies", "Arbeit oder Studium"}, "the learner's job or studies"},
		{"reisen", Localized{"Travel", "Reisen"}, "travel experiences and dream destinations"},
		{"deutschland", Localized{"Life in Germany", "Leben in Deutschland"}, "everyday life and culture in German-speaking countries"},
		{"freizeit", Localized{"Hobbies", "Hobbys und Freizeit"}, "hobbies and free time"},
		{"pläne", Localized{"Plans for the year", "Pläne für dieses Jahr"}, "the learner's plans and goals for this year"},
	},
	English: {
		{"weekend", Localized{"Your last weekend", "Dein letztes Wochenende"}, "what the learner did last weekend"},
		{"food", Localized{"Food and cooking", "Essen und Kochen"}, "food, cooking and favourite dishes"},
		{"home", Localized{"Where you live", "Wo du wohnst"}, "the learner's town, home or neighbourhood"},
		{"work", Localized{"Work or studies", "Arbeit oder Studium"}, "the learner's job or studies"},
		{"travel", Localized{"Travel", "Reisen"}, "travel experiences and dream destinations"},
		{"films", Localized{"Films and series", "Filme und Serien"}, "films, series and books the learner likes"},
		{"tech", Localized{"Technology in daily life", "Technik im Alltag"}, "how technology shapes daily life"},
		{"goals", Localized{"Plans for the year", "Pläne für dieses Jahr"}, "the learner's plans and goals for this year"},
	},
}

func FindTopic(lang Lang, id string) (Topic, bool) {
	for _, t := range Topics[lang] {
		if t.ID == id {
			return t, true
		}
	}
	return Topic{}, false
}

// Scenario is a role-play.
type Scenario struct {
	ID    string    `json:"id"`
	Title Localized `json:"title"`
	// Task is shown to the learner during the session.
	Task Localized `json:"task"`
	// Role, Setting and Goal brief the conversation partner.
	Role    string `json:"-"`
	Setting string `json:"-"`
	Goal    string `json:"-"`
}

var Scenarios = map[Lang][]Scenario{
	German: {
		{
			ID:    "baeckerei",
			Title: Localized{"At the bakery", "In der Bäckerei"},
			Task:  Localized{"Buy bread for breakfast for three people and one piece of cake. Ask what is fresh today and pay.", "Kauf Brötchen für ein Frühstück zu dritt und ein Stück Kuchen. Frag, was heute frisch ist, und bezahle."},
			Role:  "a friendly baker at the counter of a small neighbourhood bakery (Bäckerei Hoffmann) in Leipzig on a Saturday morning",
			Setting: "Today you have Brötchen (0,45 €), Laugenbrezeln (0,95 €), Vollkornbrot (4,20 €), " +
				"Apfelkuchen and Käsekuchen (2,80 € pro Stück). The Mohnbrötchen are sold out. You accept cash and card.",
			Goal: "Serve the customer, ask follow-up questions (wie viele, sonst noch etwas, hier essen oder mitnehmen), state prices and take payment.",
		},
		{
			ID:      "arzt",
			Title:   Localized{"Doctor's appointment", "Arzttermin"},
			Task:    Localized{"Call the practice: you have had a sore throat and fever for two days. Get an appointment that fits your schedule.", "Ruf in der Praxis an: Du hast seit zwei Tagen Halsschmerzen und Fieber. Mach einen Termin, der in deinen Kalender passt."},
			Role:    "the receptionist (medizinische Fachangestellte) at the general practice of Dr. Weber, answering the phone",
			Setting: "Free slots: tomorrow 8:15 and 16:40, Thursday 10:30. You need the patient's name, date of birth and insurance type (gesetzlich or privat). Remind them to bring the Versichertenkarte.",
			Goal:    "Ask about symptoms briefly, offer slots, agree on one, collect the patient details and confirm.",
		},
		{
			ID:      "wohnung",
			Title:   Localized{"Flat viewing", "Wohnungsbesichtigung"},
			Task:    Localized{"You are viewing a two-room flat. Ask about the rent, extra costs, the deposit and when you could move in. Say why you would be a good tenant.", "Du besichtigst eine Zweizimmerwohnung. Frag nach Miete, Nebenkosten, Kaution und Einzugstermin. Erklär, warum du eine gute Mieterin oder ein guter Mieter wärst."},
			Role:    "the landlord, Herr Krüger, showing a flat in Köln-Ehrenfeld",
			Setting: "2 Zimmer, 54 m², 3. Stock ohne Aufzug, Balkon zum Hof. Kaltmiete 780 €, Nebenkosten 190 €, Kaution drei Kaltmieten. Frei ab dem 1. des übernächsten Monats. Pets only after agreement. Many people are interested.",
			Goal:    "Show the flat, answer questions honestly, and ask the visitor about their job, income and why they want to move.",
		},
		{
			ID:      "bewerbung",
			Title:   Localized{"Job interview", "Bewerbungsgespräch"},
			Task:    Localized{"Interview for a job you would like. Introduce yourself, talk about your experience and strengths, and ask one question about the job.", "Du hast ein Vorstellungsgespräch für eine Stelle, die dich interessiert. Stell dich vor, sprich über Erfahrung und Stärken und stell eine Frage zur Stelle."},
			Role:    "Frau Lehmann, team lead in a mid-sized company, conducting a first job interview",
			Setting: "Let the candidate name the position they are applying for in their first answer and adapt to it. The interview is professional but friendly.",
			Goal:    "Ask typical interview questions one at a time: introduction, experience, strengths and weaknesses, motivation, availability. Answer the candidate's questions.",
		},
		{
			ID:      "buergeramt",
			Title:   Localized{"Registration office", "Bürgeramt"},
			Task:    Localized{"You have moved and must register your new address (Anmeldung). Find out which documents you need and complete the appointment.", "Du bist umgezogen und musst deine neue Adresse anmelden. Finde heraus, welche Unterlagen du brauchst, und erledige den Termin."},
			Role:    "a clerk at the Bürgeramt in Berlin-Pankow, efficient and correct but not unfriendly",
			Setting: "Required: Personalausweis or Reisepass, Wohnungsgeberbestätigung signed by the landlord, completed Anmeldeformular. The registration certificate (Meldebescheinigung) is printed immediately and is free.",
			Goal:    "Ask for the documents, check them, ask for missing details (Einzugsdatum, frühere Adresse, Familienstand), and finish the registration.",
		},
		{
			ID:      "restaurant",
			Title:   Localized{"Restaurant", "Im Restaurant"},
			Task:    Localized{"Order a starter, a main course and a drink. Ask for a recommendation, mention one food preference and pay at the end.", "Bestell eine Vorspeise, ein Hauptgericht und ein Getränk. Frag nach einer Empfehlung, nenne einen Essenswunsch und bezahle am Ende."},
			Role:    "a waiter in a traditional restaurant (Gasthaus Zum Anker) in Hamburg",
			Setting: "Today's specials: Kartoffelsuppe (5,90 €), Labskaus (14,50 €), Scholle mit Bratkartoffeln (18,90 €), vegetarische Käsespätzle (12,80 €). Drinks: Apfelschorle 3,40 €, Pils 3,90 €, Wasser 2,90 €.",
			Goal:    "Greet, take the drink order first, then food, handle special requests, and bring the bill at the end (zusammen oder getrennt).",
		},
	},
	English: {
		{
			ID:      "interview",
			Title:   Localized{"Job interview", "Vorstellungsgespräch"},
			Task:    Localized{"Interview for a job you would like. Introduce yourself, describe your experience and strengths, and ask one question about the role.", "Du hast ein Vorstellungsgespräch auf Englisch. Stell dich vor, beschreib Erfahrung und Stärken und stell eine Frage zur Stelle."},
			Role:    "Ms Patel, a hiring manager at a mid-sized company in Manchester, conducting a first-round interview",
			Setting: "Let the candidate name the position in their first answer and adapt to it. Professional but warm.",
			Goal:    "Ask common interview questions one at a time: background, a challenge they handled, strengths, why this role, availability. Answer their questions.",
		},
		{
			ID:      "restaurant",
			Title:   Localized{"Restaurant", "Im Restaurant"},
			Task:    Localized{"Order a starter, a main and a drink. Ask for a recommendation, mention an allergy or preference, and ask for the bill.", "Bestell eine Vorspeise, ein Hauptgericht und ein Getränk. Frag nach einer Empfehlung, nenne eine Allergie oder Vorliebe und frag nach der Rechnung."},
			Role:    "a server at a busy neighbourhood bistro in London",
			Setting: "Specials: tomato soup (£6), fish and chips (£16), mushroom risotto (£14), lamb burger (£15). Drinks: lemonade £3.50, house wine £7, sparkling water £3. The risotto contains nuts.",
			Goal:    "Greet, take drinks then food, handle allergies carefully, check on the meal, and bring the bill.",
		},
		{
			ID:      "doctor",
			Title:   Localized{"At the doctor's", "Beim Arzt"},
			Task:    Localized{"Explain to the doctor that you have had headaches and trouble sleeping for a week. Answer their questions and ask what you should do.", "Erklär dem Arzt, dass du seit einer Woche Kopfschmerzen hast und schlecht schläfst. Beantworte die Fragen und frag, was du tun sollst."},
			Role:    "Dr Morgan, a general practitioner in a calm, friendly practice",
			Setting: "A routine 10-minute appointment. Nothing serious, likely stress and screen time. Give practical advice; do not prescribe strong medication.",
			Goal:    "Ask about symptoms, duration, sleep, work and habits one question at a time, then give clear advice and check understanding.",
		},
		{
			ID:      "travel",
			Title:   Localized{"Travel trouble", "Reiseprobleme"},
			Task:    Localized{"Your connecting flight was cancelled. At the airline desk, find out your options and get rebooked onto a flight that works for you.", "Dein Anschlussflug wurde gestrichen. Kläre am Schalter deine Möglichkeiten und lass dich auf einen passenden Flug umbuchen."},
			Role:    "an airline service agent at Dublin Airport during a busy evening",
			Setting: "The 19:40 flight to Edinburgh is cancelled due to weather. Options: 06:15 tomorrow (seats available) with a hotel voucher, or 21:50 tonight via London (tight, one seat left). Meal voucher €15.",
			Goal:    "Apologise, explain options clearly, answer questions, and complete the rebooking.",
		},
		{
			ID:      "smalltalk",
			Title:   Localized{"Small talk", "Smalltalk"},
			Task:    Localized{"You meet a new colleague in the office kitchen. Keep the conversation going for a few minutes and find two things you have in common.", "Du triffst eine neue Kollegin in der Büroküche. Halte das Gespräch ein paar Minuten am Laufen und finde zwei Gemeinsamkeiten."},
			Role:    "Chris, a friendly colleague from another team who just joined the company",
			Setting: "Monday morning, both of you are making coffee. You recently moved to the city, like hiking and cooking, and have a dog called Biscuit.",
			Goal:    "Make relaxed small talk: weekend, the city, work, hobbies. Share about yourself too and react naturally.",
		},
	},
}

func FindScenario(lang Lang, id string) (Scenario, bool) {
	for _, s := range Scenarios[lang] {
		if s.ID == id {
			return s, true
		}
	}
	return Scenario{}, false
}

// PhaseKind controls turn-taking during an exam phase.
type PhaseKind string

const (
	PhaseDialog    PhaseKind = "dialog"    // normal turn-taking
	PhasePrep      PhaseKind = "prep"      // silent preparation time, nothing is answered
	PhaseMonologue PhaseKind = "monologue" // the learner speaks; the examiner stays silent
)

type Phase struct {
	ID       string        `json:"id"`
	Title    Localized     `json:"title"`
	Kind     PhaseKind     `json:"kind"`
	Duration time.Duration `json:"-"`
	Seconds  int           `json:"seconds"`
	// Brief tells the examiner what to do in this phase.
	Brief string `json:"-"`
	// Card is shown to the learner (task card, cue card). Filled per session.
	Card string `json:"card,omitempty"`
	// Discussion marks a part where the examiner reacts to the candidate's
	// ideas (follow-up questions, arguing a position) instead of asking set
	// questions. These parts use the conversation model; the rest of an exam
	// uses the cheaper exam model.
	Discussion bool `json:"-"`
}

// AsDiscussion returns the phase marked as a discussion part.
func (ph Phase) AsDiscussion() Phase {
	ph.Discussion = true
	return ph
}

type Exam struct {
	ID     string    `json:"id"`
	Title  Localized `json:"title"`
	Level  string    `json:"level"`
	Note   Localized `json:"note,omitempty"`
	Phases []Phase   `json:"phases"`
}

func p(id string, title Localized, kind PhaseKind, d time.Duration, brief string) Phase {
	return Phase{ID: id, Title: title, Kind: kind, Duration: d, Seconds: int(d / time.Second), Brief: brief}
}

// ExamIDs per language.
var ExamIDs = map[Lang][]string{
	German:  {"goethe-b1", "goethe-b2"},
	English: {"ielts-academic", "ielts-general"},
}

// GoetheB1Plans, GoetheB1Talks etc. are task pools; one is picked per session.
var (
	goetheB1Plans = []string{
		"Eine Kollegin aus Ihrem Kurs hat Geburtstag. Planen Sie gemeinsam eine kleine Überraschungsfeier: Wann? Wo? Essen und Getränke? Geschenk? Wer macht was?",
		"Ein Freund zieht am Samstag um. Planen Sie gemeinsam, wie Sie ihm helfen: Uhrzeit? Transporter? Werkzeug und Kartons? Essen für die Helfer?",
		"Sie möchten mit Ihrem Deutschkurs einen Tagesausflug machen. Planen Sie gemeinsam: Wohin? Wie fahren Sie hin? Was kostet es? Was nehmen Sie mit?",
	}
	goetheB1Talks = []string{
		"Thema: Sollten Kinder schon in der Grundschule ein eigenes Handy haben? Folie 1: Thema vorstellen. Folie 2: eigene Erfahrungen. Folie 3: Situation in Ihrem Heimatland. Folie 4: Vor- und Nachteile, Ihre Meinung. Folie 5: Abschluss und Dank.",
		"Thema: Homeoffice – mehr Freiheit oder mehr Stress? Folie 1: Thema vorstellen. Folie 2: eigene Erfahrungen. Folie 3: Situation in Ihrem Heimatland. Folie 4: Vor- und Nachteile, Ihre Meinung. Folie 5: Abschluss und Dank.",
		"Thema: Mit dem Fahrrad zur Arbeit – eine gute Idee? Folie 1: Thema vorstellen. Folie 2: eigene Erfahrungen. Folie 3: Situation in Ihrem Heimatland. Folie 4: Vor- und Nachteile, Ihre Meinung. Folie 5: Abschluss und Dank.",
	}
	goetheB2Talks = []string{
		"Thema: Sollten Städte Autos aus der Innenstadt verbannen? Strukturieren Sie Ihren Vortrag: Einleitung, Situation in Ihrem Heimatland, Vor- und Nachteile mit Beispielen, Ihre begründete Meinung, Schluss.",
		"Thema: Ist lebenslanges Lernen heute Pflicht? Strukturieren Sie Ihren Vortrag: Einleitung, Situation in Ihrem Heimatland, Vor- und Nachteile mit Beispielen, Ihre begründete Meinung, Schluss.",
		"Thema: Sollte ein soziales Jahr für junge Menschen verpflichtend sein? Strukturieren Sie Ihren Vortrag: Einleitung, Situation in Ihrem Heimatland, Vor- und Nachteile mit Beispielen, Ihre begründete Meinung, Schluss.",
	}
	goetheB2Discussions = []string{
		"Diskussion: Sollte Fast Food in Schulkantinen verboten werden?",
		"Diskussion: Sollten Museen keinen Eintritt mehr kosten?",
		"Diskussion: Soll die Vier-Tage-Woche zur Regel werden?",
	}
	// IELTS Speaking has the same three parts in both versions; the pools
	// lean towards study life (Academic) or everyday life and work (General
	// Training) so each option practises the topics its candidates expect.
	ieltsAcademicPart1 = []string{"your studies", "your hometown", "reading habits", "learning languages", "your home", "using the internet for study"}
	ieltsAcademicCue   = []string{
		"Describe a skill you learned that took a long time to master.\nYou should say:\n– what the skill is\n– when and how you learned it\n– what difficulties you had\nand explain why it was worth the effort.",
		"Describe a subject you enjoyed studying at school or university.\nYou should say:\n– what the subject was\n– who taught it\n– what you learned\nand explain why you enjoyed it.",
		"Describe a book or article that taught you something important.\nYou should say:\n– what it was\n– when you read it\n– what it was about\nand explain what you learned from it.",
		"Describe a scientific discovery or invention that changed people's lives.\nYou should say:\n– what it is\n– when you first heard about it\n– how people use it\nand explain why it is important.",
	}
	ieltsGeneralPart1 = []string{"your hometown", "your job", "your home", "how you spend weekends", "shopping", "cooking"}
	ieltsGeneralCue   = []string{
		"Describe a place you visited that you would like to return to.\nYou should say:\n– where it is\n– when you went there\n– what you did there\nand explain why you would like to go back.",
		"Describe a person who has helped you in your work or daily life.\nYou should say:\n– who this person is\n– how you know them\n– what they did for you\nand explain why you are grateful to them.",
		"Describe a time you had to solve a problem at work or at home.\nYou should say:\n– what the problem was\n– when it happened\n– what you did\nand explain how you felt about the result.",
		"Describe a local event or festival you enjoy.\nYou should say:\n– what it is\n– when and where it takes place\n– what people do there\nand explain why you enjoy it.",
	}
)

func pick(pool []string, seed int) string { return pool[((seed%len(pool))+len(pool))%len(pool)] }

// Pick returns one item of a task pool for this session's seed.
func Pick(pool []string, seed int) string { return pick(pool, seed) }

// NewPhase builds an exam phase; brief tells the examiner what to do.
func NewPhase(id string, title Localized, kind PhaseKind, d time.Duration, brief string) Phase {
	return p(id, title, kind, d, brief)
}

// BuildExam returns the exam with phase cards drawn from the task pools.
func BuildExam(id string, seed int) (Exam, bool) {
	if b, ok := examBuilders[id]; ok {
		return finalize(b(seed)), true
	}
	switch id {
	case "goethe-b1":
		plan := pick(goetheB1Plans, seed)
		talk := pick(goetheB1Talks, seed)
		e := Exam{ID: id, Title: Localized{"Goethe-Zertifikat B1 · Speaking", "Goethe-Zertifikat B1 · Sprechen"}, Level: "B1", Phases: []Phase{
			p("teil1", Localized{"Part 1 · Planning something together", "Teil 1 · Gemeinsam etwas planen"}, PhaseDialog, 3*time.Minute,
				"You are the exam partner in Goethe B1 Sprechen Teil 1. Plan the task on the card together with the candidate: make suggestions, react to theirs, sometimes disagree politely, and make sure every point gets discussed. Keep each turn short so the candidate speaks at least half the time."),
			p("teil2-prep", Localized{"Part 2 · Preparation", "Teil 2 · Vorbereitung"}, PhasePrep, 1*time.Minute, ""),
			p("teil2", Localized{"Part 2 · Presentation", "Teil 2 · Präsentation"}, PhaseMonologue, 3*time.Minute,
				"The candidate gives a short presentation on the card topic. Stay silent and listen."),
			p("teil3", Localized{"Part 3 · Discussing the presentation", "Teil 3 · Über die Präsentation sprechen"}, PhaseDialog, 2*time.Minute,
				"Goethe B1 Sprechen Teil 3: first give brief feedback on the candidate's presentation (one sentence), then ask one or two follow-up questions about it. Answer their questions if they ask any.").AsDiscussion(),
		}}
		e.Phases[0].Card = plan
		e.Phases[1].Card = talk
		e.Phases[2].Card = talk
		e.Phases[3].Card = talk
		return finalize(e), true
	case "goethe-b2":
		talk := pick(goetheB2Talks, seed)
		disc := pick(goetheB2Discussions, seed+1)
		e := Exam{ID: id, Title: Localized{"Goethe-Zertifikat B2 · Speaking", "Goethe-Zertifikat B2 · Sprechen"}, Level: "B2", Phases: []Phase{
			p("teil1-prep", Localized{"Part 1 · Preparation", "Teil 1 · Vorbereitung"}, PhasePrep, 1*time.Minute, ""),
			p("teil1", Localized{"Part 1 · Giving a talk", "Teil 1 · Vortrag halten"}, PhaseMonologue, 4*time.Minute,
				"The candidate gives a structured talk on the card topic. Stay silent and listen."),
			p("teil1-fragen", Localized{"Part 1 · Questions", "Teil 1 · Rückfragen"}, PhaseDialog, 1*time.Minute,
				"Ask one or two follow-up questions about the candidate's talk, as the exam partner would.").AsDiscussion(),
			p("teil2", Localized{"Part 2 · Discussion", "Teil 2 · Diskussion"}, PhaseDialog, 5*time.Minute,
				"Goethe B2 Sprechen Teil 2: discuss the card question with the candidate. Take a clear position, give arguments, react to their arguments, sometimes disagree, and try to reach a conclusion together. Keep turns short.").AsDiscussion(),
		}}
		e.Phases[0].Card = talk
		e.Phases[1].Card = talk
		e.Phases[2].Card = talk
		e.Phases[3].Card = disc
		return finalize(e), true
	case "ielts-academic":
		return buildIELTS(id, Localized{"IELTS Academic · Speaking", "IELTS Academic · Sprechen"},
			Localized{"For university study. Topics lean towards education, learning and ideas.", "Für das Studium. Themen rund um Bildung, Lernen und Ideen."},
			ieltsAcademicPart1, ieltsAcademicCue, "education, learning, research and ideas", seed), true
	case "ielts-general":
		return buildIELTS(id, Localized{"IELTS General Training · Speaking", "IELTS General Training · Sprechen"},
			Localized{"For work and migration. Topics lean towards everyday life, work and travel.", "Für Arbeit und Migration. Themen rund um Alltag, Beruf und Reisen."},
			ieltsGeneralPart1, ieltsGeneralCue, "everyday life, work, community and travel", seed), true
	}
	return Exam{}, false
}

// buildIELTS assembles the three-part IELTS Speaking test, which has the
// same structure for Academic and General Training.
func buildIELTS(id string, title, note Localized, part1, cues []string, part3Focus string, seed int) Exam {
	topicA := pick(part1, seed)
	topicB := pick(part1, seed+3)
	cue := pick(cues, seed)
	e := Exam{ID: id, Title: title, Level: "B2", Note: note, Phases: []Phase{
		p("part1", Localized{"Part 1 · Introduction and interview", "Teil 1 · Einführung und Interview"}, PhaseDialog, 4*time.Minute,
			"IELTS Speaking Part 1. You are the examiner. Ask short questions about familiar topics, one at a time, and move on after each answer without commenting on it. Topics: "+topicA+", then "+topicB+"."),
		p("part2-prep", Localized{"Part 2 · Preparation", "Teil 2 · Vorbereitung"}, PhasePrep, 1*time.Minute, ""),
		p("part2", Localized{"Part 2 · Long turn", "Teil 2 · Langer Redebeitrag"}, PhaseMonologue, 2*time.Minute,
			"IELTS Speaking Part 2: the candidate speaks for up to two minutes on the cue card. Stay silent and listen."),
		p("part3", Localized{"Part 3 · Discussion", "Teil 3 · Diskussion"}, PhaseDialog, 4*time.Minute,
			"IELTS Speaking Part 3. Ask abstract, discussion-style questions connected to the Part 2 topic, one at a time, focusing on "+part3Focus+". Ask the candidate to justify, compare and speculate. Do not give your own opinion at length.").AsDiscussion(),
	}}
	e.Phases[0].Card = "Topics: " + topicA + ", " + topicB
	e.Phases[1].Card = cue
	e.Phases[2].Card = cue
	e.Phases[3].Card = cue
	return finalize(e)
}

func finalize(e Exam) Exam {
	for i := range e.Phases {
		e.Phases[i].Seconds = int(e.Phases[i].Duration / time.Second)
	}
	return e
}

// ExamSummary is what the setup screen lists.
type ExamSummary struct {
	ID       string     `json:"id"`
	Title    Localized  `json:"title"`
	Level    string     `json:"level"`
	Minutes  int        `json:"minutes"`
	Note     *Localized `json:"note,omitempty"`
	Overview []string   `json:"overview"`
}

func ExamSummaries(lang Lang) []ExamSummary {
	var out []ExamSummary
	for _, id := range ExamIDs[lang] {
		e, _ := BuildExam(id, 0)
		total := 0
		var parts []string
		for _, ph := range e.Phases {
			total += ph.Seconds
			parts = append(parts, ph.ID)
		}
		sum := ExamSummary{ID: id, Title: e.Title, Level: e.Level, Minutes: (total + 59) / 60, Overview: parts}
		if e.Note.EN != "" {
			note := e.Note
			sum.Note = &note
		}
		out = append(out, sum)
	}
	return out
}

// FillerWords counted for the fluency report (lower case, without punctuation).
var FillerWords = map[string]bool{
	"uh": true, "um": true, "uhm": true, "umm": true, "er": true, "erm": true, "hmm": true, "mm": true, "mhm": true,
	"äh": true, "ähm": true, "öh": true, "öhm": true, "hm": true, "eh": true, "ehm": true, "ah": true,
	"em": true, "mmm": true, // Spanish
	"э": true, "ээ": true, "эм": true, "эмм": true, "ммм": true, "хм": true, // Russian
	"嗯": true, "呃": true, "额": true, "唔": true, // Chinese
}

// IsFiller reports whether a transcribed word is a filler sound.
func IsFiller(w string) bool {
	w = strings.ToLower(strings.Trim(w, ".,!?;:…\"'()-–"))
	return FillerWords[w]
}
