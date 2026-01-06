package cmd

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"msftcli/internal/calendar"
	"msftcli/internal/cli"
)

type CalendarCmd struct {
	List     CalendarListCmd     `cmd:"" help:"List calendars."`
	Events   CalendarEventsCmd   `cmd:"" help:"List events."`
	Event    CalendarEventCmd    `cmd:"" help:"Get event."`
	Create   CalendarCreateCmd   `cmd:"" help:"Create event."`
	Update   CalendarUpdateCmd   `cmd:"" help:"Update event."`
	Delete   CalendarDeleteCmd   `cmd:"" help:"Delete event."`
	Respond  CalendarRespondCmd  `cmd:"" help:"Respond to event."`
	FreeBusy CalendarFreeBusyCmd `cmd:"" help:"Show free and busy info."`
}

type CalendarListCmd struct {
	Max int `help:"Max results." default:"10"`
}

type CalendarEventsCmd struct {
	CalendarID string `arg:"" name:"calendarId" help:"Calendar ID."`
	From       string `help:"Start time (ISO 8601)."`
	To         string `help:"End time (ISO 8601)."`
	Max        int    `help:"Max results." default:"50"`
}

type CalendarEventCmd struct {
	CalendarID string `arg:"" name:"calendarId" help:"Calendar ID."`
	EventID    string `arg:"" name:"eventId" help:"Event ID."`
}

type CalendarCreateCmd struct {
	CalendarID string `arg:"" name:"calendarId" help:"Calendar ID."`
	Summary    string `help:"Event summary."`
	From       string `help:"Start time (ISO 8601)."`
	To         string `help:"End time (ISO 8601)."`
	Timezone   string `help:"Time zone name." default:"UTC"`
}

type CalendarUpdateCmd struct {
	CalendarID string `arg:"" name:"calendarId" help:"Calendar ID."`
	EventID    string `arg:"" name:"eventId" help:"Event ID."`
	Summary    string `help:"Updated summary."`
	From       string `help:"Start time (ISO 8601)."`
	To         string `help:"End time (ISO 8601)."`
	Timezone   string `help:"Time zone name." default:"UTC"`
}

type CalendarDeleteCmd struct {
	CalendarID string `arg:"" name:"calendarId" help:"Calendar ID."`
	EventID    string `arg:"" name:"eventId" help:"Event ID."`
}

type CalendarRespondCmd struct {
	CalendarID string `arg:"" name:"calendarId" help:"Calendar ID."`
	EventID    string `arg:"" name:"eventId" help:"Event ID."`
	Status     string `help:"accepted, declined, or tentative." required:""`
	Comment    string `help:"Optional comment."`
}

type CalendarFreeBusyCmd struct {
	Calendars string `help:"Comma-separated calendar IDs or addresses." required:""`
	From      string `help:"Start time (ISO 8601)."`
	To        string `help:"End time (ISO 8601)."`
	Timezone  string `help:"Time zone name." default:"UTC"`
	Interval  int    `help:"Interval in minutes." default:"30"`
}

func (cmd *CalendarListCmd) Run(ctx context.Context, c *cli.Context) error {
	account, err := c.ResolveAccount(c.Account)
	if err != nil {
		return err
	}
	client, httpCtx, err := c.Graph(ctx, account)
	if err != nil {
		return err
	}

	svc := calendar.NewService(client)
	calendars, err := svc.ListCalendars(httpCtx, cmd.Max)
	if err != nil {
		return fmt.Errorf("calendar list: %w", err)
	}

	views := calendar.BuildCalendarViews(calendars)
	renderer := c.RendererOrDefault()
	if c.Output == cli.OutputJSON {
		return renderer.JSON(views)
	}

	rows := make([][]string, 0, len(views))
	for _, view := range views {
		rows = append(rows, []string{view.ID, view.Name, view.Owner})
	}
	return renderer.Table([]string{"ID", "NAME", "OWNER"}, rows)
}

