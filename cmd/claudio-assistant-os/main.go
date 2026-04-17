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
	"github.com/Abraxas-365/claudio-assistant-os/internal/transcribe"
)

var Version = "dev"

const description = `macOS personal assistant plugin for Claudio. Manage Apple Reminders, Mail, Calendar, Obsidian vault notes, and audio/video transcription via OpenAI.`

const instructions = `Use this plugin to manage your macOS personal productivity apps.

## Domains
- rem         — Apple Reminders (lists, add, complete)
- mail        — Apple Mail (inbox, read, search)
- cal         — Apple Calendar (events, add)
- note        — Obsidian vault notes (daily notes, create, search)
- transcribe  — Audio/video transcription via OpenAI (requires OPENAI_API_KEY)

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
  mail send --to <email> --subject <subject> [--body <body>] [--from <email>]
                                     Send an email (--from overrides default account)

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

## IMPORTANT: Quoting rules
Arguments with spaces MUST be quoted. The args field is parsed shell-style.
  CORRECT:   "Buy milk" Personal
  WRONG:     Buy milk Personal   ← splits into 3 args, breaks title and list

## Examples
  claudio-assistant-os rem ls
  claudio-assistant-os rem add "Buy groceries" Personal --date 2025-01-15
  claudio-assistant-os cal ls --week
  claudio-assistant-os note today
  claudio-assistant-os note find "meeting notes"
  claudio-assistant-os mail ls --unread --limit 5

  transcribe file <path> [--model gpt-4o-transcribe] [--lang en] [--prompt "context"] [--format text|json|srt|vtt|verbose] [--diarize]
                                     Transcribe audio or video file to text
                                     Supported: mp3, mp4, m4a, wav, webm, mpeg, mpga (max 25 MB)
                                     --diarize uses gpt-4o-transcribe-diarize for speaker labels
                                     --format verbose returns timestamps per word/segment
                                     Requires OPENAI_API_KEY environment variable

## Transcribe workflow
  # Basic meeting transcript (Spanish)
  claudio-assistant-os transcribe file meeting.mp4 --lang es
  # With speaker identification (Spanish)
  claudio-assistant-os transcribe file meeting.mp4 --lang es --diarize
  # SRT subtitles from a video
  claudio-assistant-os transcribe file video.mp4 --format srt
  # Word-level timestamps (whisper-1 only)
  claudio-assistant-os transcribe file audio.mp3 --model whisper-1 --format verbose`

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
	case "transcribe":
		dispatchTranscribe(subcmd, args)
	default:
		fmt.Fprintf(os.Stderr, "Error: unknown domain %q. Valid: rem, mail, cal, note, transcribe\n", domain)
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
			// no index → list all inbox
			out, err := mail.ListMessages(false, "", 20)
			exitOnErr(err)
			fmt.Print(out)
		} else {
			idx, err := strconv.Atoi(args[0])
			if err != nil {
				fmt.Fprintf(os.Stderr, "Error: index must be a number, got %q\n", args[0])
				os.Exit(1)
			}
			out, err := mail.ReadMessageByIndex(idx)
			exitOnErr(err)
			fmt.Println(out)
		}

	case "search":
		if len(args) < 1 {
			fmt.Fprintf(os.Stderr, "Usage: mail search <query>\n")
			os.Exit(1)
		}
		query := strings.Join(args, " ")
		out, err := mail.Search(query)
		exitOnErr(err)
		fmt.Print(out)

	case "send":
		fs := flag.NewFlagSet("mail-send", flag.ContinueOnError)
		to := fs.String("to", "", "Recipient email address [required]")
		subject := fs.String("subject", "", "Email subject [required]")
		body := fs.String("body", "", "Email body")
		from := fs.String("from", "", "Sender email address (overrides default account)")
		fs.Parse(args)
		if *to == "" || *subject == "" {
			fmt.Fprintf(os.Stderr, "Usage: mail send --to <email> --subject <subject> [--body <body>] [--from <email>]\n")
			os.Exit(1)
		}
		err := mail.Send(*to, *subject, *body, *from)
		exitOnErr(err)
		fmt.Printf("Sent to %s: %q\n", *to, *subject)

	default:
		fmt.Fprintf(os.Stderr, "Error: unknown mail command %q. Valid: accounts, ls, read, search, send\n", subcmd)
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

// --- Transcribe ---

