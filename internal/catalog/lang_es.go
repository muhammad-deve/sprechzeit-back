package catalog

import (
	"fmt"
	"time"
)

// Spanish: voices, address, topics, role-plays (Spain and Latin America) and
// the DELE B1/B2 speaking test ("Prueba 4: Expresión e interacción orales").

func init() {
	Voices[Spanish] = []Voice{
		{ID: "Aoede", Name: "Lucía", Gender: "f", Desc: Localized{"light, friendly", "leicht, freundlich"}, Recommended: true},
		{ID: "Iapetus", Name: "Mateo", Gender: "m", Desc: Localized{"clear, steady", "klar, gleichmäßig"}},
		{ID: "Zephyr", Name: "Valentina", Gender: "f", Desc: Localized{"bright, lively", "hell, lebhaft"}},
		{ID: "Puck", Name: "Diego", Gender: "m", Desc: Localized{"upbeat, quick", "munter, flott"}},
		{ID: "Vindemiatrix", Name: "Carmen", Gender: "f", Desc: Localized{"gentle, unhurried", "sanft, gemächlich"}},
		{ID: "Algieba", Name: "Javier", Gender: "m", Desc: Localized{"smooth, low", "weich, tief"}},
		{ID: "Laomedeia", Name: "Sofía", Gender: "f", Desc: Localized{"upbeat, cheerful", "fröhlich, munter"}},
		{ID: "Umbriel", Name: "Andrés", Gender: "m", Desc: Localized{"easygoing, warm", "entspannt, warm"}},
		{ID: "Kore", Name: "Isabel", Gender: "f", Desc: Localized{"firm, precise", "bestimmt, genau"}},
	}

	Packs[Spanish] = Pack{
		Preview: func(v Voice) string {
			return fmt.Sprintf("¡Hola, soy %s! %s de conocerte. ¿De qué quieres hablar hoy?", v.SpokenName(), esPleased(v))
		},
		Registers: []string{""},
		Greeting: func(_ string, v Voice) string {
			return fmt.Sprintf("¡Hola! Soy %s. ¡Qué bien que estés aquí!", v.SpokenName())
		},
		Address: func(_ string, exam bool) string {
			if exam {
				return "REGISTER: Address the candidate formally with \"usted\" throughout, as a DELE examiner does. Never switch to \"tú\".\n"
			}
			return "REGISTER: Address the learner informally with \"tú\" throughout. Use neutral international Spanish that learners of both Spain and Latin America understand; avoid \"vosotros\" and strong regionalisms.\n"
		},
	}

	Topics[Spanish] = []Topic{
		{"fin-de-semana", Localized{"Your last weekend", "Dein letztes Wochenende"}, "what the learner did last weekend"},
		{"comida", Localized{"Food and cooking", "Essen und Kochen"}, "food, cooking and favourite dishes, including Spanish and Latin American classics like tortilla, paella, tacos and empanadas"},
		{"donde-vives", Localized{"Where you live", "Wo du wohnst"}, "the learner's town, flat or neighbourhood"},
		{"trabajo", Localized{"Work or studies", "Arbeit oder Studium"}, "the learner's job or studies"},
		{"viajes", Localized{"Travel", "Reisen"}, "travel experiences and dream destinations in Spain and Latin America, for example Barcelona, Cuzco or Mexico City"},
		{"vida-hispana", Localized{"Life in Spanish-speaking countries", "Leben in spanischsprachigen Ländern"}, "everyday life in Spanish-speaking countries: late dinners, the siesta, family Sundays, café culture and how it compares with the learner's country"},
		{"fiestas", Localized{"Holidays and traditions", "Feste und Traditionen"}, "holidays and traditions such as Día de Muertos, the Reyes Magos, Semana Santa or local festivals, and how the learner celebrates at home"},
		{"musica-cine", Localized{"Music, films and series", "Musik, Filme und Serien"}, "music, films and series the learner likes, including Spanish-language artists and shows they may know"},
	}

	Scenarios[Spanish] = []Scenario{
		{
			ID:      "tapas",
			Title:   Localized{"At a tapas bar", "In der Tapas-Bar"},
			Task:    Localized{"Order tapas for two people and two drinks. Ask what the waiter recommends, mention one thing you cannot eat and ask for the bill.", "Bestell Tapas für zwei Personen und zwei Getränke. Frag, was der Kellner empfiehlt, sag, was du nicht essen kannst, und bitte um die Rechnung."},
			Role:    "a quick, friendly waiter at the busy tapas bar «La Tasca de Lavapiés» in Madrid on a Friday evening",
			Setting: "Tapas: patatas bravas 5,50 €, tortilla de patatas 4,80 €, croquetas de jamón (6) 7,00 €, pimientos de Padrón 6,00 €, gambas al ajillo 9,50 €, pan con tomate 3,00 €. Drinks: caña 2,50 €, copa de vino tinto 3,20 €, agua 1,80 €, tinto de verano 3,00 €. The croquetas contain milk and ham; the bravas are vegan. The kitchen closes at 23:30. Card or cash.",
			Goal:    "Greet the guests, recommend two or three tapas, take the order, answer questions about ingredients, and bring the bill at the end.",
		},
		{
			ID:      "farmacia",
			Title:   Localized{"At the pharmacy", "In der Apotheke"},
			Task:    Localized{"You have had a cough and a sore throat for three days. Explain your symptoms, ask what helps and how to take it, and pay.", "Du hast seit drei Tagen Husten und Halsschmerzen. Beschreib deine Symptome, frag, was hilft und wie man es nimmt, und bezahle."},
			Role:    "an attentive pharmacist (farmacéutica) in a neighbourhood pharmacy in Barcelona",
			Setting: "On offer: jarabe para la tos 8,90 €, pastillas para la garganta 6,50 €, ibuprofeno 400 mg 3,20 €, paracetamol 1 g 2,50 €, spray nasal 7,40 €. Antibiotics only with a prescription (receta). If the fever is above 38.5 °C or lasts more than three days, advise seeing a doctor at the centro de salud.",
			Goal:    "Ask about the symptoms, fever and allergies one question at a time, recommend suitable products, explain the dose, and take payment.",
		},
		{
			ID:      "piso",
			Title:   Localized{"Renting a flat", "Wohnung mieten"},
			Task:    Localized{"You are viewing a flat. Ask about the rent, the bills, the deposit and the neighbourhood, and say why you would be a good tenant.", "Du besichtigst eine Wohnung. Frag nach Miete, Nebenkosten, Kaution und Viertel und erklär, warum du ein guter Mieter wärst."},
			Role:    "Rosa, a friendly but careful landlady showing her flat in the Ruzafa neighbourhood of Valencia",
			Setting: "Piso de dos habitaciones, 65 m², tercero sin ascensor, balcón, muy luminoso, cerca del Mercado de Ruzafa. Rent 850 € a month; water and community fees included, electricity and internet extra (about 60 € a month). Deposit (fianza) two months. One-year contract. Furnished, washing machine, no air conditioning in the bedrooms. Free from the 1st of next month.",
			Goal:    "Show the flat, answer questions honestly, and ask the visitor about their job, who will live there and how long they plan to stay.",
		},
		{
			ID:      "estacion",
			Title:   Localized{"Train ticket at the station", "Fahrkarte am Bahnhof"},
			Task:    Localized{"At Madrid Atocha station, buy a ticket to Seville for tomorrow. Compare the options, choose one and ask where and when to board.", "Kauf am Bahnhof Madrid Atocha eine Fahrkarte nach Sevilla für morgen. Vergleiche die Möglichkeiten, entscheide dich und frag, wo und wann du einsteigst."},
			Role:    "a ticket clerk at the Renfe ticket office in Madrid Puerta de Atocha",
			Setting: "Tomorrow's trains to Sevilla Santa Justa: AVE 08:00 → 10:31, básico 47 €, elige 68 €; AVE 12:00 → 14:38, básico 39 €; AVLO 15:15 → 17:50, 19 € (luggage extra, only two seats left); AVE 19:00 → 21:30, elige 72 €. Boarding closes 2 minutes before departure; passengers pass a security check, so arrive 20 minutes early. Platform shown on the board.",
			Goal:    "Ask when the passenger wants to travel, present the options, answer questions about times, classes and luggage, and name the train, carriage (coche) and seat.",
		},
		{
			ID:      "entrevista",
			Title:   Localized{"Job interview", "Vorstellungsgespräch"},
			Task:    Localized{"Interview for a job you would like. Introduce yourself, talk about your experience and strengths, and ask one question about the job.", "Du hast ein Vorstellungsgespräch für eine Stelle, die dich interessiert. Stell dich vor, sprich über Erfahrung und Stärken und stell eine Frage zur Stelle."},
			Role:    "Gabriela Ruiz, HR manager of a mid-sized company in Mexico City, conducting a first interview",
			Setting: "Let the candidate name the position in their first answer and adapt to it. The company offers a hybrid schedule (three days in the office in Polanco), a permanent contract after three months' probation, and private health insurance. Professional and warm; you address the candidate with \"usted\".",
			Goal:    "Ask typical interview questions one at a time: introduction, experience, strengths and weaknesses, why this company, availability. Answer the candidate's questions.",
		},
	}

	ExamIDs[Spanish] = []string{"dele-b1", "dele-b2"}
	RegisterExam("dele-b1", buildDELEB1)
	RegisterExam("dele-b2", buildDELEB2)
}

