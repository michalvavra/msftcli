package calendar

func BuildCalendarViews(calendars []Calendar) []CalendarView {
	views := make([]CalendarView, 0, len(calendars))
	for _, cal := range calendars {
		owner := ""
		if cal.Owner != nil {
			owner = formatOwner(cal.Owner)
		}
		views = append(views, CalendarView{
			ID:    cal.ID,
			Name:  cal.Name,
			Owner: owner,
		})
	}
	return views
}

func BuildEventViews(events []Event) []EventView {
	views := make([]EventView, 0, len(events))
	for _, event := range events {
		views = append(views, BuildEventView(event))
	}
	return views
}

func BuildEventView(event Event) EventView {
	organizer := ""
	if event.Organizer != nil {
		organizer = formatOwner(&event.Organizer.EmailAddress)
	}
	return EventView{
		ID:        event.ID,
		Subject:   event.Subject,
		Start:     event.Start.DateTime,
		End:       event.End.DateTime,
		Organizer: organizer,
		Cancelled: event.IsCancelled,
	}
}

func formatOwner(owner *CalendarOwner) string {
	if owner == nil {
		return ""
	}
	if owner.Name == "" {
		return owner.Address
	}
	return owner.Name + " <" + owner.Address + ">"
}
