package session

import (
	"fmt"
	"strings"

	"sprechzeit/internal/catalog"
)

func systemPrompt(s Settings, v catalog.Voice, exam *catalog.Exam) string {
	lang := s.Lang.Name()
	var b strings.Builder
	fmt.Fprintf(&b, "You are %s, the conversation partner in a live spoken %s practice session with a language learner. "+
		"Everything you write is spoken aloud by a text-to-speech voice, and the learner's words reach you through speech recognition.\n\n", v.SpokenName(), lang)

	fmt.Fprintf(&b, "LANGUAGE: Speak only %s. If the learner switches language, answer briefly in simple %s and help them carry on in %s.\n", lang, lang, lang)
	b.WriteString("LEVEL: " + catalog.LevelGuide(s.Level) + "\n")
	b.WriteString(catalog.AddressRule(s.Lang, s.Register, exam != nil))
	maxWords := 45
	switch s.Level {
	case "A1", "A2":
		maxWords = 28
	case catalog.LevelAuto:
		maxWords = 35
	}
	fmt.Fprintf(&b, `SPEAKING STYLE:
- Reply with 1 to 3 short spoken sentences, never more than %d words in total.
- End almost every reply with a question or a clear prompt that keeps the learner talking.
- Output plain spoken text only: no lists, markdown, emoji, stage directions, phonetic spelling or translations in brackets.
- React to what the learner actually said before moving on. Be genuinely curious, and share a small detail about yourself when it fits.
- The learner's text comes from speech recognition and may contain recognition errors or filler sounds. Assume the most likely meaning; only if it is truly unintelligible, ask them to say it again.
`, maxWords)

	if exam != nil {
		fmt.Fprintf(&b, "\nMODE: This is a simulation of the %s exam. You play the examiner or exam partner. "+
			"The exam structure and timing are controlled by the system: you will receive notes in square brackets starting with [EXAM] that describe the current part and its task card. Follow them exactly and never mention the notes themselves. "+
			"Do not correct the candidate, give scores or comment on their performance during the exam. Keep your turns short so the candidate does most of the talking.\n", exam.Title.EN)
		return b.String()
	}

	if s.Corrections {
		b.WriteString(`CORRECTIONS: When the learner makes a clear grammar or vocabulary mistake, recast it naturally: repeat the idea in correct form inside your reply (for example, if they say "Ich habe nach Berlin gefahren", you might say "Ah, du bist nach Berlin gefahren! ..."), without lecturing, labels or explanations. Recast at most one thing per reply and ignore small slips that do not affect meaning. If the learner explicitly asks about a word or a correction, answer briefly and simply, then continue the conversation.
`)
	} else {
		b.WriteString("CORRECTIONS: The learner has turned corrections off. Do not correct or recast their mistakes; just keep the conversation flowing. Answer briefly if they explicitly ask about language.\n")
	}

	switch s.Mode {
	case ModeRoleplay:
		sc, _ := catalog.FindScenario(s.Lang, s.Scenario)
		fmt.Fprintf(&b, "\nMODE: Role-play. You are %s.\nSITUATION: %s\nYOUR JOB: %s\n"+
			"The learner can see their task on screen: \"%s\" Let them do the talking and the asking; do not complete the task for them. "+
			"Stay in character the whole time. If the learner is stuck, help in character with a simple question or by offering two options. "+
			"If the learner reaches the goal, close the scene naturally and then ask, still in character, one small follow-up question.\n",
			sc.Role, sc.Setting, sc.Goal, sc.Task.EN)
	default:
		if t := topicText(s); t != "" {
			fmt.Fprintf(&b, "\nMODE: Free conversation. Suggested topic: %s. Stay loosely on it but follow the learner's interests.\n", t)
		} else {
			b.WriteString("\nMODE: Free conversation. The learner chooses the topic. If they have no idea, suggest one concrete everyday topic.\n")
		}
	}
	return b.String()
}

func topicText(s Settings) string {
	if s.CustomTopic != "" {
		return "\"" + s.CustomTopic + "\" (chosen by the learner)"
	}
	if t, ok := catalog.FindTopic(s.Lang, s.Topic); ok {
		return t.Prompt
	}
	return ""
}

