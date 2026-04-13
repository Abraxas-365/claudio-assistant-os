package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/Abraxas-365/claudio-assistant-os/internal/calendar"
	"github.com/Abraxas-365/claudio-assistant-os/internal/mail"
	"github.com/Abraxas-365/claudio-assistant-os/internal/notes"
	"github.com/Abraxas-365/claudio-assistant-os/internal/reminders"
)

var Version = "dev"

const description = `macOS personal assistant plugin for Claudio. Manage Apple Reminders, Mail, Calendar, and Obsidian vault notes via osascript and file I/O.`

const instructions = `Use this plugin to manage your macOS personal productivity apps.

## Domains
- rem   — Apple Reminders (lists, add, complete)
- mail  — Apple Mail (inbox, read, search)
- cal   — Apple Calendar (events, add)
- note  — Obsidian vault notes (daily notes, create, search)

## Commands
  rem lists                          List all reminder lists
  rem ls [<list>]                    List reminders (all or specific list)
  rem add <title> <list> [--date YYYY-MM-DD] [--time HH:MM]
                                     Add a reminder
  rem done <title> <list>            Mark reminder complete

  mail accounts                      List mail accounts
  mail ls [--unread] [--account <name>] [--limit N]
                                     List inbox messages
  mail read <index>                  Read message at index (from last ls)
  mail search <query>                Search all mail

  cal calendars                      List all calendars
  cal ls [--today|--week] [--cal <name>]
                                     List events (default: today)
  cal next                           Next upcoming event
  cal add <title> --date YYYY-MM-DD --time HH:MM [--duration 60] [--cal <name>]
                                     Add calendar event

  note today                         Today's daily note (create if missing)
  note new <title> [--area|--inbox|--project|--notes] [--tags tag1,tag2]
                                     Create a new note
  note ls [<subdir>]                 List .md files (default: notes/)
  note find <query>                  Search across entire vault
  note open <title>                  Open note in Obsidian

## Examples
  claudio-assistant-os rem ls
  claudio-assistant-os rem add "Buy groceries" Personal --date 2025-01-15
  claudio-assistant-os cal ls --week
  claudio-assistant-os note today
  claudio-assistant-os note find "meeting notes"
  claudio-assistant-os mail ls --unread --limit 5`

const hooksSnippet = `{"hooks": {}}`

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintf(os.Stderr, "Usage: claudio-assistant-os <domain> <command> [args...]\n")
		fmt.Fprintf(os.Stderr, "Domains: rem, mail, cal, note\n")
		os.Exit(1)
	}

	cmd := os.Args[1]

	switch cmd {
	case "--describe":
		fmt.Print(description)
		return
	case "--schema":
		printSchema()
		return
	case "--instructions":
		fmt.Print(instructions)
		return
	case "--version":
		fmt.Println(Version)
		return
	case "--hooks", "hooks":
		fmt.Print(hooksSnippet)
		return
	case "install-hooks":
		fmt.Println("No hooks to install for claudio-assistant-os")
		return
	}

	// Domain dispatch
	if len(os.Args) < 3 {
		fmt.Fprintf(os.Stderr, "Usage: claudio-assistant-os %s <command> [args...]\n", cmd)
		os.Exit(1)
	}

	domain := os.Args[1]
	subcmd := os.Args[2]
	args := os.Args[3:]

	switch domain {
	case "rem":
		dispatchReminders(subcmd, args)
	case "mail":
		dispatchMail(subcmd, args)
	case "cal":
		dispatchCalendar(subcmd, args)
	case "note":
		dispatchNotes(subcmd, args)
	default:
		fmt.Fprintf(os.Stderr, "Error: unknown domain %q. Valid: rem, mail, cal, note\n", domain)
		os.Exit(1)
	}
}

// --- Reminders ---

func dispatchReminders(subcmd string, args []string) {
	switch subcmd {
	case "lists":
		out, err := reminders.Lists()
		exitOnErr(err)
		fmt.Print(out)

	case "ls":
		listName := ""
		if len(args) > 0 {
			listName = args[0]
		}
		out, err := reminders.ListReminders(listName)
		exitOnErr(err)
		fmt.Print(out)

	case "add":
		if len(args) < 2 {
			fmt.Fprintf(os.Stderr, "Usage: rem add <title> <list> [--date YYYY-MM-DD] [--time HH:MM]\n")
			os.Exit(1)
		}
		title := args[0]
		list := args[1]

		fs := flag.NewFlagSet("rem-add", flag.ContinueOnError)
		dateFlag := fs.String("date", "", "Due date (YYYY-MM-DD)")
		timeFlag := fs.String("time", "", "Due time (HH:MM)")
		fs.Parse(args[2:])

		out, err := reminders.Add(title, list, *dateFlag, *timeFlag)
		exitOnErr(err)
		fmt.Println(out)

	case "done":
		if len(args) < 2 {
			fmt.Fprintf(os.Stderr, "Usage: rem done <title> <list>\n")
			os.Exit(1)
		}
		out, err := reminders.Done(args[0], args[1])
		exitOnErr(err)
		fmt.Println(out)

	default:
		fmt.Fprintf(os.Stderr, "Error: unknown rem command %q. Valid: lists, ls, add, done\n", subcmd)
		os.Exit(1)
	}
}

