package reminders

import (
	"fmt"
	"os/exec"
	"strconv"
	"strings"
)

// Lists returns the names of all Reminders lists.
func Lists() (string, error) {
	script := `tell application "Reminders" to get name of every list`
	out, err := osascript(script)
	if err != nil {
		return "", fmt.Errorf("listing reminder lists: %w", err)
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

// ListReminders returns incomplete reminders, optionally filtered to a specific list.
// If listName is empty, all lists are returned.
func ListReminders(listName string) (string, error) {
	if listName == "" {
		return listAllReminders()
	}
	return listRemindersInList(listName)
}

func listAllReminders() (string, error) {
	// First get all list names, then iterate
	listsOut, err := Lists()
	if err != nil {
		return "", err
	}
	var sb strings.Builder
	for _, name := range strings.Split(strings.TrimSpace(listsOut), "\n") {
		name = strings.TrimSpace(name)
		if name == "" {
			continue
		}
		out, err := listRemindersInList(name)
		if err != nil {
			return "", err
		}
		if out != "" {
			sb.WriteString(fmt.Sprintf("## %s\n", name))
			sb.WriteString(out)
			sb.WriteString("\n")
		}
	}
	return sb.String(), nil
}

func listRemindersInList(listName string) (string, error) {
	script := fmt.Sprintf(`tell application "Reminders"
	set output to ""
	repeat with r in (get reminders in list %q whose completed is false)
		set rName to name of r
		set rDue to ""
		try
			set rDue to (due date of r) as string
		end try
		set output to output & rName & "|" & rDue & "\n"
	end repeat
	return output
end tell`, listName)
	out, err := osascript(script)
	if err != nil {
		return "", fmt.Errorf("listing reminders in %q: %w", listName, err)
	}
	return formatReminders(out), nil
}

func formatReminders(raw string) string {
	lines := strings.Split(raw, `\n`)
	var sb strings.Builder
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		parts := strings.SplitN(line, "|", 2)
		name := parts[0]
		due := ""
		if len(parts) > 1 {
			due = strings.TrimSpace(parts[1])
		}
		if due != "" {
			sb.WriteString(fmt.Sprintf("- %s  (due: %s)\n", name, due))
		} else {
			sb.WriteString(fmt.Sprintf("- %s\n", name))
		}
	}
	return sb.String()
}

// Add creates a new reminder. date and timeStr are optional (empty string to skip).
// date format: YYYY-MM-DD, timeStr format: HH:MM
func Add(title, listName, date, timeStr string) (string, error) {
	if date == "" {
		// No due date
		script := fmt.Sprintf(`tell application "Reminders" to make new reminder in list %q with properties {name:%q}`, listName, title)
		_, err := osascript(script)
		if err != nil {
			return "", fmt.Errorf("adding reminder: %w", err)
		}
		return fmt.Sprintf("Added reminder %q to list %q", title, listName), nil
	}

	// Parse date
	dateParts := strings.Split(date, "-")
	if len(dateParts) != 3 {
		return "", fmt.Errorf("invalid date format %q, expected YYYY-MM-DD", date)
	}
	year, month, day := dateParts[0], dateParts[1], dateParts[2]

	hour, minute := "9", "0" // default 9:00 AM
	if timeStr != "" {
		timeParts := strings.Split(timeStr, ":")
		if len(timeParts) != 2 {
			return "", fmt.Errorf("invalid time format %q, expected HH:MM", timeStr)
		}
		hour, minute = timeParts[0], timeParts[1]
	}

	script := `on run argv
	set rName to item 1 of argv
	set rList to item 2 of argv
	set y to (item 3 of argv) as integer
	set m to (item 4 of argv) as integer
	set d to (item 5 of argv) as integer
	set h to (item 6 of argv) as integer
	set mn to (item 7 of argv) as integer
	tell application "Reminders"
		set dueD to current date
		set day of dueD to 1
		set month of dueD to m
		set year of dueD to y
		set day of dueD to d
		set hours of dueD to h
		set minutes of dueD to mn
		set seconds of dueD to 0
		make new reminder in list rList with properties {name:rName, due date:dueD, remind me date:dueD}
	end tell
end run`

	_, err := osascriptWithArgs(script, title, listName, year, month, day, hour, minute)
	if err != nil {
		return "", fmt.Errorf("adding reminder with date: %w", err)
	}
	return fmt.Sprintf("Added reminder %q to list %q (due: %s %s:%s)", title, listName, date, hour, minute), nil
}

// Done marks a reminder as complete.
func Done(title, listName string) (string, error) {
	script := fmt.Sprintf(`tell application "Reminders"
	repeat with r in reminders in list %q
		if name of r is %q then
			set completed of r to true
			return "done"
		end if
	end repeat
	return "not found"
end tell`, listName, title)
	out, err := osascript(script)
	if err != nil {
		return "", fmt.Errorf("marking reminder done: %w", err)
	}
	if out == "not found" {
		return "", fmt.Errorf("reminder %q not found in list %q", title, listName)
	}
	return fmt.Sprintf("Marked %q as done in list %q", title, listName), nil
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
		// Strip leading zeros for numeric args passed to AppleScript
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
