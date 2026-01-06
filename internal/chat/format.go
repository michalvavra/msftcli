package chat

import (
	"strings"

	markdown "github.com/JohannesKaufmann/html-to-markdown"
)

// BuildChatListView builds the output view for a list of chats.
func BuildChatListView(chats []Chat, nextLink string) ChatListView {
	items := make([]ChatListItem, 0, len(chats))
	for _, c := range chats {
		item := ChatListItem{
			ID:          c.ID,
			Type:        c.ChatType,
			Topic:       c.Topic,
			LastUpdated: c.LastUpdated,
		}
		for _, m := range c.Members {
			if m.DisplayName != "" {
				item.Members = append(item.Members, m.DisplayName)
			}
		}
		if c.LastMessage != nil {
			item.LastMessage = formatMessagePreview(c.LastMessage.Body)
			if c.LastMessage.From != nil && c.LastMessage.From.User != nil {
				item.LastFrom = c.LastMessage.From.User.DisplayName
			}
		}
		items = append(items, item)
	}

	var nextPage string
	if nextLink != "" {
		nextPage = extractPathFromNextLink(nextLink)
	}

	return ChatListView{Items: items, NextPage: nextPage}
}

// BuildMessageListView builds the output view for a list of messages.
func BuildMessageListView(messages []ChatMessage, nextLink string, converter *markdown.Converter) ChatMessageListView {
	items := make([]ChatMessageView, 0, len(messages))
	for _, m := range messages {
		// Skip system messages
		if m.MessageType != "message" {
			continue
		}
		items = append(items, BuildMessageView(&m, converter))
	}

	var nextPage string
	if nextLink != "" {
		nextPage = extractPathFromNextLink(nextLink)
	}

	return ChatMessageListView{Items: items, NextPage: nextPage}
}

// BuildMessageView builds the output view for a single message.
func BuildMessageView(m *ChatMessage, converter *markdown.Converter) ChatMessageView {
	view := ChatMessageView{
		ID:        m.ID,
		CreatedAt: m.CreatedAt,
		WebURL:    m.WebURL,
	}

	if m.From != nil && m.From.User != nil {
		view.From = m.From.User.DisplayName
	}

	if m.Body != nil {
		view.Body = formatMessageBody(m.Body, converter)
	}

	return view
}

// BuildChatView builds the output view for a single chat.
func BuildChatView(c *Chat) ChatView {
	view := ChatView{
		ID:    c.ID,
		Type:  c.ChatType,
		Topic: c.Topic,
	}

	for _, m := range c.Members {
		if m.DisplayName != "" {
			view.Members = append(view.Members, m.DisplayName)
		} else if m.Email != "" {
			view.Members = append(view.Members, m.Email)
		}
	}

	return view
}

func formatMessagePreview(body *ChatMessageBody) string {
	if body == nil {
		return ""
	}
	content := body.Content
	// Strip HTML tags for preview
	if strings.ToLower(body.ContentType) == "html" {
		content = stripHTMLTags(content)
	}
	// Truncate for preview
	if len(content) > 100 {
		content = content[:100] + "..."
	}
	return content
}

func formatMessageBody(body *ChatMessageBody, converter *markdown.Converter) string {
	if body == nil {
		return ""
	}
	content := body.Content
	if strings.ToLower(body.ContentType) == "html" {
		if converter != nil {
			converted, err := converter.ConvertString(content)
			if err == nil {
				return converted
			}
		}
		return stripHTMLTags(content)
	}
	return content
}

func stripHTMLTags(s string) string {
	var result strings.Builder
	inTag := false
	for _, r := range s {
		if r == '<' {
			inTag = true
			continue
		}
		if r == '>' {
			inTag = false
			continue
		}
		if !inTag {
			result.WriteRune(r)
		}
	}
	return result.String()
}

func extractPathFromNextLink(nextLink string) string {
	const prefix = "https://graph.microsoft.com/v1.0"
	if strings.HasPrefix(nextLink, prefix) {
		return nextLink[len(prefix):]
	}
	return nextLink
}