func dispatchTranscribe(subcmd string, args []string) {
	switch subcmd {
	case "file":
		if len(args) < 1 {
			fmt.Fprintf(os.Stderr, "Usage: transcribe file <path> [--model <model>] [--lang <code>] [--prompt <text>] [--format text|json|srt|vtt|verbose] [--diarize]\n")
			os.Exit(1)
		}
		filePath := args[0]

		fs := flag.NewFlagSet("transcribe-file", flag.ContinueOnError)
		model := fs.String("model", "", "Model: gpt-4o-transcribe-diarize (default), gpt-4o-transcribe, gpt-4o-mini-transcribe, whisper-1")
		lang := fs.String("lang", "", "Language code (e.g. en, es). Omit for auto-detect")
		prompt := fs.String("prompt", "", "Context hint to improve accuracy (names, terms, acronyms)")
		format := fs.String("format", "", "Output format: text (default), json, srt, vtt, verbose")
		diarize := fs.Bool("diarize", false, "Enable speaker diarization (uses gpt-4o-transcribe-diarize)")
		fs.Parse(args[1:])

		opts := transcribe.Options{
			Model:    *model,
			Language: *lang,
			Prompt:   *prompt,
		}

		// --diarize overrides model
		if *diarize {
			opts.Model = transcribe.ModelDiarize
		}

		// normalise --format verbose → verbose_json
		switch *format {
		case "verbose":
			opts.Format = "verbose_json"
		case "":
			// leave empty; transcribe.File will default based on model
		default:
			opts.Format = *format
		}

		out, err := transcribe.File(filePath, opts)
		exitOnErr(err)
		fmt.Print(out)

	default:
		fmt.Fprintf(os.Stderr, "Error: unknown transcribe command %q. Valid: file\n", subcmd)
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
					"mail accounts", "mail ls", "mail read", "mail search", "mail send",
					"cal calendars", "cal ls", "cal next", "cal add",
					"note today", "note new", "note ls", "note find", "note open",
					"transcribe file",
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
					"  mail send      — send email; args: --to <email> --subject <subject> [--body <text>] [--from <email>]",
					"  cal calendars  — list calendars",
					"  cal ls         — list events; args: [--today|--week] [--cal name]",
					"  cal next       — next upcoming event",
					"  cal add        — add event; args: <title> --date YYYY-MM-DD --time HH:MM [--duration 60] [--cal name]",
					"  note today      — today's daily note (creates if missing)",
					"  note new        — create note; args: <title> [--area|--inbox|--project|--notes] [--tags t1,t2]",
					"  note ls         — list notes; args: [subdir]",
					"  note find       — search vault; args: <query>",
					"  note open       — open in Obsidian; args: <title>",
					"  transcribe file — transcribe audio/video; args: <path> [--model] [--lang] [--prompt] [--format text|json|srt|vtt|verbose] [--diarize]",
				}, "\n"),
			},
			"args": map[string]interface{}{
				"type": "string",
				"description": strings.Join([]string{
					"Arguments for the chosen command as a single shell-style string.",
					"CRITICAL: Any argument that contains spaces MUST be wrapped in double quotes.",
					"  CORRECT:   \"Buy milk\" Personal",
					"  WRONG:     Buy milk Personal   ← breaks into 3 separate args",
					"",
					"  rem lists       → (empty)",
					"  rem ls          → [\"list name\"]  e.g. \"Personal\" or \"Shopping List\"",
					"  rem add         → \"<title>\" \"<list>\" [--date YYYY-MM-DD] [--time HH:MM]",
					"                    e.g. \"Buy milk\" \"Personal\" --date 2025-01-15 --time 09:00",
					"  rem done        → \"<title>\" \"<list>\"  e.g. \"Buy milk\" \"Personal\"",
					"  mail accounts   → (empty)",
					"  mail ls         → [--unread] [--account \"name\"] [--limit N]  e.g. --unread --limit 5",
					"  mail read       → <index>  e.g. 3",
					"  mail search     → \"<query>\"  e.g. \"invoice from client\"",
					"  mail send       → --to <email> --subject \"<subject>\" [--body \"<text>\"] [--from <email>]",
					"                    e.g. --to bob@example.com --subject \"Hello there\" --body \"Hi Bob\"",
					"  cal calendars   → (empty)",
					"  cal ls          → [--today|--week] [--cal \"name\"]  e.g. --week --cal \"Work Calendar\"",
					"  cal next        → (empty)",
					"  cal add         → \"<title>\" --date YYYY-MM-DD --time HH:MM [--duration 60] [--cal \"name\"]",
					"                    e.g. \"Team standup\" --date 2025-01-15 --time 09:00 --duration 30",
					"  note today      → (empty)",
					"  note new        → \"<title>\" [--area|--inbox|--project|--notes] [--tags t1,t2]",
					"                    e.g. \"Meeting notes\" --project --tags work,client",
					"  note ls         → [subdir]  e.g. projects",
					"  note find       → \"<query>\"  e.g. \"meeting notes\"",
					"  note open       → \"<title>\"  e.g. \"project-plan\"",
					"  transcribe file → <path> [--model gpt-4o-transcribe|gpt-4o-mini-transcribe|whisper-1]",
					"                    [--lang en] [--prompt \"context\"] [--format text|json|srt|vtt|verbose] [--diarize]",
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
