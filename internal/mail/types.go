package mail

type MessageList struct {
	Value    []Message `json:"value"`
	NextLink string    `json:"@odata.nextLink,omitempty"`
}

type Message struct {
	ID               string      `json:"id"`
	Subject          string      `json:"subject"`
	WebLink          string      `json:"webLink"`
	From             *Recipient  `json:"from"`
	ToRecipients     []Recipient `json:"toRecipients"`
	CcRecipients     []Recipient `json:"ccRecipients"`
	ReceivedDateTime string      `json:"receivedDateTime"`
	BodyPreview      string      `json:"bodyPreview"`
	Body             *ItemBody   `json:"body"`
}

type Recipient struct {
	EmailAddress EmailAddress `json:"emailAddress"`
}

type EmailAddress struct {
	Name    string `json:"name"`
	Address string `json:"address"`
}

type ItemBody struct {
	ContentType string `json:"contentType"`
	Content     string `json:"content"`
}

type MessageView struct {
	ID         string   `json:"id"`
	Subject    string   `json:"subject"`
	WebLink    string   `json:"web_link,omitempty"`
	From       string   `json:"from,omitempty"`
	To         []string `json:"to,omitempty"`
	Cc         []string `json:"cc,omitempty"`
	Received   string   `json:"received,omitempty"`
	Preview    string   `json:"preview,omitempty"`
	BodyFormat string   `json:"body_format,omitempty"`
	Body       string   `json:"body,omitempty"`
}

type MessageListItem struct {
	ID       string `json:"id"`
	Subject  string `json:"subject"`
	From     string `json:"from,omitempty"`
	Received string `json:"received,omitempty"`
}

type MessageListView struct {
	Items    []MessageListItem `json:"items"`
	NextPage string            `json:"next_page,omitempty"`
}

type DraftCreateRequest struct {
	To      []string
	Cc      []string
	Subject string
	Body    string
}

type ListRequest struct {
	Max       int
	Skip      int
	Unread    bool
	Folder    string
	OrderAsc  bool
	PageToken string
}