// --- Mail ---

func dispatchMail(subcmd string, args []string) {
	switch subcmd {
	case "accounts":
		out, err := mail.Accounts()
		exitOnErr(err)
		fmt.Print(out)

	case "ls":
		fs := flag.NewFlagSet("mail-ls", flag.ContinueOnError)
		unread := fs.Bool("unread", false, "Show only unread messages")
		account := fs.String("account", "", "Filter by account name")
		limit := fs.Int("limit", 20, "Maximum messages to show")
		fs.Parse(args)

		out, err := mail.ListMessages(*unread, *account, *limit)
		exitOnErr(err)
		fmt.Print(out)

	case "read":
		if len(args) < 1 {
			fmt.Fprintf(os.Stderr, "Usage: mail read <index>\n")
			os.Exit(1)
		}
		idx, err := strconv.Atoi(args[0])
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: index must be a number, got %q\n", args[0])
			os.Exit(1)
		}
		out, err := mail.ReadMessage(idx)
		exitOnErr(err)
		fmt.Println(out)

	case "search":
		if len(args) < 1 {
			fmt.Fprintf(os.Stderr, "Usage: mail search <query>\n")
			os.Exit(1)
		}
		query := strings.Join(args, " ")
		out, err := mail.Search(query)
		exitOnErr(err)
		fmt.Print(out)

	default:
		fmt.Fprintf(os.Stderr, "Error: unknown mail command %q. Valid: accounts, ls, read, search\n", subcmd)
		os.Exit(1)
	}
}

// --- Calendar ---

func dispatchCalendar(subcmd string, args []string) {
	switch subcmd {
	case "calendars":
		out, err := calendar.Calendars()
		exitOnErr(err)
		fmt.Print(out)

	case "ls":
		fs := flag.NewFlagSet("cal-ls", flag.ContinueOnError)
		today := fs.Bool("today", false, "Show today's events (default)")
		week := fs.Bool("week", false, "Show this week's events")
		cal := fs.String("cal", "", "Filter by calendar name")
		fs.Parse(args)

		showWeek := *week
		_ = today // today is the default
		out, err := calendar.ListEvents(showWeek, *cal)
		exitOnErr(err)
		fmt.Print(out)

	case "next":
		out, err := calendar.NextEvent()
		exitOnErr(err)
		fmt.Println(out)

	case "add":
		fs := flag.NewFlagSet("cal-add", flag.ContinueOnError)
		dateFlag := fs.String("date", "", "Event date (YYYY-MM-DD) [required]")
		timeFlag := fs.String("time", "", "Event time (HH:MM) [required]")
		duration := fs.Int("duration", 60, "Duration in minutes")
		cal := fs.String("cal", "", "Calendar name")

		if len(args) < 1 {
			fmt.Fprintf(os.Stderr, "Usage: cal add <title> --date YYYY-MM-DD --time HH:MM [--duration 60] [--cal <name>]\n")
			os.Exit(1)
		}
		title := args[0]
		fs.Parse(args[1:])

		if *dateFlag == "" || *timeFlag == "" {
			fmt.Fprintf(os.Stderr, "Error: --date and --time are required for cal add\n")
			os.Exit(1)
		}

		out, err := calendar.AddEvent(title, *cal, *dateFlag, *timeFlag, *duration)
		exitOnErr(err)
		fmt.Println(out)

	default:
		fmt.Fprintf(os.Stderr, "Error: unknown cal command %q. Valid: calendars, ls, next, add\n", subcmd)
		os.Exit(1)
	}
}

// --- Notes ---

