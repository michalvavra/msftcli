package mail

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strconv"

	markdown "github.com/JohannesKaufmann/html-to-markdown"

	"msftcli/internal/graph"
)

type Service struct {
	Client    *graph.Client
	Converter *markdown.Converter
}

func NewService(client *graph.Client, converter *markdown.Converter) *Service {
	if converter == nil {
		converter = markdown.NewConverter("", true, nil)
	}
	return &Service{Client: client, Converter: converter}
}

func (s *Service) Search(ctx context.Context, query string, max int) ([]Message, error) {
	if s.Client == nil {
		return nil, errors.New("mail service requires a graph client")
	}

	params := url.Values{}
	if query != "" {
		params.Set("$search", fmt.Sprintf("\"%s\"", query))
	}
	if max > 0 {
		params.Set("$top", strconv.Itoa(max))
	}
	params.Set("$select", "id,subject,from,receivedDateTime")
	path := "/me/messages"
	if len(params) > 0 {
		path += "?" + params.Encode()
	}

	headers := map[string]string{}
	if query != "" {
		headers["ConsistencyLevel"] = "eventual"
	}

	var resp MessageList
	if err := s.Client.DoJSONWithHeaders(ctx, "GET", path, nil, &resp, headers); err != nil {
		return nil, err
	}
	return resp.Value, nil
}

func (s *Service) Get(ctx context.Context, messageID string) (*Message, error) {
	if s.Client == nil {
		return nil, errors.New("mail service requires a graph client")
	}

	params := url.Values{}
	params.Set("$select", "id,subject,webLink,from,toRecipients,ccRecipients,receivedDateTime,bodyPreview,body")
	path := "/me/messages/" + url.PathEscape(messageID) + "?" + params.Encode()

	var msg Message
	if err := s.Client.DoJSON(ctx, "GET", path, nil, &msg); err != nil {
		return nil, err
	}
	return &msg, nil
}

func (s *Service) CreateDraft(ctx context.Context, req DraftCreateRequest) (*Message, error) {
	if s.Client == nil {
		return nil, errors.New("mail service requires a graph client")
	}
	if len(req.To) == 0 || req.Subject == "" || req.Body == "" {
		return nil, errors.New("mail draft create: --to, --subject, and --body are required")
	}

	payload := map[string]any{
		"subject": req.Subject,
		"body": map[string]string{
			"contentType": "Text",
			"content":     req.Body,
		},
		"toRecipients": BuildRecipients(req.To),
	}
	if len(req.Cc) > 0 {
		payload["ccRecipients"] = BuildRecipients(req.Cc)
	}

	var msg Message
	if err := s.Client.DoJSON(ctx, "POST", "/me/messages", payload, &msg); err != nil {
		return nil, err
	}
	return &msg, nil
}

func (s *Service) CreateReplyDraft(ctx context.Context, messageID string, replyAll bool, body string) (*Message, error) {
	if s.Client == nil {
		return nil, errors.New("mail service requires a graph client")
	}
	if messageID == "" {
		return nil, errors.New("mail draft reply: message ID is required")
	}

	path := "/me/messages/" + url.PathEscape(messageID) + "/createReply"
	if replyAll {
		path += "All"
	}

	payload := map[string]any{}
	if body != "" {
		payload["comment"] = body
	}

	var msg Message
	if err := s.Client.DoJSON(ctx, "POST", path, payload, &msg); err != nil {
		return nil, err
	}
	return &msg, nil
}

func (s *Service) List(ctx context.Context, req ListRequest) (*MessageList, error) {
	if s.Client == nil {
		return nil, errors.New("mail service requires a graph client")
	}

	// If page token is provided, use it directly (it's a full URL path with params)
	if req.PageToken != "" {
		var resp MessageList
		if err := s.Client.DoJSON(ctx, "GET", req.PageToken, nil, &resp); err != nil {
			return nil, err
		}
		return &resp, nil
	}

	params := url.Values{}
	params.Set("$select", "id,subject,from,receivedDateTime")

	if req.Max > 0 {
		params.Set("$top", strconv.Itoa(req.Max))
	}
	if req.Skip > 0 {
		params.Set("$skip", strconv.Itoa(req.Skip))
	}

	// Build filter conditions
	var filters []string
	if req.Unread {
		filters = append(filters, "isRead eq false")
	}
	if len(filters) > 0 {
		params.Set("$filter", filters[0])
		for i := 1; i < len(filters); i++ {
			params.Set("$filter", params.Get("$filter")+" and "+filters[i])
		}
	}

	// Order by received date
	if req.OrderAsc {
		params.Set("$orderby", "receivedDateTime asc")
	} else {
		params.Set("$orderby", "receivedDateTime desc")
	}

	// Build path based on folder
	var basePath string
	switch req.Folder {
	case "", "inbox":
		basePath = "/me/mailFolders/inbox/messages"
	case "drafts":
		basePath = "/me/mailFolders/drafts/messages"
	case "sent":
		basePath = "/me/mailFolders/sentitems/messages"
	case "deleted":
		basePath = "/me/mailFolders/deleteditems/messages"
	case "archive":
		basePath = "/me/mailFolders/archive/messages"
	case "junk":
		basePath = "/me/mailFolders/junkemail/messages"
	default:
		// Treat as folder ID
		basePath = "/me/mailFolders/" + url.PathEscape(req.Folder) + "/messages"
	}

	path := basePath + "?" + params.Encode()

	var resp MessageList
	if err := s.Client.DoJSON(ctx, "GET", path, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}