// esPleased is "Encantada"/"Encantado" for the partner's own gender.
func esPleased(v Voice) string {
	if v.Gender == "f" {
		return "Encantada"
	}
	return "Encantado"
}

// Task pools for DELE "Prueba 4". The photographs of the real test are
// replaced by short written scenes on the card.
var (
	deleB1Topics = []string{
		"Tema: Un viaje que recuerda con cariño.\nIncluya: adónde fue y con quién; qué hizo allí; algo que le sorprendió; por qué lo recuerda; si volvería y por qué.",
		"Tema: Su forma de aprender idiomas.\nIncluya: qué idiomas habla; cómo y dónde los aprendió; qué le resulta más difícil; qué consejos daría; sus planes para el futuro.",
		"Tema: La comida en su vida.\nIncluya: qué suele comer en un día normal; si cocina y qué; un plato típico de su país; cómo ha cambiado su alimentación; la comida más especial que recuerda.",
	}
	deleB1Scenes = []string{
		"Escena (en lugar de la fotografía): Una familia está en un parque un domingo por la tarde. Los padres preparan un pícnic sobre una manta, dos niños juegan con un perro y una abuela lee un libro a la sombra de un árbol. Al fondo hay gente montando en bicicleta.\nDescriba la escena: quiénes son, dónde están, qué hacen y cómo cree que se sienten.",
		"Escena (en lugar de la fotografía): Una cafetería llena a las ocho de la mañana. Una mujer con traje mira el reloj mientras espera su café, un estudiante trabaja con el ordenador y el camarero sirve a tres personas a la vez. Fuera llueve.\nDescriba la escena: quiénes son, dónde están, qué hacen y qué cree que va a pasar.",
		"Escena (en lugar de la fotografía): Un mercado al aire libre en un pueblo. Un vendedor ofrece fruta, una pareja joven pregunta por los precios de unos tomates y un niño come una naranja. Hace sol y hay mucha gente.\nDescriba la escena: quiénes son, dónde están, qué hacen y qué relación cree que tienen.",
	}
	deleB1Situations = []string{
		"Situación simulada: Usted ha comprado unos zapatos por internet y le han llegado de un número equivocado. Llama a la tienda (el examinador es el empleado). Explique el problema, pida una solución y acuerde cómo y cuándo se cambian.",
		"Situación simulada: Quiere apuntarse a un curso de cocina en su barrio. Habla con la persona de la escuela (el examinador). Pregunte por los horarios, el precio, el nivel y qué tiene que llevar, y decida si se inscribe.",
		"Situación simulada: Un amigo español va a visitar su ciudad el próximo fin de semana (el examinador es el amigo). Propóngale planes, pónganse de acuerdo en qué hacer y queden a una hora y en un lugar.",
	}
	deleB2Proposals = []string{
		"Problema: En muchas ciudades hay demasiados coches en el centro.\nPropuestas:\n– Prohibir los coches privados en el centro.\n– Hacer gratuito el transporte público.\n– Crear más carriles bici y aparcamientos para bicicletas.\n– Cobrar un peaje por entrar en coche.\n– Permitir el teletrabajo dos días por semana.\nValore las propuestas: cuáles le parecen mejores o peores y por qué, y proponga alguna otra.",
		"Problema: Muchos jóvenes pasan demasiadas horas con el móvil.\nPropuestas:\n– Prohibir el móvil en los colegios.\n– Que los padres limiten el tiempo de pantalla.\n– Ofrecer más actividades deportivas gratuitas.\n– Enseñar en clase a usar las redes con sentido crítico.\n– Que las aplicaciones avisen tras una hora de uso.\nValore las propuestas: cuáles le parecen mejores o peores y por qué, y proponga alguna otra.",
		"Problema: Se tira demasiada comida a la basura.\nPropuestas:\n– Obligar a los supermercados a donar lo que no venden.\n– Vender fruta y verdura «fea» más barata.\n– Enseñar a cocinar con sobras en los colegios.\n– Poner multas a los restaurantes que tiran mucha comida.\n– Hacer las raciones de los restaurantes más pequeñas.\nValore las propuestas: cuáles le parecen mejores o peores y por qué, y proponga alguna otra.",
	}
	deleB2Scenes = []string{
		"Situación imaginada (en lugar de la fotografía): Dos personas de unos treinta años están sentadas en un banco de una estación de tren. Él mira el móvil con cara de preocupación; ella tiene una maleta grande y un billete en la mano. En el panel se lee «Retrasado».\nImagine la situación: quiénes son, qué relación tienen, qué ha pasado y qué va a pasar después.",
		"Situación imaginada (en lugar de la fotografía): En una oficina, cinco compañeros están alrededor de una mesa con una tarta. Una mujer mayor sonríe y tiene un ramo de flores; algunos aplauden y uno hace fotos.\nImagine la situación: quiénes son, qué celebran, cómo se sienten y qué va a pasar después.",
		"Situación imaginada (en lugar de la fotografía): Un hombre joven está en la puerta de un piso vacío con unas llaves en la mano. Detrás de él hay cajas de mudanza y una planta. Una vecina mayor lo mira desde la puerta de enfrente.\nImagine la situación: quiénes son, qué ha pasado, cómo se siente él y qué va a pasar después.",
	}
	deleB2Surveys = []string{
		"Encuesta: «¿Qué es lo más importante a la hora de elegir un trabajo?»\n– El sueldo: 38 %\n– El horario flexible: 24 %\n– El buen ambiente: 21 %\n– Las posibilidades de aprender: 12 %\n– La cercanía a casa: 5 %\nComente los datos: qué le sorprende, en qué coincide y en qué no, y cómo respondería usted.",
		"Encuesta: «¿Cómo prefiere pasar sus vacaciones?»\n– En la playa: 41 %\n– Visitando ciudades: 27 %\n– En la naturaleza o la montaña: 18 %\n– En casa: 9 %\n– Haciendo un curso o voluntariado: 5 %\nComente los datos: qué le sorprende, en qué coincide y en qué no, y cómo respondería usted.",
		"Encuesta: «¿Dónde se informa principalmente de las noticias?»\n– Redes sociales: 36 %\n– Televisión: 29 %\n– Periódicos digitales: 22 %\n– Radio: 8 %\n– Periódicos en papel: 5 %\nComente los datos: qué le sorprende, en qué coincide y en qué no, y cómo respondería usted.",
	}
)

