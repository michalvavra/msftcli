package cmd

import (
	"context"
	"errors"
	"fmt"
	"strings"

	markdown "github.com/JohannesKaufmann/html-to-markdown"

	"msftcli/internal/cli"
	"msftcli/internal/mail"
)

type MailCmd struct {
	List   MailListCmd   `cmd:"" help:"List messages."`
	Search MailSearchCmd `cmd:"" help:"Search messages."`
	Get    MailGetCmd    `cmd:"" help:"Get message."`
	Draft  MailDraftCmd  `cmd:"" help:"Manage drafts."`
}

type MailListCmd struct {
	Max       int    `help:"Max results per page." default:"10"`
	Skip      int    `help:"Number of messages to skip."`
	Unread    bool   `help:"Show only unread messages."`
	Folder    string `help:"Folder: inbox, drafts, sent, deleted, archive, junk, or folder ID." default:"inbox"`
	OrderAsc  bool   `name:"asc" help:"Order by oldest first."`
	PageToken string `help:"Page token from previous response."`
}

type MailSearchCmd struct {
	Query string `arg:"" optional:"" help:"Search query."`
	Max   int    `help:"Max results." default:"10"`
}

type MailGetCmd struct {
	MessageID string `arg:"" name:"messageId" help:"Message ID."`
	RawHTML   bool   `help:"Keep HTML body without Markdown conversion."`
}

type MailDraftCmd struct {
	New      MailDraftNewCmd      `cmd:"" help:"Create a new draft."`
	Reply    MailDraftReplyCmd    `cmd:"" help:"Create a reply draft."`
	ReplyAll MailDraftReplyAllCmd `cmd:"" help:"Create a reply-all draft."`
}

type MailDraftNewCmd struct {
	To      string `help:"Comma-separated recipients." required:""`
	Cc      string `help:"Comma-separated CC recipients."`
	Subject string `help:"Subject." required:""`
	Body    string `help:"Plain text body." required:""`
	RawHTML bool   `help:"Keep HTML body without Markdown conversion."`
}

type MailDraftReplyCmd struct {
	MessageID string `arg:"" name:"messageId" help:"Message ID."`
	Body      string `help:"Plain text body."`
	RawHTML   bool   `help:"Keep HTML body without Markdown conversion."`
}

type MailDraftReplyAllCmd struct {
	MessageID string `arg:"" name:"messageId" help:"Message ID."`
	Body      string `help:"Plain text body."`
	RawHTML   bool   `help:"Keep HTML body without Markdown conversion."`
}

func (cmd *MailListCmd) Run(ctx context.Context, c *cli.Context) error {
	if cmd.Max < 1 {
		return errors.New("mail list: --max must be >= 1")
	}
	account, err := c.ResolveAccount(c.Account)
	if err != nil {
		return err
	}
	client, httpCtx, err := c.Graph(ctx, account)
	if err != nil {
		return err
	}

	svc := mail.NewService(client, markdown.NewConverter("", true, nil))
	result, err := svc.List(httpCtx, mail.ListRequest{
		Max:       cmd.Max,
		Skip:      cmd.Skip,
		Unread:    cmd.Unread,
		Folder:    cmd.Folder,
		OrderAsc:  cmd.OrderAsc,
		PageToken: cmd.PageToken,
	})
	if err != nil {
		return fmt.Errorf("mail list: %w", err)
	}

	renderer := c.RendererOrDefault()
	if c.Output == cli.OutputJSON {
		view := mail.BuildMessageListViewWithNext(result.Value, result.NextLink)
		return renderer.JSON(view)
	}

	rows := make([][]string, 0, len(result.Value))
	for _, msg := range result.Value {
		rows = append(rows, []string{
			msg.ID,
			msg.Subject,
			mail.FormatRecipient(msg.From),
			msg.ReceivedDateTime,
		})
	}
	if err := renderer.Table([]string{"ID", "SUBJECT", "FROM", "RECEIVED"}, rows); err != nil {
		return err
	}

	// Show next page token in human/plain output if available
	if result.NextLink != "" {
		nextPage := mail.ExtractPathFromNextLink(result.NextLink)
		return renderer.Message("\nNext page: --page-token '%s'\n", nextPage)
	}
	return nil
}

func (cmd *MailSearchCmd) Run(ctx context.Context, c *cli.Context) error {
	if cmd.Max < 1 {
		return errors.New("mail search: --max must be >= 1")
	}
	account, err := c.ResolveAccount(c.Account)
	if err != nil {
		return err
	}
	client, httpCtx, err := c.Graph(ctx, account)
	if err != nil {
		return err
	}

	svc := mail.NewService(client, markdown.NewConverter("", true, nil))
	messages, err := svc.Search(httpCtx, cmd.Query, cmd.Max)
	if err != nil {
		return fmt.Errorf("mail search: %w", err)
	}

	renderer := c.RendererOrDefault()
	if c.Output == cli.OutputJSON {
		view := mail.BuildMessageListView(messages)
		return renderer.JSON(view)
	}

	rows := make([][]string, 0, len(messages))
	for _, msg := range messages {
		rows = append(rows, []string{
			msg.ID,
			msg.Subject,
			mail.FormatRecipient(msg.From),
			msg.ReceivedDateTime,
		})
	}
	return renderer.Table([]string{"ID", "SUBJECT", "FROM", "RECEIVED"}, rows)
}