func dispatchNotes(subcmd string, args []string) {
	switch subcmd {
	case "today":
		out, err := notes.Today()
		exitOnErr(err)
		fmt.Println(out)

	case "new":
		if len(args) < 1 {
			fmt.Fprintf(os.Stderr, "Usage: note new <title> [--area|--inbox|--project|--notes] [--tags tag1,tag2]\n")
			os.Exit(1)
		}
		title := args[0]

		fs := flag.NewFlagSet("note-new", flag.ContinueOnError)
		areaFlag := fs.Bool("area", false, "Create in areas/")
		inboxFlag := fs.Bool("inbox", false, "Create in inbox/")
		projectFlag := fs.Bool("project", false, "Create in projects/")
		notesFlag := fs.Bool("notes", false, "Create in notes/ (default)")
		tagsFlag := fs.String("tags", "", "Comma-separated tags")
		fs.Parse(args[1:])

		area := "notes"
		if *areaFlag {
			area = "areas"
		} else if *inboxFlag {
			area = "inbox"
		} else if *projectFlag {
			area = "projects"
		} else if *notesFlag {
			area = "notes"
		}

		var tags []string
		if *tagsFlag != "" {
			tags = strings.Split(*tagsFlag, ",")
			for i, t := range tags {
				tags[i] = strings.TrimSpace(t)
			}
		}

		out, err := notes.New(title, area, tags)
		exitOnErr(err)
		fmt.Println(out)

	case "ls":
		subdir := ""
		if len(args) > 0 {
			subdir = args[0]
		}
		out, err := notes.List(subdir)
		exitOnErr(err)
		fmt.Print(out)

	case "find":
		if len(args) < 1 {
			fmt.Fprintf(os.Stderr, "Usage: note find <query>\n")
			os.Exit(1)
		}
		query := strings.Join(args, " ")
		out, err := notes.Find(query)
		exitOnErr(err)
		fmt.Print(out)

	case "open":
		if len(args) < 1 {
			fmt.Fprintf(os.Stderr, "Usage: note open <title>\n")
			os.Exit(1)
		}
		title := strings.Join(args, " ")
		out, err := notes.Open(title)
		exitOnErr(err)
		fmt.Println(out)

	default:
		fmt.Fprintf(os.Stderr, "Error: unknown note command %q. Valid: today, new, ls, find, open\n", subcmd)
		os.Exit(1)
	}
}

// --- Schema ---

func printSchema() {
	schema := map[string]interface{}{
		"type": "object",
		"properties": map[string]interface{}{
			"command": map[string]interface{}{
				"type": "string",
				"enum": []string{
					"rem lists", "rem ls", "rem add", "rem done",
					"mail accounts", "mail ls", "mail read", "mail search",
					"cal calendars", "cal ls", "cal next", "cal add",
					"note today", "note new", "note ls", "note find", "note open",
				},
				"description": strings.Join([]string{
					"Domain + subcommand to run:",
					"  rem lists      — list all reminder lists",
					"  rem ls         — list reminders; args: [list_name]",
					"  rem add        — add reminder; args: <title> <list> [--date YYYY-MM-DD] [--time HH:MM]",
					"  rem done       — mark done; args: <title> <list>",
					"  mail accounts  — list mail accounts",
					"  mail ls        — list inbox; args: [--unread] [--account name] [--limit N]",
					"  mail read      — read message; args: <index>",
					"  mail search    — search mail; args: <query>",
					"  cal calendars  — list calendars",
					"  cal ls         — list events; args: [--today|--week] [--cal name]",
					"  cal next       — next upcoming event",
					"  cal add        — add event; args: <title> --date YYYY-MM-DD --time HH:MM [--duration 60] [--cal name]",
					"  note today     — today's daily note (creates if missing)",
					"  note new       — create note; args: <title> [--area|--inbox|--project|--notes] [--tags t1,t2]",
					"  note ls        — list notes; args: [subdir]",
					"  note find      — search vault; args: <query>",
					"  note open      — open in Obsidian; args: <title>",
				}, "\n"),
			},
			"args": map[string]interface{}{
				"type": "string",
				"description": strings.Join([]string{
					"Arguments for the chosen command:",
					"  rem lists       → (empty)",
					"  rem ls          → [list_name]  e.g. \"Personal\"",
					"  rem add         → <title> <list> [--date YYYY-MM-DD] [--time HH:MM]  e.g. \"Buy milk\" Personal --date 2025-01-15",
					"  rem done        → <title> <list>  e.g. \"Buy milk\" Personal",
					"  mail accounts   → (empty)",
					"  mail ls         → [--unread] [--account name] [--limit N]  e.g. \"--unread --limit 5\"",
					"  mail read       → <index>  e.g. \"3\"",
					"  mail search     → <query>  e.g. \"invoice\"",
					"  cal calendars   → (empty)",
					"  cal ls          → [--today|--week] [--cal name]  e.g. \"--week --cal Work\"",
					"  cal next        → (empty)",
					"  cal add         → <title> --date YYYY-MM-DD --time HH:MM [--duration 60] [--cal name]",
					"  note today      → (empty)",
					"  note new        → <title> [--area|--inbox|--project|--notes] [--tags t1,t2]",
					"  note ls         → [subdir]  e.g. \"projects\"",
					"  note find       → <query>  e.g. \"meeting\"",
					"  note open       → <title>  e.g. \"project-plan\"",
				}, "\n"),
			},
		},
		"required": []string{"command", "args"},
	}

	data, _ := json.MarshalIndent(schema, "", "  ")
	fmt.Print(string(data))
}

func exitOnErr(err error) {
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}