func buildDELEB1(seed int) Exam {
	topic := Pick(deleB1Topics, seed)
	scene := Pick(deleB1Scenes, seed+1)
	sit := Pick(deleB1Situations, seed+2)
	e := Exam{ID: "dele-b1", Title: Localized{"DELE B1 · Speaking", "DELE B1 · Sprechen"}, Level: "B1",
		Note: Localized{"Prueba 4 of the DELE. Photos are replaced by written scenes.", "Prueba 4 des DELE. Fotos sind durch geschriebene Szenen ersetzt."},
		Phases: []Phase{
			NewPhase("tarea1-prep", Localized{"Task 1 · Preparation", "Aufgabe 1 · Vorbereitung"}, PhasePrep, 2*time.Minute, ""),
			NewPhase("tarea1", Localized{"Task 1 · Presenting a topic", "Aufgabe 1 · Ein Thema präsentieren"}, PhaseMonologue, 3*time.Minute,
				"DELE B1 Tarea 1: the candidate presents the topic on the card for two to three minutes. Stay silent and listen."),
			NewPhase("tarea2", Localized{"Task 2 · Conversation about the presentation", "Aufgabe 2 · Gespräch über die Präsentation"}, PhaseDialog, 3*time.Minute,
				"DELE B1 Tarea 2: ask short follow-up questions about what the candidate said in the presentation, one at a time: details, opinions, comparisons with their country. Keep your turns short.").AsDiscussion(),
			NewPhase("tarea3", Localized{"Task 3 · Describing a scene", "Aufgabe 3 · Eine Szene beschreiben"}, PhaseDialog, 3*time.Minute,
				"DELE B1 Tarea 3: first ask the candidate to describe the scene on the card. Then ask two or three questions linking it to their own life (\"¿Y usted…?\"). Keep your turns short."),
			NewPhase("tarea4", Localized{"Task 4 · Simulated situation", "Aufgabe 4 · Simulierte Situation"}, PhaseDialog, 3*time.Minute,
				"DELE B1 Tarea 4: play the other person in the situation on the card. Let the candidate lead, react naturally, ask for details and raise one small complication."),
		}}
	e.Phases[0].Card = topic
	e.Phases[1].Card = topic
	e.Phases[2].Card = topic
	e.Phases[3].Card = scene
	e.Phases[4].Card = sit
	return e
}

