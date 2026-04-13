package mail

import (
	"fmt"
	"os/exec"
	"strings"
)

// Accounts returns the names of all Mail accounts.
func Accounts() (string, error) {
	script := `tell application "Mail" to get name of every account`
	out, err := osascript(script)
	if err != nil {
		return "", fmt.Errorf("listing mail accounts: %w", err)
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

// ListMessages lists inbox messages. If unreadOnly is true, only unread messages.
// account filters by account name (empty = all). limit caps the result count.
func ListMessages(unreadOnly bool, account string, limit int) (string, error) {
	if limit <= 0 {
		limit = 20
	}

	var filter string
	if unreadOnly {
		filter = " whose read status is false"
	}

	// Build mailbox reference
	mailbox := "inbox"
	if account != "" {
		mailbox = fmt.Sprintf(`mailbox "INBOX" of account %q`, account)
	}

	script := fmt.Sprintf(`tell application "Mail"
	set output to ""
	set msgs to (messages of %s%s)
	set cnt to count of msgs
	if cnt > %d then set cnt to %d
	repeat with i from 1 to cnt
		set m to item i of msgs
		set output to output & (i as string) & "|" & (subject of m) & "|" & (sender of m) & "|" & ((date received of m) as string) & "\n"
	end repeat
	return output
end tell`, mailbox, filter, limit, limit)

	out, err := osascript(script)
	if err != nil {
		return "", fmt.Errorf("listing messages: %w", err)
	}
	return formatMessages(out), nil
}

func formatMessages(raw string) string {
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
		sb.WriteString(fmt.Sprintf("%s. %s  from: %s  (%s)\n", parts[0], parts[1], parts[2], parts[3]))
	}
	return sb.String()
}

// ReadMessage reads the full content of a message at the given index (1-based)
// from the unread inbox messages.
func ReadMessage(index int) (string, error) {
	script := fmt.Sprintf(`tell application "Mail"
	set m to item %d of (messages of inbox whose read status is false)
	return (subject of m) & "\n\nFrom: " & (sender of m) & "\nDate: " & ((date received of m) as string) & "\n\n" & (content of m)
end tell`, index)
	out, err := osascript(script)
	if err != nil {
		return "", fmt.Errorf("reading message %d: %w", index, err)
	}
	return out, nil
}

// Search searches inbox messages by query (matches subject or sender).
func Search(query string) (string, error) {
	script := fmt.Sprintf(`tell application "Mail"
	set output to ""
	set results to (messages of inbox whose subject contains %q or sender contains %q)
	set cnt to count of results
	if cnt > 20 then set cnt to 20
	repeat with i from 1 to cnt
		set m to item i of results
		set output to output & (subject of m) & "|" & (sender of m) & "|" & ((date received of m) as string) & "\n"
	end repeat
	return output
end tell`, query, query)
	out, err := osascript(script)
	if err != nil {
		return "", fmt.Errorf("searching mail: %w", err)
	}
	return formatSearchResults(out), nil
}

func formatSearchResults(raw string) string {
	lines := strings.Split(raw, `\n`)
	var sb strings.Builder
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		parts := strings.SplitN(line, "|", 3)
		if len(parts) < 3 {
			sb.WriteString(line)
			sb.WriteString("\n")
			continue
		}
		sb.WriteString(fmt.Sprintf("- %s  from: %s  (%s)\n", parts[0], parts[1], parts[2]))
	}
	return sb.String()
}

// ReadMessageByIndex reads a message at a given index from ALL inbox messages (not just unread).
func ReadMessageByIndex(index int) (string, error) {
	script := fmt.Sprintf(`tell application "Mail"
	set m to item %d of (messages of inbox)
	return (subject of m) & "\n\nFrom: " & (sender of m) & "\nDate: " & ((date received of m) as string) & "\n\n" & (content of m)
end tell`, index)
	out, err := osascript(script)
	if err != nil {
		return "", fmt.Errorf("reading message %d: %w", index, err)
	}
	return out, nil
}

// Send sends an email via Apple Mail.
// If from is non-empty, it sets the sender property (overrides default account).
func Send(to, subject, body, from string) error {
	var senderProp string
	if from != "" {
		senderProp = fmt.Sprintf(", sender:%q", from)
	}
	script := fmt.Sprintf(`tell application "Mail"
	set newMsg to make new outgoing message with properties {subject:%q, content:%q, visible:false%s}
	tell newMsg
		make new to recipient with properties {address:%q}
		send
	end tell
end tell`, subject, body, senderProp, to)
	_, err := osascript(script)
	if err != nil {
		return fmt.Errorf("sending mail: %w", err)
	}
	return nil
}

func osascript(script string) (string, error) {
	cmd := exec.Command("osascript", "-e", script)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("%s: %s", err, strings.TrimSpace(string(out)))
	}
	return strings.TrimSpace(string(out)), nil
}