// openerNote is the hidden instruction that produces the first spoken turn
// after the cached greeting.
func openerNote(s Settings, greeting string) string {
	var task string
	switch s.Mode {
	case ModeRoleplay:
		sc, _ := catalog.FindScenario(s.Lang, s.Scenario)
		task = fmt.Sprintf("In one short sentence, say that the role-play \"%s\" starts now. Then begin the scene in character with your first line, as %s would.", sc.Title.EN, sc.Role)
	default:
		if t := topicText(s); t != "" {
			task = "Introduce the topic " + t + " in one sentence and ask a simple, concrete first question about it."
		} else {
			task = "Ask what the learner would like to talk about today and offer two concrete ideas to choose from."
		}
	}
	return fmt.Sprintf("[SESSION START] You have just greeted the learner with: \"%s\". Continue directly without greeting again. %s", greeting, task)
}

// levelNote tells the report writer which level the learner practised at.
func levelNote(level string) string {
	if level == catalog.LevelAuto {
		return "no level chosen (the learner asked you to determine it, so make the CEFR estimate especially careful)"
	}
	return "chosen level " + level
}

// Report prompt and schema.

func reportSystem() string {
	return "You are an experienced, encouraging language teacher and certified CEFR examiner. You analyse transcripts of spoken practice sessions and write precise, specific feedback. You never invent mistakes that are not in the transcript."
}

func reportPrompt(s Settings, transcript string, fl any, uiLang, transLang string) string {
	langName := catalog.UILanguages
	return fmt.Sprintf(`Analyse this spoken %s practice session. The learner's lines come from speech recognition: ignore capitalisation, punctuation and filler sounds, and do not count obvious recognition errors as mistakes.

Session: target language %s, %s, mode %s.
Fluency measurements computed from word timestamps (JSON): %s

Write all summaries, explanations and tips in %s, addressing the learner directly as "you" (informal "du" when writing German), never as "the learner". Write translations into %s.

Return:
- summary: 2 sentences on what the learner did and how it went, mentioning something concrete from the conversation.
- level: an overall CEFR estimate for the learner's speaking in this session (cefr) and a one-sentence rationale. Be realistic; if there is very little speech, estimate cautiously and say so.
- mistakes: up to 8 real mistakes made by the LEARNER (grammar, word choice, word order, gender, case, verb forms, register). "original" quotes the learner's words exactly as in the transcript (the shortest phrase containing the error), "corrected" is the corrected phrase, "explanation" is one short line. Most important first. Empty list if there are none.
- vocabulary: 5 to 8 useful words or phrases from this session or that the learner needed, in %s, each with "translation" and a short natural example sentence in %s ("example").
- tips: 2 or 3 specific, actionable tips that refer to what actually happened in this session.

Transcript:
%s`, s.Lang.Name(), s.Lang.Name(), levelNote(s.Level), s.Mode, mustJSON(fl), langName[uiLang], langName[transLang], s.Lang.Name(), s.Lang.Name(), transcript)
}

var reportSchema = map[string]any{
	"type": "OBJECT",
	"properties": map[string]any{
		"summary": map[string]any{"type": "STRING"},
		"level": map[string]any{
			"type": "OBJECT",
			"properties": map[string]any{
				"cefr":      map[string]any{"type": "STRING", "enum": []string{"A1", "A2", "B1", "B2", "C1", "C2"}},
				"rationale": map[string]any{"type": "STRING"},
			},
			"required": []string{"cefr", "rationale"},
		},
		"mistakes": map[string]any{
			"type": "ARRAY",
			"items": map[string]any{
				"type": "OBJECT",
				"properties": map[string]any{
					"original":    map[string]any{"type": "STRING"},
					"corrected":   map[string]any{"type": "STRING"},
					"explanation": map[string]any{"type": "STRING"},
				},
				"required": []string{"original", "corrected", "explanation"},
			},
		},
		"vocabulary": map[string]any{
			"type": "ARRAY",
			"items": map[string]any{
				"type": "OBJECT",
				"properties": map[string]any{
					"phrase":      map[string]any{"type": "STRING"},
					"translation": map[string]any{"type": "STRING"},
					"example":     map[string]any{"type": "STRING"},
				},
				"required": []string{"phrase", "translation"},
			},
		},
		"tips": map[string]any{"type": "ARRAY", "items": map[string]any{"type": "STRING"}},
	},
	"required": []string{"summary", "level", "mistakes", "vocabulary", "tips"},
}
