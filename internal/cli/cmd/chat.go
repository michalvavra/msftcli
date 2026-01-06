package cmd

import (
	"context"
	"errors"
	"fmt"
	"strings"

	markdown "github.com/JohannesKaufmann/html-to-markdown"

	"msftcli/internal/chat"
	"msftcli/internal/cli"
)

type ChatCmd struct {
	List     ChatListCmd     `cmd:"" help:"List chats."`
	Messages ChatMessagesCmd `cmd:"" help:"List messages in a chat."`
	Send     ChatSendCmd     `cmd:"" help:"Send a message to a chat."`
	New      ChatNewCmd      `cmd:"" help:"Start or get a 1:1 chat with a user."`
}

type ChatListCmd struct {
	Max       int    `help:"Max results." default:"20"`
	PageToken string `help:"Page token from previous response."`
}

type ChatMessagesCmd struct {
	ChatID    string `arg:"" name:"chat-id" help:"Chat ID."`
	Max       int    `help:"Max results." default:"20"`
	PageToken string `help:"Page token from previous response."`
}

type ChatSendCmd struct {
	ChatID  string `arg:"" name:"chat-id" help:"Chat ID."`
	Message string `arg:"" help:"Message to send."`
}

type ChatNewCmd struct {
	User    string `arg:"" help:"User email or ID."`
	Message string `help:"Optional message to send immediately."`
}

func (cmd *ChatListCmd) Run(ctx context.Context, c *cli.Context) error {
	if cmd.Max < 1 {
		return errors.New("chat list: --max must be >= 1")
	}

	account, err := c.ResolveAccount(c.Account)
	if err != nil {
		return err
	}
	client, httpCtx, err := c.Graph(ctx, account)
	if err != nil {
		return err
	}

	svc := chat.NewService(client)
	result, err := svc.List(httpCtx, chat.ListRequest{
		Max:       cmd.Max,
		PageToken: cmd.PageToken,
	})
	if err != nil {
		return fmt.Errorf("chat list: %w", err)
	}

	renderer := c.RendererOrDefault()
	if c.Output == cli.OutputJSON {
		view := chat.BuildChatListView(result.Value, result.NextLink)
		return renderer.JSON(view)
	}

	rows := make([][]string, 0, len(result.Value))
	for _, ch := range result.Value {
		members := formatChatMembers(ch.Members)
		name := members
		if ch.Topic != "" {
			name = ch.Topic
			if members != "" {
				name = ch.Topic + " (" + members + ")"
			}
		}
		lastMsg := ""
		if ch.LastMessage != nil && ch.LastMessage.Body != nil {
			lastMsg = truncate(stripHTMLSimple(ch.LastMessage.Body.Content), 50)
		}
		rows = append(rows, []string{
			ch.ID,
			ch.ChatType,
			name,
			ch.LastUpdated,
			lastMsg,
		})
	}

	if err := renderer.Table([]string{"ID", "TYPE", "NAME", "UPDATED", "LAST_MESSAGE"}, rows); err != nil {
		return err
	}

	if result.NextLink != "" {
		nextPage := extractPathFromNextLink(result.NextLink)
		return renderer.Message("\nNext page: --page-token '%s'\n", nextPage)
	}
	return nil
}

func (cmd *ChatMessagesCmd) Run(ctx context.Context, c *cli.Context) error {
	if cmd.Max < 1 {
		return errors.New("chat messages: --max must be >= 1")
	}

	account, err := c.ResolveAccount(c.Account)
	if err != nil {
		return err
	}
	client, httpCtx, err := c.Graph(ctx, account)
	if err != nil {
		return err
	}

	svc := chat.NewService(client)
	converter := markdown.NewConverter("", true, nil)
	result, err := svc.GetMessages(httpCtx, chat.MessagesRequest{
		ChatID:    cmd.ChatID,
		Max:       cmd.Max,
		PageToken: cmd.PageToken,
	})
	if err != nil {
		return fmt.Errorf("chat messages: %w", err)
	}

	renderer := c.RendererOrDefault()
	if c.Output == cli.OutputJSON {
		view := chat.BuildMessageListView(result.Value, result.NextLink, converter)
		return renderer.JSON(view)
	}

	for _, msg := range result.Value {
		if msg.MessageType != "message" {
			continue
		}
		view := chat.BuildMessageView(&msg, converter)
		if err := printChatMessage(renderer, view, c.Output); err != nil {
			return err
		}
	}

	if result.NextLink != "" {
		nextPage := extractPathFromNextLink(result.NextLink)
		return renderer.Message("\nNext page: --page-token '%s'\n", nextPage)
	}
	return nil
}

