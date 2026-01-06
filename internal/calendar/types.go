package calendar

type CalendarList struct {
	Value []Calendar `json:"value"`
}

type Calendar struct {
	ID    string         `json:"id"`
	Name  string         `json:"name"`
	Owner *CalendarOwner `json:"owner"`
}

type CalendarOwner struct {
	Name    string `json:"name"`
	Address string `json:"address"`
}

type EventList struct {
	Value []Event `json:"value"`
}

type Event struct {
	ID          string          `json:"id"`
	Subject     string          `json:"subject"`
	Start       DateTimeZone    `json:"start"`
	End         DateTimeZone    `json:"end"`
	IsCancelled bool            `json:"isCancelled"`
	Organizer   *EventOrganizer `json:"organizer"`
}

type DateTimeZone struct {
	DateTime string `json:"dateTime"`
	TimeZone string `json:"timeZone"`
}

type EventOrganizer struct {
	EmailAddress CalendarOwner `json:"emailAddress"`
}

type EventView struct {
	ID        string `json:"id"`
	Subject   string `json:"subject"`
	Start     string `json:"start"`
	End       string `json:"end"`
	Organizer string `json:"organizer,omitempty"`
	Cancelled bool   `json:"cancelled"`
}

type CalendarView struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Owner string `json:"owner,omitempty"`
}

type ScheduleRequest struct {
	Schedules                []string     `json:"schedules"`
	StartTime                DateTimeZone `json:"startTime"`
	EndTime                  DateTimeZone `json:"endTime"`
	AvailabilityViewInterval int          `json:"availabilityViewInterval"`
}

type ScheduleResponse struct {
	Value []Schedule `json:"value"`
}

type Schedule struct {
	ScheduleID       string         `json:"scheduleId"`
	AvailabilityView string         `json:"availabilityView"`
	ScheduleItems    []ScheduleItem `json:"scheduleItems"`
	WorkingHours     *WorkingHours  `json:"workingHours"`
}

type ScheduleItem struct {
	Status string       `json:"status"`
	Start  DateTimeZone `json:"start"`
	End    DateTimeZone `json:"end"`
}

type WorkingHours struct {
	TimeZone   *WorkingTimeZone `json:"timeZone"`
	DaysOfWeek []string         `json:"daysOfWeek"`
	StartTime  string           `json:"startTime"`
	EndTime    string           `json:"endTime"`
}

type WorkingTimeZone struct {
	Name string `json:"name"`
}