func (cmd *CalendarEventsCmd) Run(ctx context.Context, c *cli.Context) error {
	if cmd.CalendarID == "" || cmd.From == "" || cmd.To == "" {
		return errors.New("calendar events: calendarId, --from, and --to are required")
	}
	account, err := c.ResolveAccount(c.Account)
	if err != nil {
		return err
	}
	client, httpCtx, err := c.Graph(ctx, account)
	if err != nil {
		return err
	}

	svc := calendar.NewService(client)
	events, err := svc.ListEvents(httpCtx, cmd.CalendarID, cmd.From, cmd.To, cmd.Max)
	if err != nil {
		return fmt.Errorf("calendar events: %w", err)
	}

	views := calendar.BuildEventViews(events)
	renderer := c.RendererOrDefault()
	if c.Output == cli.OutputJSON {
		return renderer.JSON(views)
	}

	rows := make([][]string, 0, len(views))
	for _, view := range views {
		rows = append(rows, []string{view.ID, view.Subject, view.Start, view.End, fmt.Sprintf("%t", view.Cancelled)})
	}
	return renderer.Table([]string{"ID", "SUBJECT", "START", "END", "CANCELLED"}, rows)
}

func (cmd *CalendarEventCmd) Run(ctx context.Context, c *cli.Context) error {
	if cmd.CalendarID == "" || cmd.EventID == "" {
		return errors.New("calendar event: calendarId and eventId are required")
	}
	account, err := c.ResolveAccount(c.Account)
	if err != nil {
		return err
	}
	client, httpCtx, err := c.Graph(ctx, account)
	if err != nil {
		return err
	}

	svc := calendar.NewService(client)
	event, err := svc.GetEvent(httpCtx, cmd.CalendarID, cmd.EventID)
	if err != nil {
		return fmt.Errorf("calendar event: %w", err)
	}

	view := calendar.BuildEventView(*event)
	return renderEventView(c, view)
}

func (cmd *CalendarCreateCmd) Run(ctx context.Context, c *cli.Context) error {
	account, err := c.ResolveAccount(c.Account)
	if err != nil {
		return err
	}
	client, httpCtx, err := c.Graph(ctx, account)
	if err != nil {
		return err
	}

	svc := calendar.NewService(client)
	event, err := svc.CreateEvent(httpCtx, cmd.CalendarID, cmd.Summary, cmd.From, cmd.To, cmd.Timezone)
	if err != nil {
		return fmt.Errorf("calendar create: %w", err)
	}

	view := calendar.BuildEventView(*event)
	return renderEventView(c, view)
}

func (cmd *CalendarUpdateCmd) Run(ctx context.Context, c *cli.Context) error {
	account, err := c.ResolveAccount(c.Account)
	if err != nil {
		return err
	}
	client, httpCtx, err := c.Graph(ctx, account)
	if err != nil {
		return err
	}

	svc := calendar.NewService(client)
	event, err := svc.UpdateEvent(httpCtx, cmd.CalendarID, cmd.EventID, cmd.Summary, cmd.From, cmd.To, cmd.Timezone)
	if err != nil {
		return fmt.Errorf("calendar update: %w", err)
	}

	view := calendar.BuildEventView(*event)
	return renderEventView(c, view)
}

func (cmd *CalendarDeleteCmd) Run(ctx context.Context, c *cli.Context) error {
	account, err := c.ResolveAccount(c.Account)
	if err != nil {
		return err
	}
	client, httpCtx, err := c.Graph(ctx, account)
	if err != nil {
		return err
	}

	svc := calendar.NewService(client)
	if err := svc.DeleteEvent(httpCtx, cmd.CalendarID, cmd.EventID); err != nil {
		return fmt.Errorf("calendar delete: %w", err)
	}

	renderer := c.RendererOrDefault()
	if c.Output == cli.OutputJSON {
		return renderer.JSON(map[string]string{"status": "ok"})
	}
	return renderer.Message("calendar delete ok\n")
}

