package chat

// ChatList represents a list of chats from the Graph API.
type ChatList struct {
	Value    []Chat `json:"value"`
	NextLink string `json:"@odata.nextLink,omitempty"`
}

// Chat represents a Microsoft Teams chat.
type Chat struct {
	ID          string       `json:"id"`
	Topic       string       `json:"topic"`
	ChatType    string       `json:"chatType"`
	CreatedAt   string       `json:"createdDateTime"`
	LastUpdated string       `json:"lastUpdatedDateTime"`
	Members     []ChatMember `json:"members,omitempty"`
	LastMessage *ChatMessage `json:"lastMessagePreview,omitempty"`
}

// ChatMember represents a member of a chat.
type ChatMember struct {
	ID          string `json:"id"`
	DisplayName string `json:"displayName"`
	Email       string `json:"email"`
	UserID      string `json:"userId"`
}

// ChatMessageList represents a list of chat messages.
type ChatMessageList struct {
	Value    []ChatMessage `json:"value"`
	NextLink string        `json:"@odata.nextLink,omitempty"`
}

// ChatMessage represents a message in a chat.
type ChatMessage struct {
	ID           string           `json:"id"`
	CreatedAt    string           `json:"createdDateTime"`
	LastModified string           `json:"lastModifiedDateTime,omitempty"`
	MessageType  string           `json:"messageType"`
	Body         *ChatMessageBody `json:"body"`
	From         *ChatMessageFrom `json:"from"`
	WebURL       string           `json:"webUrl,omitempty"`
}

// ChatMessageBody represents the body of a chat message.
type ChatMessageBody struct {
	ContentType string `json:"contentType"`
	Content     string `json:"content"`
}

// ChatMessageFrom represents the sender of a chat message.
type ChatMessageFrom struct {
	User *ChatUser `json:"user"`
}

// ChatUser represents a user in a chat context.
type ChatUser struct {
	ID          string `json:"id"`
	DisplayName string `json:"displayName"`
}

// ChatListView is the output view for chat list.
type ChatListView struct {
	Items    []ChatListItem `json:"items"`
	NextPage string         `json:"next_page,omitempty"`
}

// ChatListItem represents a single chat in the list view.
type ChatListItem struct {
	ID          string   `json:"id"`
	Type        string   `json:"type"`
	Topic       string   `json:"topic,omitempty"`
	Members     []string `json:"members,omitempty"`
	LastUpdated string   `json:"last_updated,omitempty"`
	LastMessage string   `json:"last_message,omitempty"`
	LastFrom    string   `json:"last_from,omitempty"`
}

// ChatMessageView is the output view for a single message.
type ChatMessageView struct {
	ID        string `json:"id"`
	From      string `json:"from,omitempty"`
	CreatedAt string `json:"created_at"`
	Body      string `json:"body"`
	WebURL    string `json:"web_url,omitempty"`
}

// ChatMessageListView is the output view for message list.
type ChatMessageListView struct {
	Items    []ChatMessageView `json:"items"`
	NextPage string            `json:"next_page,omitempty"`
}

// ChatView is the output view for a single chat.
type ChatView struct {
	ID      string   `json:"id"`
	Type    string   `json:"type"`
	Topic   string   `json:"topic,omitempty"`
	Members []string `json:"members,omitempty"`
}

// ListRequest contains parameters for listing chats.
type ListRequest struct {
	Max       int
	PageToken string
}

// MessagesRequest contains parameters for listing messages.
type MessagesRequest struct {
	ChatID    string
	Max       int
	PageToken string
}
