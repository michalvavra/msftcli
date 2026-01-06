package chat

import (
	"context"
	"errors"
	"net/url"
	"strconv"

	"msftcli/internal/graph"
)

// Service provides operations for Microsoft Teams chat.
type Service struct {
	Client *graph.Client
}

// NewService creates a new chat service.
func NewService(client *graph.Client) *Service {
	return &Service{Client: client}
}

// List returns the user's chats.
func (s *Service) List(ctx context.Context, req ListRequest) (*ChatList, error) {
	if s.Client == nil {
		return nil, errors.New("chat service requires a graph client")
	}

	if req.PageToken != "" {
		var resp ChatList
		if err := s.Client.DoJSON(ctx, "GET", req.PageToken, nil, &resp); err != nil {
			return nil, err
		}
		return &resp, nil
	}

	params := url.Values{}
	params.Set("$select", "id,topic,chatType,lastUpdatedDateTime")
	params.Set("$expand", "lastMessagePreview,members")

	if req.Max > 0 {
		params.Set("$top", strconv.Itoa(req.Max))
	}

	path := "/me/chats?" + params.Encode()

	var resp ChatList
	if err := s.Client.DoJSON(ctx, "GET", path, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// GetMessages returns messages from a chat.
func (s *Service) GetMessages(ctx context.Context, req MessagesRequest) (*ChatMessageList, error) {
	if s.Client == nil {
		return nil, errors.New("chat service requires a graph client")
	}
	if req.ChatID == "" {
		return nil, errors.New("chat ID is required")
	}

	if req.PageToken != "" {
		var resp ChatMessageList
		if err := s.Client.DoJSON(ctx, "GET", req.PageToken, nil, &resp); err != nil {
			return nil, err
		}
		return &resp, nil
	}

	params := url.Values{}
	params.Set("$select", "id,createdDateTime,messageType,body,from,webUrl")
	params.Set("$orderby", "createdDateTime desc")

	if req.Max > 0 {
		params.Set("$top", strconv.Itoa(req.Max))
	}

	path := "/me/chats/" + url.PathEscape(req.ChatID) + "/messages?" + params.Encode()

	var resp ChatMessageList
	if err := s.Client.DoJSON(ctx, "GET", path, nil, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}

// SendMessage sends a message to a chat.
func (s *Service) SendMessage(ctx context.Context, chatID, content string) (*ChatMessage, error) {
	if s.Client == nil {
		return nil, errors.New("chat service requires a graph client")
	}
	if chatID == "" {
		return nil, errors.New("chat ID is required")
	}
	if content == "" {
		return nil, errors.New("message content is required")
	}

	payload := map[string]any{
		"body": map[string]string{
			"content": content,
		},
	}

	path := "/me/chats/" + url.PathEscape(chatID) + "/messages"

	var msg ChatMessage
	if err := s.Client.DoJSON(ctx, "POST", path, payload, &msg); err != nil {
		return nil, err
	}
	return &msg, nil
}

// GetOrCreateOneOnOne gets or creates a 1:1 chat with another user.
func (s *Service) GetOrCreateOneOnOne(ctx context.Context, userEmail string) (*Chat, error) {
	if s.Client == nil {
		return nil, errors.New("chat service requires a graph client")
	}
	if userEmail == "" {
		return nil, errors.New("user email is required")
	}

	// First, get the current user's ID
	var me struct {
		ID string `json:"id"`
	}
	if err := s.Client.DoJSON(ctx, "GET", "/me?$select=id", nil, &me); err != nil {
		return nil, err
	}

	// Create (or get existing) 1:1 chat
	payload := map[string]any{
		"chatType": "oneOnOne",
		"members": []map[string]any{
			{
				"@odata.type":     "#microsoft.graph.aadUserConversationMember",
				"roles":           []string{"owner"},
				"user@odata.bind": "https://graph.microsoft.com/v1.0/users/" + me.ID,
			},
			{
				"@odata.type":     "#microsoft.graph.aadUserConversationMember",
				"roles":           []string{"owner"},
				"user@odata.bind": "https://graph.microsoft.com/v1.0/users/" + url.PathEscape(userEmail),
			},
		},
	}

	var chat Chat
	if err := s.Client.DoJSON(ctx, "POST", "/chats", payload, &chat); err != nil {
		return nil, err
	}
	return &chat, nil
}

// Get returns a single chat by ID.
func (s *Service) Get(ctx context.Context, chatID string) (*Chat, error) {
	if s.Client == nil {
		return nil, errors.New("chat service requires a graph client")
	}
	if chatID == "" {
		return nil, errors.New("chat ID is required")
	}

	params := url.Values{}
	params.Set("$select", "id,topic,chatType,createdDateTime,lastUpdatedDateTime")
	params.Set("$expand", "members")

	path := "/me/chats/" + url.PathEscape(chatID) + "?" + params.Encode()

	var chat Chat
	if err := s.Client.DoJSON(ctx, "GET", path, nil, &chat); err != nil {
		return nil, err
	}
	return &chat, nil
}
