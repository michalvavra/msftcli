package mail

import (
	"strings"

	markdown "github.com/JohannesKaufmann/html-to-markdown"
)

func BuildMessageView(msg *Message, converter *markdown.Converter, rawHTML bool) (MessageView, error) {
	view := MessageView{
		ID:       msg.ID,
		Subject:  msg.Subject,
		WebLink:  msg.WebLink,
		From:     FormatRecipient(msg.From),
		To:       FormatRecipients(msg.ToRecipients),
		Cc:       FormatRecipients(msg.CcRecipients),
		Received: msg.ReceivedDateTime,
		Preview:  msg.BodyPreview,
	}
	if msg.Body == nil {
		return view, nil
	}

	contentType := strings.ToLower(msg.Body.ContentType)
	if contentType == "html" {
		if rawHTML {
			view.BodyFormat = "html"
			view.Body = msg.Body.Content
			return view, nil
		}
		if converter == nil {
			converter = markdown.NewConverter("", true, nil)
		}
		converted, err := converter.ConvertString(msg.Body.Content)
		if err != nil {
			return view, err
		}
		view.BodyFormat = "markdown"
		view.Body = converted
		return view, nil
	}

	view.BodyFormat = "text"
	view.Body = msg.Body.Content
	return view, nil
}

func BuildMessageListView(messages []Message) MessageListView {
	return BuildMessageListViewWithNext(messages, "")
}

func BuildMessageListViewWithNext(messages []Message, nextLink string) MessageListView {
	items := make([]MessageListItem, 0, len(messages))
	for _, msg := range messages {
		items = append(items, MessageListItem{
			ID:       msg.ID,
			Subject:  msg.Subject,
			From:     FormatRecipient(msg.From),
			Received: msg.ReceivedDateTime,
		})
	}

	// Extract just the path+query from the full nextLink URL
	var nextPage string
	if nextLink != "" {
		nextPage = ExtractPathFromNextLink(nextLink)
	}

	return MessageListView{Items: items, NextPage: nextPage}
}

func ExtractPathFromNextLink(nextLink string) string {
	// nextLink is a full URL like https://graph.microsoft.com/v1.0/me/messages?$skip=10...
	// We need just the path+query part: /me/messages?$skip=10...
	const prefix = "https://graph.microsoft.com/v1.0"
	if strings.HasPrefix(nextLink, prefix) {
		return nextLink[len(prefix):]
	}
	return nextLink
}