func buildDELEB2(seed int) Exam {
	props := Pick(deleB2Proposals, seed)
	scene := Pick(deleB2Scenes, seed+1)
	survey := Pick(deleB2Surveys, seed+2)
	e := Exam{ID: "dele-b2", Title: Localized{"DELE B2 · Speaking", "DELE B2 · Sprechen"}, Level: "B2",
		Note: Localized{"Prueba 4 of the DELE. Photos are replaced by written scenes.", "Prueba 4 des DELE. Fotos sind durch geschriebene Szenen ersetzt."},
		Phases: []Phase{
			NewPhase("tarea1-prep", Localized{"Task 1 · Preparation", "Aufgabe 1 · Vorbereitung"}, PhasePrep, 2*time.Minute, ""),
			NewPhase("tarea1", Localized{"Task 1 · Assessing proposals", "Aufgabe 1 · Vorschläge bewerten"}, PhaseMonologue, 3*time.Minute,
				"DELE B2 Tarea 1: the candidate assesses the proposals on the card for about three minutes. Stay silent and listen."),
			NewPhase("tarea1-conv", Localized{"Task 1 · Discussion", "Aufgabe 1 · Diskussion"}, PhaseDialog, 3*time.Minute,
				"DELE B2 Tarea 1, conversation: discuss the problem and proposals with the candidate. Ask them to justify their choices, challenge one opinion politely and ask about the situation in their country.").AsDiscussion(),
			NewPhase("tarea2", Localized{"Task 2 · Imagined situation", "Aufgabe 2 · Vorgestellte Situation"}, PhaseDialog, 4*time.Minute,
				"DELE B2 Tarea 2: ask the candidate to imagine and describe the situation on the card (who the people are, what happened, what will happen). Then talk about related experiences of their own. Keep your turns short."),
			NewPhase("tarea3", Localized{"Task 3 · Discussing survey results", "Aufgabe 3 · Umfrageergebnisse besprechen"}, PhaseDialog, 3*time.Minute,
				"DELE B2 Tarea 3: ask the candidate to comment on the survey on the card: what surprises them, whether they agree, how they would answer. Ask for reasons and comparisons."),
		}}
	e.Phases[0].Card = props
	e.Phases[1].Card = props
	e.Phases[2].Card = props
	e.Phases[3].Card = scene
	e.Phases[4].Card = survey
	return e
}
