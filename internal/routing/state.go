package routing

import (
	"regexp"
	"slices"
	"unicode/utf8"

	"github.com/jjmrocha/ai-toolkit/llm"
	"github.com/jjmrocha/warren/internal/config"
)

const (
	lastReplyTag = "last-reply"
	messageTag   = "message"
)

var closingTags = regexp.MustCompile(`(?i)</\s*(` + lastReplyTag + `|` + messageTag + `)\b(\s*>)?`)

func buildState(history []llm.Message, userInput string) (string, bool) {
	message := element(messageTag, withoutClosingTags(userInput))
	if len(message) > config.ClassifierMaxInputBytes {
		return "", false
	}

	reply := withoutClosingTags(lastReply(history))
	if reply == "" {
		return message, true
	}

	room := config.ClassifierMaxInputBytes - len(message) - len(element(lastReplyTag, ""))
	if room <= 0 {
		return message, true
	}

	return element(lastReplyTag, tail(reply, room)) + message, true
}

func lastReply(history []llm.Message) string {
	for _, message := range slices.Backward(history) {
		if reply, isReply := message.(llm.AssistantMessage); isReply && reply.Content != "" {
			return reply.Content
		}
	}

	return ""
}

func tail(text string, size int) string {
	if size <= 0 {
		return ""
	}

	if len(text) <= size {
		return text
	}

	start := len(text) - size
	for start < len(text) && !utf8.RuneStart(text[start]) {
		start++
	}

	return text[start:]
}

func element(tag, content string) string {
	return "<" + tag + ">\n" + content + "\n</" + tag + ">\n"
}

func withoutClosingTags(text string) string {
	for closingTags.MatchString(text) {
		text = closingTags.ReplaceAllLiteralString(text, "")
	}

	return text
}