func (cmd *MailGetCmd) Run(ctx context.Context, c *cli.Context) error {
	account, err := c.ResolveAccount(c.Account)
	if err != nil {
		return err
	}
	client, httpCtx, err := c.Graph(ctx, account)
	if err != nil {
		return err
	}

	svc := mail.NewService(client, markdown.NewConverter("", true, nil))
	message, err := svc.Get(httpCtx, cmd.MessageID)
	if err != nil {
		return fmt.Errorf("mail get: %w", err)
	}

	view, err := mail.BuildMessageView(message, svc.Converter, cmd.RawHTML)
	if err != nil {
		return err
	}
	return renderMessageView(c, view)
}

func (cmd *MailDraftNewCmd) Run(ctx context.Context, c *cli.Context) error {
	account, err := c.ResolveAccount(c.Account)
	if err != nil {
		return err
	}
	client, httpCtx, err := c.Graph(ctx, account)
	if err != nil {
		return err
	}

	to := mail.SplitEmails(cmd.To)
	cc := mail.SplitEmails(cmd.Cc)
	svc := mail.NewService(client, markdown.NewConverter("", true, nil))
	message, err := svc.CreateDraft(httpCtx, mail.DraftCreateRequest{To: to, Cc: cc, Subject: cmd.Subject, Body: cmd.Body})
	if err != nil {
		return fmt.Errorf("mail draft new: %w", err)
	}

	view, err := mail.BuildMessageView(message, svc.Converter, cmd.RawHTML)
	if err != nil {
		return err
	}
	return renderMessageView(c, view)
}

func (cmd *MailDraftReplyCmd) Run(ctx context.Context, c *cli.Context) error {
	return runReplyDraft(ctx, c, cmd.MessageID, cmd.Body, cmd.RawHTML, false)
}

func (cmd *MailDraftReplyAllCmd) Run(ctx context.Context, c *cli.Context) error {
	return runReplyDraft(ctx, c, cmd.MessageID, cmd.Body, cmd.RawHTML, true)
}

func runReplyDraft(ctx context.Context, c *cli.Context, messageID, body string, rawHTML bool, replyAll bool) error {
	account, err := c.ResolveAccount(c.Account)
	if err != nil {
		return err
	}
	client, httpCtx, err := c.Graph(ctx, account)
	if err != nil {
		return err
	}

	svc := mail.NewService(client, markdown.NewConverter("", true, nil))
	message, err := svc.CreateReplyDraft(httpCtx, messageID, replyAll, body)
	if err != nil {
		return fmt.Errorf("mail draft reply: %w", err)
	}

	view, err := mail.BuildMessageView(message, svc.Converter, rawHTML)
	if err != nil {
		return err
	}
	return renderMessageView(c, view)
}

func renderMessageView(c *cli.Context, view mail.MessageView) error {
	renderer := c.RendererOrDefault()
	if c.Output == cli.OutputJSON {
		return renderer.JSON(view)
	}
	if c.Output == cli.OutputPlain {
		return printMessagePlain(renderer, view)
	}
	return printMessageHuman(renderer, view)
}

func printMessagePlain(renderer cli.Renderer, view mail.MessageView) error {
	lines := []string{
		"id\t" + view.ID,
		"subject\t" + view.Subject,
		"web_link\t" + view.WebLink,
		"from\t" + view.From,
		"to\t" + strings.Join(view.To, ","),
		"cc\t" + strings.Join(view.Cc, ","),
		"received\t" + view.Received,
		"preview\t" + view.Preview,
	}
	if view.Body != "" {
		lines = append(lines, "body_format\t"+view.BodyFormat)
		lines = append(lines, "body\t"+view.Body)
	}
	for _, line := range lines {
		if err := renderer.Message("%s\n", line); err != nil {
			return err
		}
	}
	return nil
}

func printMessageHuman(renderer cli.Renderer, view mail.MessageView) error {
	if err := renderer.Message("id: %s\n", view.ID); err != nil {
		return err
	}
	if err := renderer.Message("subject: %s\n", view.Subject); err != nil {
		return err
	}
	if view.WebLink != "" {
		if err := renderer.Message("link: %s\n", view.WebLink); err != nil {
			return err
		}
	}
	if view.From != "" {
		if err := renderer.Message("from: %s\n", view.From); err != nil {
			return err
		}
	}
	if len(view.To) > 0 {
		if err := renderer.Message("to: %s\n", strings.Join(view.To, ", ")); err != nil {
			return err
		}
	}
	if len(view.Cc) > 0 {
		if err := renderer.Message("cc: %s\n", strings.Join(view.Cc, ", ")); err != nil {
			return err
		}
	}
	if view.Received != "" {
		if err := renderer.Message("received: %s\n", view.Received); err != nil {
			return err
		}
	}
	if view.Preview != "" {
		if err := renderer.Message("preview: %s\n", view.Preview); err != nil {
			return err
		}
	}
	if view.Body != "" {
		if err := renderer.Message("body_format: %s\n", view.BodyFormat); err != nil {
			return err
		}
		if err := renderer.Message("body:\n%s\n", view.Body); err != nil {
			return err
		}
	}
	return nil
}