func (cmd *CalendarRespondCmd) Run(ctx context.Context, c *cli.Context) error {
	account, err := c.ResolveAccount(c.Account)
	if err != nil {
		return err
	}
	client, httpCtx, err := c.Graph(ctx, account)
	if err != nil {
		return err
	}

	svc := calendar.NewService(client)
	if err := svc.RespondEvent(httpCtx, cmd.CalendarID, cmd.EventID, cmd.Status, cmd.Comment); err != nil {
		return fmt.Errorf("calendar respond: %w", err)
	}

	renderer := c.RendererOrDefault()
	if c.Output == cli.OutputJSON {
		return renderer.JSON(map[string]string{"status": "ok"})
	}
	return renderer.Message("calendar respond ok\n")
}

func (cmd *CalendarFreeBusyCmd) Run(ctx context.Context, c *cli.Context) error {
	if cmd.Calendars == "" || cmd.From == "" || cmd.To == "" {
		return errors.New("calendar freebusy: --calendars, --from, and --to are required")
	}
	account, err := c.ResolveAccount(c.Account)
	if err != nil {
		return err
	}
	client, httpCtx, err := c.Graph(ctx, account)
	if err != nil {
		return err
	}

	svc := calendar.NewService(client)
	calendars := splitComma(cmd.Calendars)
	resp, err := svc.FreeBusy(httpCtx, calendars, cmd.From, cmd.To, cmd.Timezone, cmd.Interval)
	if err != nil {
		return fmt.Errorf("calendar freebusy: %w", err)
	}

	renderer := c.RendererOrDefault()
	if c.Output == cli.OutputJSON {
		return renderer.JSON(resp)
	}
	return printFreeBusy(renderer, resp)
}

func renderEventView(c *cli.Context, view calendar.EventView) error {
	renderer := c.RendererOrDefault()
	if c.Output == cli.OutputJSON {
		return renderer.JSON(view)
	}
	if c.Output == cli.OutputPlain {
		return printEventPlain(renderer, view)
	}
	return printEventHuman(renderer, view)
}

func printEventPlain(renderer cli.Renderer, view calendar.EventView) error {
	lines := []string{
		"id\t" + view.ID,
		"subject\t" + view.Subject,
		"start\t" + view.Start,
		"end\t" + view.End,
		"organizer\t" + view.Organizer,
		"cancelled\t" + fmt.Sprintf("%t", view.Cancelled),
	}
	for _, line := range lines {
		if err := renderer.Message("%s\n", line); err != nil {
			return err
		}
	}
	return nil
}

func printEventHuman(renderer cli.Renderer, view calendar.EventView) error {
	if err := renderer.Message("id: %s\n", view.ID); err != nil {
		return err
	}
	if err := renderer.Message("subject: %s\n", view.Subject); err != nil {
		return err
	}
	if view.Organizer != "" {
		if err := renderer.Message("organizer: %s\n", view.Organizer); err != nil {
			return err
		}
	}
	if view.Start != "" {
		if err := renderer.Message("start: %s\n", view.Start); err != nil {
			return err
		}
	}
	if view.End != "" {
		if err := renderer.Message("end: %s\n", view.End); err != nil {
			return err
		}
	}
	return renderer.Message("cancelled: %t\n", view.Cancelled)
}

func printFreeBusy(renderer cli.Renderer, resp *calendar.ScheduleResponse) error {
	if resp == nil || len(resp.Value) == 0 {
		return renderer.Message("no schedules\n")
	}
	for _, schedule := range resp.Value {
		if err := renderer.Message("schedule_id: %s\n", schedule.ScheduleID); err != nil {
			return err
		}
		if schedule.AvailabilityView != "" {
			if err := renderer.Message("availability_view: %s\n", schedule.AvailabilityView); err != nil {
				return err
			}
		}
		if len(schedule.ScheduleItems) == 0 {
			continue
		}
		rows := make([][]string, 0, len(schedule.ScheduleItems))
		for _, item := range schedule.ScheduleItems {
			rows = append(rows, []string{item.Status, item.Start.DateTime, item.End.DateTime})
		}
		if err := renderer.Table([]string{"STATUS", "START", "END"}, rows); err != nil {
			return err
		}
	}
	return nil
}

func splitComma(value string) []string {
	parts := strings.Split(value, ",")
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part != "" {
			out = append(out, part)
		}
	}
	return out
}
