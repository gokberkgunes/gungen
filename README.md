# gungen

A Go terminal calendar and task manager built with [belgi](../belgi). Use
the colored tabs to see which view is active.

- **Month** uses the available terminal height for its Monday-first grid.
  Long titles can wrap onto a second line when there is room.
- **Week** shows seven day columns starting on Monday, with room for more items.
- **Kanban** shows tasks in Todo, Doing, and Done columns.
- **Planner** pairs a compact month with the selected day's appointments and
  scheduled tasks. It also lists undated tasks. A dot marks dates with items.

The layout shrinks with the terminal down to 60 columns by 20 lines. A
smaller terminal cuts off the right and bottom of that layout.

## Build

Keep `belgi` and `gungen` in sibling directories. From `gungen`, run:

```sh
make
./gungen
```

Build as your regular user with `make`. Then run `make install` for
`~/.local/bin/gungen` or `sudo make install` for `/usr/local/bin/gungen`.
`make install` copies only the binary. `sudo make install` also installs
`gungen.conf` and `input.conf` from the samples in `doc/` when they are
missing. For an existing file that differs from its sample, it writes
`gungen.conf.new` or `input.conf.new` next to it, so you can merge new defaults. Run `make uninstall` or `sudo make uninstall` to remove
the corresponding binary. `sudo make uninstall` also removes the `.new` files.
Your own config files stay. If sudo clears your custom `XDG_CONFIG_HOME`, pass
`XDG_CONFIG_HOME="$XDG_CONFIG_HOME"` as a make argument for both operations.

The build targets Linux and uses the local belgi checkout. Run `make test` to
vet and test gungen.

## Use

- **Switch views.** Press `1`, `2`, `3`, or `4` for Month, Week, Kanban, or Planner.
  `Tab` and `Shift-Tab` cycle forward and backward through the views.
- **Navigate.** Use `h/l` to move by day in calendar views, or by column in
  Kanban. Use `j/k` to move by week in Month and Planner, or by item in Week
  and Kanban.
  `J/K` selects items in any view, `G` jumps to the last item, and
  `PgUp/PgDn` scrolls by half a page. Use `[/]` to change the month or week,
  `t` to jump to today, and `g` or `D` to go to a date. `/` filters the
  current view by title or notes. `Esc` clears the filter.
- **Add items.** Press `a` for a task or `m` for an appointment. New items use
  the selected date. Leave an appointment's times blank for an all-day entry.
  An end time earlier than the start ends the next day. Overnight appointments
  appear on their start date with `(+1d)` in the selected item's details.
  Use `Tab` to move between fields, `Enter` to save, or `Esc` to cancel.
  After editing a field, press `y` at the discard prompt to close the form.
- **Manage items.** Press `Enter` or `e` to edit an item. Tasks can have a
  priority from 1 to 3 and can be undated. `H/L` moves a task back or forward
  through Todo, Doing, and Done. `s` cycles through those same statuses, and
  `Space` toggles completion. `x` asks before deleting, and `u` undoes the last
  saved change in the current session.

Press `q` to quit, or `Ctrl-Z` to suspend and `fg` to return. Your
`input.conf` lists every key.

For a dated task, set **Repeat** to `daily`, `weekly`, `monthly`, or `yearly`.
Completing it moves the due date forward one interval and returns it to Todo.
Monthly and yearly repeats use the last day when the target month is shorter.
Undo restores the previous due date and status.

## Config

Gungen keeps its config in `$XDG_CONFIG_HOME/gungen` or, when
`XDG_CONFIG_HOME` is unset, `~/.config/gungen`. It reads two files there:

- `gungen.conf` holds settings, one `setting = value` per line.
- `input.conf` holds key bindings, one `key action` per line.

On start, gungen writes any missing file from its sample, [gungen.conf](doc/gungen.conf)
or [input.conf](doc/input.conf). It never changes an existing file.

Weeks start on Monday and Month fills the available height by default. Set
`week_start = sunday` to change the first day or `month_cell_height = 6` to
limit each date to six lines.

Day numbers sit on each cell's top border so entries can use every line.
Set `date_position` to `border-left`, `border-right`, `line` (a line of its
own), `top-right`, or `bottom-right`. Set `date_color` to a color name such as
`yellow` or `bright-blue`, a palette number from 0 to 255, or `default`.
The selected date uses the accent color, and today is underlined.

Set `enter_creates_task = true` to open a new task with Enter on an empty day.

In `input.conf`, each line binds a key to a named action. A new
`input.conf` lists every default binding, as in the [sample](doc/input.conf),
so you can rebind an action by changing its key. For example, change
`tab next-view` to `J next-view` to switch views with Shift-j, then move
`next-item` from `J` to another key: each key can appear only once. Deleting
a line restores that key's default, and binding a key to `none` makes it do
nothing. Keys are case-sensitive. Use `space` for the space bar and `ctrl-n`
for Ctrl-N. Bindings apply in the four main views. Forms and dialogs keep
their usual keys.

## Data

Gungen starts with an empty calendar and task list when its database is
missing. Your first saved change creates `$XDG_DATA_HOME/gungen/items.json`
or `~/.local/share/gungen/items.json`. Later changes save immediately.

Use `gungen --data /path/to/items.json` for a separate database.
