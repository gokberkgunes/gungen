# gungen audit

All findings below have been fixed in gungen or belgi. The descriptions and
line numbers record the original behavior. Paths starting with `../belgi/`
refer to the terminal library.

## Resolved issues

### Worth fixing

| Issue | What you see |
| --- | --- |
| Alt key in a form | Alt+letter closes the form and throws away what you typed. |
| Fast Escape | Press Escape and another key quickly, and the second key is lost. |
| Frozen screen: keys | Keys typed while the screen is frozen run after it unfreezes, on a screen you never saw. |
| Frozen screen: kill | While the screen is frozen, `kill` does nothing until it unfreezes. |

### Minor

| Issue | What you see |
| --- | --- |
| Startup errors | A bad database gives unclear messages. |
| Overnight appointments | You can't enter 22:00–01:00. |
| End time only | Entering only an end time says the end must be later than the start. |
| Filter hides new items | With a filter on, a new item that doesn't match says "Task added" but doesn't appear. |
| Turkish search | Searching "ışık" doesn't find "IŞIK". |
| Emoji | Some emoji, like ❤️, push that row's right border out of line in some terminals. |
| Unknown option | `gungen --bogus` prints the error twice. |
| Docs | The README and help screen leave out some keys. One hint says "inbox". |

## Details

### Alt key in a form and fast Escape

Both have one cause. belgi reads Escape followed by another key as Alt+key
and reports it as a single Escape (`../belgi/term/input.go:230`). Many
terminals send Alt+letter as Escape plus the letter. A real Escape followed
quickly by a key looks the same. This happens when they arrive within 35 ms or
together, which is common over SSH.

- In a form, Escape closes it without asking (`internal/ui/form.go:149`).
  Alt+c while typing a title closes the form, and nothing is saved.
- Elsewhere, Escape then `a` sent together opens no form. The `a` is lost.

Fix:

- belgi should never drop the second key. Report Escape, then the key.
- In a form with changes, Escape should ask before discarding. Any key other
  than `y` keeps the form.

Check:

- Send `\x1ba` in one write: the add-task form should open.
- Type a title, then send `\x1bc`: the title should still be there.

### Frozen screen: keys

The screen freezes when an SSH connection stalls or the terminal hangs.
gungen's redraw waits for it (`../belgi/term/render.go:213`). Your keys are
held and delivered when it unfreezes, and gungen runs them all. For example,
you press `j` then `L` on a frozen Kanban. When it unfreezes, the second task
moves to Doing, though you never saw it selected. Delete asks first and `u`
undoes one change, so this is less risky than in tkan.

Fix, the same as planned for tkan:

- If a redraw takes more than half a second, the screen was frozen.
- When it finishes, throw away the keys typed during the freeze. That
  includes those in belgi's own input buffer and those still waiting in the
  terminal (`tcflush` with `TCIFLUSH`). Keep throwing keys away until they
  stop arriving.
- Then show "Keys typed while the screen was stuck were ignored".

Check: stop reading the terminal's output until it's full. Then resize to
force a full redraw. Small redraws still fit, so they don't freeze it. Send
`3`, then `j` and `L`, then read the output again. Both tasks should still
be in Todo.

### Frozen screen: kill

gungen catches SIGTERM, SIGHUP, SIGINT and SIGQUIT, but only looks at them
between keys (`internal/ui/run.go:53`). While a redraw is stuck, they wait,
so only `kill -9` stops it. tkan waits for the terminal in short steps and
checks for signals in between.

Fix: these signals should quit gungen within a second, even during a freeze.

Check: freeze the screen as above, send SIGTERM, and gungen should exit
within a second.

### Startup errors

- An empty database file says only "EOF". It should say the file is empty.
- A symlinked database says "too many levels of symbolic links", because
  symlinks are refused (`internal/state/store.go:40`). It should say symlinks
  aren't supported and suggest `--data` with the real file. Supporting them is
  the other option.
- A database with `"version": 1` and no items list says "unsupported database
  version 1" (`internal/state/store.go:110`). It should say the items list is
  missing.

### Overnight appointments

An end time must be later than the start (`internal/state/item.go:75`), so
22:00–01:00 is refused. Either allow it as ending the next day, or say in the
README that appointments end on the same day.

### End time only

An end time with no start gets "end time must be later than start time"
(`internal/state/item.go:75`). It should ask for a start time, or say to
clear the end time.

### Filter hides new items

When a new or edited item doesn't match the filter, gungen saves it but can't
select it (`internal/ui/form.go:164`). It should say the filter hides it, or
clear the filter.

### Turkish search

Search lowercases both sides (`internal/ui/calendar.go:63`). Uppercase I
becomes i, never ı, so "ışık" doesn't match "IŞIK". Treat I, ı, İ and i as
the same letter when searching.

### Emoji

belgi counts ❤️ (U+2764 with U+FE0F) as one cell, but many terminals draw it
as two (`../belgi/term/width.go`). Count a character followed by U+FE0F as two
cells.

### Unknown option

The flag package prints the error and usage, then `main.go` prints the error
again. Print it once.

### Docs

- The README leaves out `s` (cycle status), `G` (last item), `D` (same as
  `g`), PgUp/PgDn and Shift-Tab.
- The help screen (`internal/ui/overlay.go:102`) leaves out `G`, PgUp/PgDn,
  `D` and `Ctrl-Z`.
- The due date hint says "blank for the inbox" (`internal/ui/overlay.go:75`),
  but everywhere else undated tasks show "No date".

## Already better than tkan

- Long titles scroll while you type.
- An invalid time keeps the form open with everything you typed.
- A bad database names the item that's wrong.
- Keys typed in the same burst as `q` don't reach the shell.

## Worth knowing

- gungen and belgi have separate Git histories.
- gungen starts empty when its database is missing.

## Checks

`go vet ./...` and `go test -race ./...` pass in gungen and belgi.
Pseudo-terminal checks confirmed that Escape preserves edits, stalled redraws
discard queued keys, and SIGTERM, SIGHUP, SIGINT, and SIGQUIT exit in under a
second even with blocked output. They also covered startup errors, overnight
appointments, Turkish search, filtered saves, and help. An unknown option
prints one diagnostic. Renderer tests cover emoji width, clipping, and alignment.
