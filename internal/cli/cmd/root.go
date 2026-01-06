package cmd

type Root struct {
	Account string `help:"Use a specific account."`
	JSON    bool   `help:"Output JSON."`
	Plain   bool   `help:"Plain TSV output."`

	Auth     AuthCmd     `cmd:"" help:"Manage authentication."`
	Config   ConfigCmd   `cmd:"" help:"Manage configuration."`
	Mail     MailCmd     `cmd:"" help:"Manage mail."`
	Calendar CalendarCmd `cmd:"" help:"Manage calendar."`
	Chat     ChatCmd     `cmd:"" help:"Manage Teams chats."`
}