func (cmd *ChatSendCmd) Run(ctx context.Context, c *cli.Context) error {
	if cmd.Message == "" {
		return errors.New("chat send: message is required")
	}

	account, err := c.ResolveAccount(c.Account)
	if err != nil {
		return err
	}
	client, httpCtx, err := c.Graph(ctx, account)
	if err != nil {
		return err
	}

	svc := chat.NewService(client)
	msg, err := svc.SendMessage(httpCtx, cmd.ChatID, cmd.Message)
	if err != nil {
		return fmt.Errorf("chat send: %w", err)
	}

	renderer := c.RendererOrDefault()
	converter := markdown.NewConverter("", true, nil)
	view := chat.BuildMessageView(msg, converter)

	if c.Output == cli.OutputJSON {
		return renderer.JSON(view)
	}

	return renderer.Message("Message sent (id: %s)\n", view.ID)
}

func (cmd *ChatNewCmd) Run(ctx context.Context, c *cli.Context) error {
	if cmd.User == "" {
		return errors.New("chat new: user email or ID is required")
	}

	account, err := c.ResolveAccount(c.Account)
	if err != nil {
		return err
	}
	client, httpCtx, err := c.Graph(ctx, account)
	if err != nil {
		return err
	}

	svc := chat.NewService(client)
	ch, err := svc.GetOrCreateOneOnOne(httpCtx, cmd.User)
	if err != nil {
		return fmt.Errorf("chat new: %w", err)
	}

	// If message provided, send it
	if cmd.Message != "" {
		_, err = svc.SendMessage(httpCtx, ch.ID, cmd.Message)
		if err != nil {
			return fmt.Errorf("chat new: failed to send message: %w", err)
		}
	}

	renderer := c.RendererOrDefault()
	view := chat.BuildChatView(ch)

	if c.Output == cli.OutputJSON {
		return renderer.JSON(view)
	}

	if err := renderer.Message("chat_id: %s\n", view.ID); err != nil {
		return err
	}
	if err := renderer.Message("type: %s\n", view.Type); err != nil {
		return err
	}
	if len(view.Members) > 0 {
		if err := renderer.Message("members: %s\n", strings.Join(view.Members, ", ")); err != nil {
			return err
		}
	}
	if cmd.Message != "" {
		if err := renderer.Message("message: sent\n"); err != nil {
			return err
		}
	}
	return nil
}

func printChatMessage(renderer cli.Renderer, view chat.ChatMessageView, mode cli.OutputMode) error {
	if mode == cli.OutputPlain {
		lines := []string{
			"id\t" + view.ID,
			"from\t" + view.From,
			"created_at\t" + view.CreatedAt,
			"body\t" + view.Body,
		}
		for _, line := range lines {
			if err := renderer.Message("%s\n", line); err != nil {
				return err
			}
		}
		return renderer.Message("\n")
	}

	if err := renderer.Message("---\n"); err != nil {
		return err
	}
	if view.From != "" {
		if err := renderer.Message("from: %s\n", view.From); err != nil {
			return err
		}
	}
	if err := renderer.Message("at: %s\n", view.CreatedAt); err != nil {
		return err
	}
	if view.Body != "" {
		if err := renderer.Message("%s\n", view.Body); err != nil {
			return err
		}
	}
	return nil
}

func formatChatMembers(members []chat.ChatMember) string {
	var names []string
	for _, m := range members {
		if m.DisplayName != "" {
			names = append(names, m.DisplayName)
		}
	}
	if len(names) == 0 {
		return ""
	}
	return strings.Join(names, ", ")
}

func truncate(s string, max int) string {
	if len(s) <= max {
		return s
	}
	return s[:max] + "..."
}

func stripHTMLSimple(s string) string {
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
