package calendar

import (
	"fmt"
	"os/exec"
	"strconv"
	"strings"
)

// Calendars returns the names of all calendars.
func Calendars() (string, error) {
	script := `tell application "Calendar" to get name of every calendar`
	out, err := osascript(script)
	if err != nil {
		return "", fmt.Errorf("listing calendars: %w", err)
	}
	names := strings.Split(out, ", ")
	var sb strings.Builder
	for _, n := range names {
		n = strings.TrimSpace(n)
		if n != "" {
			sb.WriteString(n)
			sb.WriteString("\n")
		}
	}
	return sb.String(), nil
}

// ListEvents returns events for today or this week, optionally filtered by calendar.
func ListEvents(week bool, calName string) (string, error) {
	var timeRange string
	if week {
		timeRange = `set weekStart to current date
	set hours of weekStart to 0
	set minutes of weekStart to 0
	set seconds of weekStart to 0
	set weekEnd to weekStart + (7 * 86400)
	set rangeStart to weekStart
	set rangeEnd to weekEnd`
	} else {
		timeRange = `set todayStart to current date
	set hours of todayStart to 0
	set minutes of todayStart to 0
	set seconds of todayStart to 0
	set todayEnd to todayStart + (86400 - 1)
	set rangeStart to todayStart
	set rangeEnd to todayEnd`
	}

	var calFilter string
	if calName != "" {
		calFilter = fmt.Sprintf(`
	set calList to {calendar %q}`, calName)
	} else {
		calFilter = `
	set calList to every calendar`
	}

	script := fmt.Sprintf(`tell application "Calendar"
	%s%s
	set output to ""
	repeat with c in calList
		repeat with e in (every event of c whose start date >= rangeStart and start date <= rangeEnd)
			set output to output & (summary of e) & "|" & ((start date of e) as string) & "|" & ((end date of e) as string) & "|" & (name of c) & "\n"
		end repeat
	end repeat
	return output
end tell`, timeRange, calFilter)

	out, err := osascript(script)
	if err != nil {
		return "", fmt.Errorf("listing events: %w", err)
	}
	return formatEvents(out), nil
}

// NextEvent returns the next upcoming event across all calendars.
func NextEvent() (string, error) {
	script := `tell application "Calendar"
	set now to current date
	set rangeEnd to now + (30 * 86400)
	set bestEvent to missing value
	set bestStart to rangeEnd
	repeat with c in every calendar
		repeat with e in (every event of c whose start date >= now and start date <= rangeEnd)
			if start date of e < bestStart then
				set bestStart to start date of e
				set bestEvent to e
			end if
		end repeat
	end repeat
	if bestEvent is missing value then return "No upcoming events"
	return (summary of bestEvent) & "|" & ((start date of bestEvent) as string) & "|" & ((end date of bestEvent) as string)
end tell`
	out, err := osascript(script)
	if err != nil {
		return "", fmt.Errorf("getting next event: %w", err)
	}
	if out == "No upcoming events" {
		return out, nil
	}
	parts := strings.SplitN(out, "|", 3)
	if len(parts) < 3 {
		return out, nil
	}
	return fmt.Sprintf("%s\n  Start: %s\n  End:   %s", parts[0], parts[1], parts[2]), nil
}

// AddEvent creates a new calendar event.
func AddEvent(title, calName, date, timeStr string, duration int) (string, error) {
	if calName == "" {
		calName = "Calendar" // default calendar
	}
	if duration <= 0 {
		duration = 60
	}

	dateParts := strings.Split(date, "-")
	if len(dateParts) != 3 {
		return "", fmt.Errorf("invalid date format %q, expected YYYY-MM-DD", date)
	}
	year, month, day := dateParts[0], dateParts[1], dateParts[2]

	timeParts := strings.Split(timeStr, ":")
	if len(timeParts) != 2 {
		return "", fmt.Errorf("invalid time format %q, expected HH:MM", timeStr)
	}
	hour, minute := timeParts[0], timeParts[1]

	script := `on run argv
	set evTitle to item 1 of argv
	set calName to item 2 of argv
	set y to (item 3 of argv) as integer
	set m to (item 4 of argv) as integer
	set d to (item 5 of argv) as integer
	set h to (item 6 of argv) as integer
	set mn to (item 7 of argv) as integer
	set dur to (item 8 of argv) as integer
	tell application "Calendar"
		tell calendar calName
			set startD to current date
			set day of startD to 1
			set month of startD to m
			set year of startD to y
			set day of startD to d
			set hours of startD to h
			set minutes of startD to mn
			set seconds of startD to 0
			set endD to startD + (dur * 60)
			make new event with properties {summary:evTitle, start date:startD, end date:endD}
		end tell
	end tell
end run`

	_, err := osascriptWithArgs(script, title, calName, year, month, day, hour, minute, strconv.Itoa(duration))
	if err != nil {
		return "", fmt.Errorf("adding event: %w", err)
	}
	return fmt.Sprintf("Created event %q on %s at %s:%s (%d min) in calendar %q", title, date, hour, minute, duration, calName), nil
}

func formatEvents(raw string) string {
	lines := strings.Split(raw, `\n`)
	var sb strings.Builder
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		parts := strings.SplitN(line, "|", 4)
		if len(parts) < 4 {
			sb.WriteString(line)
			sb.WriteString("\n")
			continue
		}
		sb.WriteString(fmt.Sprintf("- %s  %s - %s  [%s]\n", parts[0], parts[1], parts[2], parts[3]))
	}
	return sb.String()
}

func osascript(script string) (string, error) {
	cmd := exec.Command("osascript", "-e", script)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("%s: %s", err, strings.TrimSpace(string(out)))
	}
	return strings.TrimSpace(string(out)), nil
}

func osascriptWithArgs(script string, args ...string) (string, error) {
	cmdArgs := []string{"-e", script}
	for _, a := range args {
		if n, err := strconv.Atoi(a); err == nil {
			cmdArgs = append(cmdArgs, strconv.Itoa(n))
		} else {
			cmdArgs = append(cmdArgs, a)
		}
	}
	cmd := exec.Command("osascript", cmdArgs...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("%s: %s", err, strings.TrimSpace(string(out)))
	}
	return strings.TrimSpace(string(out)), nil
}
