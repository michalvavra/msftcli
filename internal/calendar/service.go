package calendar

import (
	"context"
	"errors"
	"net/url"
	"strconv"
	"strings"

	"msftcli/internal/graph"
)

type Service struct {
	Client *graph.Client
}

func NewService(client *graph.Client) *Service {
	return &Service{Client: client}
}

func (s *Service) ListCalendars(ctx context.Context, max int) ([]Calendar, error) {
	if s.Client == nil {
		return nil, errors.New("calendar service requires a graph client")
	}
	params := url.Values{}
	if max > 0 {
		params.Set("$top", strconv.Itoa(max))
	}
	params.Set("$select", "id,name,owner")
	path := "/me/calendars"
	if len(params) > 0 {
		path += "?" + params.Encode()
	}

	var resp CalendarList
	if err := s.Client.DoJSON(ctx, "GET", path, nil, &resp); err != nil {
		return nil, err
	}
	return resp.Value, nil
}

func (s *Service) ListEvents(ctx context.Context, calendarID, from, to string, max int) ([]Event, error) {
	if s.Client == nil {
		return nil, errors.New("calendar service requires a graph client")
	}
	if calendarID == "" || from == "" || to == "" {
		return nil, errors.New("calendar events: calendarId, --from, and --to are required")
	}
	params := url.Values{}
	params.Set("startDateTime", from)
	params.Set("endDateTime", to)
	if max > 0 {
		params.Set("$top", strconv.Itoa(max))
	}
	params.Set("$select", "id,subject,start,end,organizer,isCancelled")
	path := "/me/calendars/" + url.PathEscape(calendarID) + "/calendarView?" + params.Encode()

	var resp EventList
	if err := s.Client.DoJSON(ctx, "GET", path, nil, &resp); err != nil {
		return nil, err
	}
	return resp.Value, nil
}

func (s *Service) GetEvent(ctx context.Context, calendarID, eventID string) (*Event, error) {
	if s.Client == nil {
		return nil, errors.New("calendar service requires a graph client")
	}
	if calendarID == "" || eventID == "" {
		return nil, errors.New("calendar event: calendarId and eventId are required")
	}
	params := url.Values{}
	params.Set("$select", "id,subject,start,end,organizer,isCancelled")
	path := "/me/calendars/" + url.PathEscape(calendarID) + "/events/" + url.PathEscape(eventID) + "?" + params.Encode()

	var event Event
	if err := s.Client.DoJSON(ctx, "GET", path, nil, &event); err != nil {
		return nil, err
	}
	return &event, nil
}

func (s *Service) CreateEvent(ctx context.Context, calendarID, summary, from, to, timezone string) (*Event, error) {
	if s.Client == nil {
		return nil, errors.New("calendar service requires a graph client")
	}
	if calendarID == "" || summary == "" || from == "" || to == "" {
		return nil, errors.New("calendar create: calendarId, --summary, --from, and --to are required")
	}
	payload := map[string]any{
		"subject": summary,
		"start": map[string]string{
			"dateTime": from,
			"timeZone": timezone,
		},
		"end": map[string]string{
			"dateTime": to,
			"timeZone": timezone,
		},
	}
	path := "/me/calendars/" + url.PathEscape(calendarID) + "/events"

	var event Event
	if err := s.Client.DoJSON(ctx, "POST", path, payload, &event); err != nil {
		return nil, err
	}
	return &event, nil
}

func (s *Service) UpdateEvent(ctx context.Context, calendarID, eventID, summary, from, to, timezone string) (*Event, error) {
	if s.Client == nil {
		return nil, errors.New("calendar service requires a graph client")
	}
	if calendarID == "" || eventID == "" {
		return nil, errors.New("calendar update: calendarId and eventId are required")
	}
	payload := map[string]any{}
	if summary != "" {
		payload["subject"] = summary
	}
	if from != "" {
		payload["start"] = map[string]string{"dateTime": from, "timeZone": timezone}
	}
	if to != "" {
		payload["end"] = map[string]string{"dateTime": to, "timeZone": timezone}
	}
	if len(payload) == 0 {
		return nil, errors.New("calendar update: nothing to update")
	}

	path := "/me/calendars/" + url.PathEscape(calendarID) + "/events/" + url.PathEscape(eventID)
	var event Event
	if err := s.Client.DoJSON(ctx, "PATCH", path, payload, &event); err != nil {
		return nil, err
	}
	return &event, nil
}

func (s *Service) DeleteEvent(ctx context.Context, calendarID, eventID string) error {
	if s.Client == nil {
		return errors.New("calendar service requires a graph client")
	}
	if calendarID == "" || eventID == "" {
		return errors.New("calendar delete: calendarId and eventId are required")
	}
	path := "/me/calendars/" + url.PathEscape(calendarID) + "/events/" + url.PathEscape(eventID)
	return s.Client.DoJSON(ctx, "DELETE", path, nil, nil)
}

func (s *Service) RespondEvent(ctx context.Context, calendarID, eventID, status, comment string) error {
	if s.Client == nil {
		return errors.New("calendar service requires a graph client")
	}
	if calendarID == "" || eventID == "" {
		return errors.New("calendar respond: calendarId and eventId are required")
	}
	status = strings.ToLower(status)
	var action string
	switch status {
	case "accepted", "accept":
		action = "accept"
	case "declined", "decline":
		action = "decline"
	case "tentative", "tentativelyaccepted", "tentatively_accept":
		action = "tentativelyAccept"
	default:
		return errors.New("calendar respond: status must be accepted, declined, or tentative")
	}

	payload := map[string]any{
		"sendResponse": true,
	}
	if comment != "" {
		payload["comment"] = comment
	}
	path := "/me/calendars/" + url.PathEscape(calendarID) + "/events/" + url.PathEscape(eventID) + "/" + action
	return s.Client.DoJSON(ctx, "POST", path, payload, nil)
}

func (s *Service) FreeBusy(ctx context.Context, calendars []string, from, to, timezone string, interval int) (*ScheduleResponse, error) {
	if s.Client == nil {
		return nil, errors.New("calendar service requires a graph client")
	}
	if len(calendars) == 0 || from == "" || to == "" {
		return nil, errors.New("calendar freebusy: --calendars, --from, and --to are required")
	}
	if interval <= 0 {
		interval = 30
	}

	payload := ScheduleRequest{
		Schedules:                calendars,
		StartTime:                DateTimeZone{DateTime: from, TimeZone: timezone},
		EndTime:                  DateTimeZone{DateTime: to, TimeZone: timezone},
		AvailabilityViewInterval: interval,
	}

	var resp ScheduleResponse
	if err := s.Client.DoJSON(ctx, "POST", "/me/calendar/getSchedule", payload, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}
