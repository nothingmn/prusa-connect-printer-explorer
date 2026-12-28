# UI specification — the three screens

Two screens, and nothing else: the **Explorer** (the landing page — the printer list and the live view
of one printer on the left, the results grid on the right) and the **File details** screen. Both live in
the module's own UI bundle, which the host serves; neither leaves the module's page. Requirement IDs
refer to `docs/product-requirements.md`, and field names refer to `docs/data-model.md`.

Written to be built from without asking a question: every control, every label, every state and every
order is stated. Where a value's formatting could be guessed, it is given. The eight-column grid, its 25
rows, its numbered paging at the bottom right and its two row actions are unchanged by the landing page
that now surrounds it.

## 1. Screens and routes

The **Explorer** is the landing page: the printer list and the live view of one printer on the left, the
results grid on the right. The **File details** screen is its own page. Both live in the bundle, and
neither leaves the module's page.

| Screen | Route | Opened by |
| --- | --- | --- |
| Explorer (the default landing page) | `#/` | The module's entry in the host's navigation; it is the route the bundle opens with |
| Explorer with a printer live | `#/?printer=<the printer's device id>` | Choosing a printer in the left pane |
| File details | `#/details?printer=<the printer's device id>&path=<the file's path, URL-encoded>` | **View Details** on a row, or a direct link |
| Bridges (the five PrusaLink slots) | `#/bridges` | The `Bridges` link in the Explorer's header, or a direct link (§8) |

The details route carries the printer as well as the path because the same path on two printers is two
files (FR-4), so a path alone does not name one (FR-42, FR-46). A hash with a path and no printer still
opens when exactly one visible printer holds that path; where two do, the page draws its not-found
statement with the control back to the grid rather than guessing.

Both are **hash routes of the single-page bundle**, not module registrations. The host serves the
bundle at its declared `ui.entry` path, the module registers no catch-all, and the bundle resolves
`#/…` itself once the page has loaded — so a deep link to
`#/details?printer=<id>&path=…` works and the OpenAPI
path set stays exactly the ten paths of §6 (twelve registrations, since `/printers` and `/bridges`
each carry two). All three screens
read their state from the
URL, so a reload, a shared link and the browser's back button all land on the same screen with the
same content. No screen navigates outside the module's page, and none opens the host's own
device pages or a PrusaLink page.

## 2. Conventions that apply to every screen

| Topic | Rule |
| --- | --- |
| Time zone | Every instant is stored and transported as UTC and rendered in the browser's local zone. Two readers in two zones see two local times and the same stored value. |
| Dates | `YYYY-MM-DD`. Date and time together: `YYYY-MM-DD HH:MM`. |
| Durations | `4h 05m`; under an hour `42m`; under a minute `<1m`; unknown is an em dash. Never `4.08 hours`, never seconds in a human label. |
| Empty values | An em dash, never a blank cell, never the word "null", never a zero standing in for unknown. The exception is the count column, where `0` is a real value (FR-38). |
| Missing is stated | A field the module does not have says so once, in words, on the details page, rather than implying a zero or a failure. |
| Relative times | "just now", "5 minutes ago", "3 hours ago", "3 days ago", "2 months ago". The absolute value is in the element's title. |
| Keyboard | Every control is reachable by Tab in visual order; the grid rows and the dialogs are navigable without a mouse; focus is always visible. |
| Colour | Never the only signal. Sort direction carries an arrow, print outcome carries a word, errors carry text. |
| Failure text | The module's own plain sentence. The server's or the printer's own error text is never rendered on a screen; it goes to the module's log. |
| Language | Plain, lower-case sentences. No exclamation marks, no jargon, no internal identifiers on screen. |

## 3. Screen 1 — Explorer (the landing page)

The module's first screen. It is one page with a left pane that always shows the printers and the
selected printer's live work, and a right pane that is the results grid — the grid of the earlier
drafts, unchanged (FR-100).

### 3.1 Layout, top to bottom, in this order

```
┌──────────────────────────────┬──────────────────────────────────────────────────────────────┐
│ Printers                     │  [ Search files…            ]   1,248 files · built 2 min ago│  1
│                              │                                                              │
│ fence        FINISHED     ●  │  Filename ▲   Material ↕   Modified ↕   Last printed   …     │  2
│ skull        PRINTING     ●  │  [Any ▾]      [Any ▾]      [Any ▾]      [Any ▾]        …     │  3
├──────────────────────────────┼──────────────────────────────────────────────────────────────┤
│                              │  ▭  skull-bowl_0.4n_0.2mm…  PLA  2026-11-02  3 days  8h 44m  │  4
│                              │     /rich/skull                                              │
│                              │  ▭  fence-post_0.4n_0.2mm…  PETG 2026-10-18  never   2h 10m  │  5
│                              │     /rich/fence                                              │
│                              │  ⋮                                                           │
├──────────────────────────────┼──────────────────────────────────────────────────────────────┤
│ Now printing                 │                                ‹  1  2  3  …  12  13  ›      │
│ ┌────────┐  skull-bowl_0.4n  │                                                              │
│ │preview │  MK4IS · 42 %     │                                                              │
│ └────────┘  3h 12m left      │                                                              │
│ job 8891 · PRINTING          │                                                              │
│ File · Slicer · Summary      │                                                              │
│ Print history · 4 rows       │                                                              │
└──────────────────────────────┴──────────────────────────────────────────────────────────────┘
       A             B   C                                                          1–6
```

| Band | What it is | Requirement |
| --- | --- | --- |
| A | The left pane's printer list: one row per printer the caller can see, each with an enabled switch, its name, its own state word, its connection and its index state. | FR-101, FR-108, FR-111 |
| B | The left pane's live header: the selected printer's name and state and, while it prints, the job's state word, progress, time left and job id. | FR-102, FR-103 |
| C | The left pane's live file detail: the thumbnail and the file's own groups and print history, drawn as the details page draws them. Present only while the selected printer is printing. | FR-102 |
| 1 | The right pane's top row: the search input on the left, the total count line on the right; when more than one printer is visible, one printer filter between them. | FR-9, FR-65, FR-99 |
| 2 | The header row: one header per column, each filterable and sortable column carrying its sort control in the header itself. | FR-22, FR-31 |
| 3 | The filter row: one filter control per filterable column, sitting directly under that column's header. | FR-15 |
| 4–5 | The data rows: 25 per page, one line each for the row plus a second line inside the filename cell. | FR-27, FR-33 |
| 6 | The paging control, at the bottom right of the right pane. | FR-28 |

Nothing else is on the screen. The forbidden controls are listed once, in FR-39 — no toolbar, no
bulk-selection bar, no column chooser, no export, no "upload" or "new folder" control, no breadcrumb —
and the bands above are the whole surface: three bands in the left pane, and the right pane's three
bands plus the two controls it already had.

### 3.2 The left pane — the printer list (band A)

- Width 300–360 px, fixed; the right pane takes the remainder. The pane scrolls on its own, and a
  left-pane refresh never moves the right pane's scroll position (FR-105).
- Heading `Printers`, right-aligned count once there is more than one: `Printers · 2`.
- One row per printer, in this order: an **enabled switch** (FR-108), the printer's name, the printer's
  own state word, its connection, and a second line carrying its index state.
  - The switch is a checkbox labelled for assistive technology *Index <printer name>*. Turning it off
    takes effect immediately and does not change which printer is selected.
  - The state word is the printer's own, in a monospace face and never paraphrased: `FINISHED`,
    `PRINTING`, `IDLE` as the host reports them.
  - Connection is a filled dot with `connected`, or a hollow dot with `not answering`. Colour is never
    the only signal.
- The row is a button, not a link: activating it writes `printer=<device id>` into the URL and redraws
  the live view at once, without waiting for the next refresh. The selected row is marked with a left
  border **and** `aria-current="true"` (FR-101): `aria-selected` is not a valid state on a button, so the
  border is the visual mark and `aria-current` is the programmatic one.
- The switch is disabled, with its reason in its title, when the caller may not operate that printer —
  the switch is an operator action, not a viewer's (FR-108). The row still selects normally.
- Rows are ordered by name, case-insensitive, ascending. A printing printer is **not** moved to the
  top: a list that reorders under the pointer is a trap.
- The index-state line is one of these, in this order of precedence:

| Situation | The second line reads |
| --- | --- |
| Switched off by the operator | `not enabled by this extension · you switched it off` |
| Excluded by the `printer` setting | `not enabled by this extension · the printer setting names another printer` |
| Grant missing | `needs the operator grant` |
| Stick out | `the USB stick is out` |
| First pass running | `indexing — 812 files so far` |
| Read failed | `the printer is not answering` |
| Never read | `not read yet` |
| Complete | `1,248 files · read 2 hours ago` |

- No printer visible: the pane holds one line, `no printer available`, and nothing else (FR-104).
- A printer's row never links anywhere: no device page, no address, no PrusaLink page (§5).

### 3.3 The left pane — the live view (bands B and C)

The live view sits under the list, behind a hairline rule, and it has exactly five states. Every one
is written out in words; none is a blank area (FR-102 to FR-104).

| State | When | What is drawn |
| --- | --- | --- |
| **Nothing selected** | No `printer` in the URL and more than one printer visible | One line: `choose a printer to see it live`. |
| **Printing** | The selected printer's running job is reported by the host | Band B: `Now printing`, the printer's state word, a progress bar with `42 %`, `3h 12m left`, and `job 8891`. Band C: the thumbnail at 240 px wide, the file's display name and folder path, one line of the slicer values that exist, then the four groups of §4.4 stacked in a single column, the slicer configuration of §4.5 in whichever of its four states applies, and the print history of §4.6 under its own heading — newest first, every row, no cap. |
| **Not printing** | The host reports no running job | Band B only: name, model and firmware line, the printer's own state word, its connection, and `last job finished 3 hours ago` (or `no jobs recorded`). No file group, no placeholder file, no empty metadata block (FR-103). |
| **Not answering** | The device record's `connected` is false, or the last read failed | Name, the last state the host reported with its age, `the printer is not answering`, and the index line from §3.2. Nothing about a file (FR-104). |
| **Stick out** | `device.storages.changed` reported the mount gone | Name, the printer's state word, `the USB stick is out, so its files cannot be read`, and the last index line. Nothing about a file (FR-104, FR-93). |

- A refresh replaces bands B and C in place. Their height may change; the right pane and the paging
  band must not move because of it. **Band C is fetched once per file version:** the live answer carries
  the printing job, the printer's record and the file's identity — `printer_id`, `path`, `version` — so
  the pane asks `/file?printer=&path=` when the version changes and reuses that answer while the same
  file prints, rather than re-reading a file's history every 2.5 s (DSG-13).
- The live thumbnail is fetched from the module's own `/thumbnail?printer=&path=` route (FR-91) at 240 px
  wide, and every placeholder rule of §4.2 applies unchanged.
- The print history in band C is the grid of §4.6 with the same five columns, newest first and
  uncapped; at the pane's width its columns truncate rather than introducing a scrollbar of its own.
- A running job whose file is not in the index: band B names the job's own file, and band C says
  `this file is not on the stick any more` and draws no groups (FR-102).
- The pane never claims a state the host did not report: if the host answers no running job, the pane
  shows its not-printing state even when a print was sent seconds ago (FR-106).

### 3.4 Band 1 — the right pane's top row

**Search input** (left, 320–420 px wide, grows to fill spare width up to 420):

- Placeholder: `Search files…`. Label for assistive technology: "Search files by name".
- Empty by default. Focused on first load when the URL carries no query (FR-9).
- A clear control (a cross) appears inside the field whenever it holds text; activating it empties the
  field and restores the unfiltered list.
- Typing updates the grid after 250 ms of no keystroke and writes `q` into the URL (FR-13).
- `Enter` applies immediately. `Escape` clears the field.
- Matching is case-insensitive; `*` and `?` are wildcards (FR-10, FR-11).

**Printer filter** (only when the caller can see more than one printer): a multi-select sitting
between the search input and the count line, at rest reading `all printers`, whose popup lists `all
printers` and one entry per visible printer with that printer's file count. It narrows which files the
grid shows and is written into the URL as `printer_filter` (FR-99). With one visible printer the
control is not drawn at all.

The filter and the left pane's printer list are two different things and neither moves the other: the
list chooses the printer you **watch** (the live pane), the filter chooses whose files you **search**
(the grid). A row's own printer is always the one a print is started on (FR-55).

**Count line** (right, one line, right-aligned, never wraps):

| Situation | Text |
| --- | --- |
| No query, no filters, one printer | `1,248 files` |
| No query, no filters, more than one printer | `2,411 files · 2 printers` |
| Query and/or filters active | `37 of 1,248 files`, or `37 of 2,411 files · 2 printers` with a fleet |
| Index building, first pass | `812 files so far · indexing` |
| Index complete, last read older than an hour | `1,248 files · read 3 hours ago` |
| Index complete, read within the hour | `1,248 files · read 2 minutes ago` |
| A printer is not answering, showing its last index | `1,248 files · last read 2 hours ago · the printer is not answering` |
| A printer's stick is out | `1,248 files · last read 2 hours ago · the USB stick is out` |
| A visible printer's grant is missing | `1,248 files · the module cannot read one printer's folders yet` |
| No printer the caller can see | `no printer available` |
| No printer enabled for this extension | `no printer enabled for this extension` |
| The first build failed with nothing indexed | `nothing indexed yet · the first read failed` |
| Index complete, a rebuild being built beside it | `1,248 files · rebuilding · last full pass 2 hours ago` |
| Index complete, no rebuild | `1,248 files · last full pass 2 hours ago` |

When the index holds history rows that matched no file, one fixed second line sits under the count
line, in the same weight: `3 recorded prints have no file on the stick` (FR-21). It is the only place
that number is shown and it is not a control.

Under that, in the same muted weight and never as a control, one **tier line**: which generation is
live, whether the light index is complete, and how far the deep reads have got (FR-119 to FR-122).
The light half comes from the `/files` index block; the deep half is the `/status` counters, which is
the only route that counts a head read (DSG-35).

| Situation | Text |
| --- | --- |
| Light index complete, deep read working | `generation 3 · light index complete · deep reads 812 so far · 96 queued` |
| Light index complete, deep read with nothing queued | `generation 3 · light index complete · deep reads 908 so far` |
| Light index complete, deep read off | `generation 3 · light index complete · deep reads off` |
| First pass running | `generation 3 · light index building · deep reads 0 so far` |
| Nothing read yet | `light index not read yet · deep reads 0 so far` |
| The counters could not be read | `generation 3 · light index complete · the tier figures could not be read` |

The number after `deep reads` is the head reads the module has made — the deep tier's own count, over
the printers this caller can see — and `queued` is what waits behind them. A generation number of zero
is omitted rather than drawn as a zero.

The number is the count of files matching the current query, filters and printer filter, over the
whole index of every enabled printer the caller can see — not the page (FR-21, FR-69). The line is
plain text; it is not a link.

### 3.5 Bands 2 and 3 — headers, sort controls, filter controls

Each column header carries its own name and, for every column except **icon** and **actions**, a sort
control (FR-22). Directly under each header sits that column's filter control, where the column is
filterable (FR-15).

| Column | Header | Sort control in header | Filter control in band 3 |
| --- | --- | --- | --- |
| icon | none | none | none |
| filename | `Filename` | yes | none — the search input serves it (FR-12) |
| material | `Material` | yes | multi-select, options `Any`, one entry per distinct material in the index, and `not in file name` |
| modified | `Modified` | yes | select: `Any`, `last 7 days`, `last 30 days`, `last 12 months`, `older than 12 months` |
| last printed | `Last printed` | yes | select: `Any`, `never printed`, `printed`, `last 7 days`, `last 30 days`, `last 12 months` |
| duration | `Duration` | yes | select: `Any`, `no estimate`, `under 30 min`, `30 min – 2 h`, `2 – 6 h`, `over 6 h` |
| count | `Count` | yes | select: `Any`, `never printed`, `printed once`, `2 or more` |
| actions | `Actions` | none | none |

Behaviour of the filter controls:

- A control at rest shows `Any` and is visually neutral. A control that is filtering shows its chosen
  value and is visually marked, so an active filter is never invisible (FR-21).
- The material multi-select shows `Any` when nothing is selected and `2 materials` style text when
  several are; its popup lists the values as checkboxes with a `Clear` action.
- Choosing a value applies it immediately and returns the grid to page 1 (FR-26). There is no Apply
  button.
- Every active filter is written into the URL
  (`material=PLA,PETG&modified=30d&last=printed&duration=120to360&count=2plus`), so a reload restores
  it. The values are exactly the vocabulary of §3.11; no second spelling of any value exists.
- Filters combine with AND. Each returns to `Any` on its own.

### 3.6 The columns, in order

Exactly eight, in this order, with these widths at a 1,480 px viewport (FR-31, FR-40). The grid is the
right pane, so its available width is the viewport minus the 300–360 px the left pane takes.

| # | Column | Width | Alignment | Cell content |
| --- | --- | --- | --- | --- |
| 1 | icon | 64 px | centre | The thumbnail fitted into a 48×32 box with its aspect ratio preserved, or a neutral placeholder glyph in the same box. Never larger, never stretched. |
| 2 | filename | remainder, minimum 260 px | left | Line 1: the display name, single line, middle-truncated. Line 2: the folder path — the mount root as `/` and any other folder as `/rich/fence` (data model §2) — prefixed with the printer's name when more than one printer is visible (`fence` — `/rich/fence`, FR-99) — in a lighter weight, single line, middle-truncated. Both carry the full text in the title attribute. |
| 3 | material | 110 px | left | The material, or an em dash. |
| 4 | modified | 120 px | left | `YYYY-MM-DD`, title carries `YYYY-MM-DD HH:MM` in the reader's zone. |
| 5 | last printed | 140 px | left | A relative time with the absolute in the title, or the word `never`. |
| 6 | duration | 110 px | right | The estimated duration from the file name. When the name carries none, the last actual duration followed by the word `printed`. When neither exists, an em dash. |
| 7 | count | 80 px | right | An integer, `0` when never printed. |
| 8 | actions | 190 px | right | Exactly two controls: **Start Print** (button) and **View Details** (link). |

Row height is fixed at 56 px so the paging control does not move as rows change. Below 1,100 px of
grid width the grid scrolls horizontally; cells never wrap and rows never grow to two lines of their
own.

### 3.7 Sort controls and sort keys

The sort control is the header cell itself, a button carrying the column name and a direction marker:

| State | Marker | Accessible state |
| --- | --- | --- |
| This column is the sort key, ascending | `▲` | `aria-sort="ascending"` |
| This column is the sort key, descending | `▼` | `aria-sort="descending"` |
| Not the sort key | a faint `↕` | `aria-sort="none"` |

- One sort key at a time (FR-23). Activating a header that is not the key sorts that column ascending.
  Activating the current key toggles ascending to descending and back.
- **Default sort:** filename ascending, case-insensitive on the display name, ties broken by folder path
  and then by path (FR-24). The default is not written into the URL, so a bare URL always means the
  default. **FR-24 is the requirement, and an earlier draft of this section's "ties broken by printer
  name, then folder path" is superseded by it (DSG-29):** with a fleet, the only thing that orders two
  printers' rows against each other is which printers the caller filtered to, and a printer-name tie-break
  would silently reorder two identical file names by a value the filename column does not even show.
- Sort is applied to the filtered set before paging, and changing it returns to page 1 (FR-26).

| Column | Sort key | Files with no value |
| --- | --- | --- |
| filename | `display_name`, case-folded, then `folder`, then `path` | never absent |
| material | `material`, case-folded, alphabetical | sort last in both directions |
| modified | `modified` as an instant | never absent |
| last printed | `last_printed_at` as an instant | `never` sorts last in both directions |
| duration | `estimated_seconds`, falling back to `last_duration_seconds` | sort last in both directions |
| count | `times_printed` | never absent (`0` is a value) |

### 3.8 Band 6 — paging

- 25 rows per page, fixed (FR-27).
- The control sits at the bottom right of the grid, below the last row, and holds, left to right:
  **previous**, the numbered pages, **next** (FR-28).
- The numbered window is the current page plus up to two neighbours each side, with the first and the
  last page always shown and an ellipsis where it skips (FR-29). Example at page 5 of 13:
  `‹  1  …  3  4  [5]  6  7  …  13  ›`.
- The current page is marked, styled as selected, and is not a link.
- **previous** is disabled on page 1; **next** is disabled on the last page. Both are buttons with
  accessible names "Previous page" and "Next page".
- A page number is a link that writes `page` into the URL, so a page can be linked and a back
  navigation returns to it (FR-30).
- When the whole set fits on one page, the paging band is not drawn at all.

### 3.9 The actions column

Exactly two controls per row, and nothing else in the row is interactive except **View Details**
(FR-41):

| Control | Form | Behaviour |
| --- | --- | --- |
| **Start Print** | Button, primary weight | Opens the confirmation of §4.7 for that row's file and that row's printer. Sends nothing until confirmed. Shown disabled, with the reason in its title and a plain line beside it, in each of the five cases of FR-44: the caller may not operate that printer (`this account may not start prints`), the grant is missing (`the module has no operator grant on this printer`), the printer is not connected (`the printer is not answering`), a job is running or the printer's own guard refuses a start (`the printer reports PRINTING`), or the file is not a print job (`this file is not a print job`). |
| **View Details** | Link | Navigates to `#/details?printer=<that row's printer id>&path=<that file's path>`. Keyboard reachable, opens in the same tab on a plain click, and can be opened in a new tab from the keyboard or a middle click (FR-42). |

The row itself is not clickable. There is no overflow menu, no context menu, no selection checkbox
and no other action hidden behind a control (FR-45).

### 3.10 States of the grid

Every state below is a full-area state of the right pane; the top row keeps its search input, disabled
where the state makes searching meaningless. The left pane keeps its list in every one of them, because
the list is how the operator reaches a printer that is in trouble.

| State | When | What is drawn |
| --- | --- | --- |
| **Loading (first)** | The first page request has not answered | 25 placeholder rows at the fixed row height, the count line reading `…`. No spinner over the grid, so nothing jumps when the data arrives. |
| **Building, nothing indexed yet** | The index is on its first pass and has no completed folder | A centred block: `Indexing the printer's files`, then `812 files so far · 214 folders read` — files found and folders read, never a fraction of a total the module cannot know yet (FR-65) — and an indeterminate progress bar. Search disabled with the reason "the index is still being built". |
| **Building, partly indexed** | The index has rows and is still on its first pass | The grid, drawn from what is indexed, with the count line in its building form (§3.4) and a one-line note above the grid: `Still indexing — some folders are not listed yet.` (FR-66) |
| **Empty storage** | The index completed and the printers have no files | `These printers' storage has no files.` and `Files copied to the stick appear here after the next refresh.` |
| **No match** | A query or a filter matches nothing | `No file matches these filters.` when filters caused it, `No file matches “<query>”.` when the query did, and one control: **Clear search and filters**, which empties the query and every filter and returns to page 1 (FR-14). |
| **Grant missing** | A visible printer is readable by nobody yet — the module may not read its folders | `The module cannot read this printer's folders yet.` then `An administrator must grant this module the operator role on the printer.` and a code block holding the paste-ready request (FR-74), with a copy control, one block per printer whose grant is missing. The search input stays enabled; the grid is drawn from whatever other printers hold, or is not drawn when they hold nothing. |
| **No printer visible** | The caller can see no printer | `This module has no printer you can see.` No printer name, no device id, no hint that one exists — this is the same answer as for a printer that does not exist (FR-68). |
| **No printer enabled** | The caller sees printers but the extension is switched off for all of them | `No printer is enabled for this extension.` and `Turn one on in the list to start indexing it.` (FR-108). The list still shows every printer with its switch. |
| **Stick out** | `device.storages.changed` reported the mount gone | The grid from the last completed index, the count line naming the age of the last read (§3.4), and a one-line note: `The USB stick is out, so its files cannot be read. Showing the files from the last read.` No row is removed while it is out (FR-93). |
| **Printer not answering** | The last read failed | The grid from the last completed index, the count line naming the age of the last read (§3.4), and a one-line note: `The printer is not answering. Showing the files from the last read.` No retry control in the UI: the module retries on its own schedule (FR-64). |
| **First build failed, nothing indexed** | The first pass ended with no completed folder at all | `The printer's files could not be read.` and `The reason is in the module's log.` with the last-attempt time, and no empty grid pretending the storage is empty. The list row says `the printer is not answering`. |
| **Load error** | The page's request failed for any other reason | `The list could not be loaded.` and **Try again**, which repeats the request. The plain reason is in the module's log, not on screen. |

### 3.11 URL state and navigation

| Parameter | Meaning | Example |
| --- | --- | --- |
| `q` | the search text | `q=skull` |
| `material` | comma-separated materials, or `none` for "not in file name" | `material=PLA,PETG` |
| `modified` | `7d`, `30d`, `12m`, `older` | `modified=30d` |
| `last` | `never`, `printed`, `7d`, `30d`, `12m` | `last=printed` |
| `duration` | `none`, `lt30`, `30to120`, `120to360`, `gt360` | `duration=120to360` |
| `count` | `never`, `once`, `2plus` | `count=2plus` |
| `printer` | the left pane's selected printer, by device id | `printer=8f31c2` |
| `printer_filter` | the grid's printer narrowing: a comma list of device ids, or `all` | `printer_filter=8f31c2,4b19aa` |
| `sort` | a column key: `filename`, `material`, `modified`, `last`, `duration`, `count` | `sort=last` |
| `dir` | `asc` or `desc` | `dir=desc` |
| `page` | a page number, 1-based | `page=3` |

Absent parameters mean their defaults, so `#/` is the default view; a missing `printer_filter` means
`all`, and a missing `printer` means nothing is selected (or the only visible printer is, FR-101). A
`printer` or `printer_filter` value the caller cannot see is treated as absent — the list does not mark
it and the live pane draws its no-printer state — so a hand-edited URL cannot confirm that a hidden
printer exists (FR-68, FR-107). Browser back and forward move between states of this screen; returning
from the details page restores the query, filters, sort, page and selected printer exactly (FR-50).

**`printer_filter` is a comma list, and the single-id form is superseded.** `printer_filter=id1,id2`
reproduces a two-printer selection across a reload and a shared link, which a one-id value could not;
`all` (or no parameter) means every visible printer, and an id the caller cannot see — or that no longer
exists — is dropped rather than refused, so a stale link still draws a grid (DSG-21, FR-21).

## 4. Screen 2 — File details

### 4.1 Layout, top to bottom, in this order

```
┌──────────────────────────────────────────────────────────────────────────────────────┐
│  ‹ Back to files                                                                      │  1
├──────────────────────────────────────────────────────────────────────────────────────┤
│  ┌──────────────────────┐   skull-bowl_0.4n_0.2mm_PLA_MK4IS_8h44m.gcode             │  2
│  │                      │   /rich/skull                                                │
│  │      thumbnail       │   PLA · 0.4 mm nozzle · 0.2 mm layers · MK4IS · 8h 44m      │
│  │      320 × 177       │                                                              │
│  │                      │   [ Start Print ]                                            │
│  └──────────────────────┘                                                              │
├──────────────────────────────────────┼───────────────────────────────────────────────┤
│  File                                │  Slicer                                        │  3
│  …                                   │  …                                             │
├──────────────────────────────────────┼───────────────────────────────────────────────┤
│  Print summary                       │  Enrichment                                    │  3
├──────────────────────────────────────┴───────────────────────────────────────────────┤
│  Slicer settings                     312 settings, from the file                    │  3b
│  Filament · Layers · Supports · Adhesion · Surface · Speed · Temperatures · …        │
│  …                                                                                    │
├──────────────────────────────────────────────────────────────────────────────────────┤
│  Print history                                                    4 prints           │  4
│  Started | Ended | Duration | Outcome | Job                                          │
│  …                                                                                    │
└──────────────────────────────────────────────────────────────────────────────────────┘
```

| Band | Contents | Requirement |
| --- | --- | --- |
| 1 | A single **‹ Back to files** link, at the top left, which returns to the grid with its state intact. | FR-50 |
| 2 | The identity block: the thumbnail at 320 px wide, the display name as the page's heading, the folder path beneath it, a one-line summary of the slicer values that exist, and the **Start Print** button. | FR-47, FR-53 |
| 3 | Four metadata groups in a two-column arrangement: File and Slicer on the first row, Print summary and Enrichment on the second. Each group is a heading plus a definition list. | FR-48 |
| 3b | The slicer configuration: every key the file carries, grouped into named sections with an everything-else table. Present in one of four states, never drawn empty. | FR-79 to FR-87 |
| 4 | The print history grid, full width, at the bottom, newest first. | FR-51 |

### 4.2 The thumbnail

- Displayed at 320 px wide, height following the image's own aspect ratio (a device preview is about
  313×173, so about 177 px), never stretched, never cropped, never padded into a square or a fixed box
  other than the 320 px width (FR-47).
- On a neutral background with a hairline border, and a caption beneath it reading `Preview from the
  printer`.
- `has_thumbnail: present` → the image. A load failure after a `present` answer shows the placeholder
  and states `the preview could not be loaded`, without changing the record's presence value.
- `has_thumbnail: absent` → a placeholder box of the same 320 px width and 177 px height, centred
  text `no preview`, caption `This file has no preview`. A firmware file is the common case.
- `has_thumbnail: unknown` → the placeholder box until the answer arrives; the box never changes size.
- **A refused or unavailable preview names its reason, and it is never drawn as "no preview".** The image
  is fetched from the module's own `/thumbnail?printer=&path=` route, which checks that the caller may
  **view** that printer and relays the picture from the printer's PrusaLink — so a viewer who cannot
  operate the printer still sees it (FR-91). Where PrusaLink is not configured for that printer the module
  answers `PREVIEW_UNAVAILABLE` and the image element asks the host's device thumbnail route directly with
  the caller's own session: an operator sees the picture, and a viewer gets 403 or 401 and the placeholder
  reads `this preview needs the operator permission on this printer, or a PrusaLink connection` (PMC-02).
  A transient failure reads `the preview could not be loaded`. Only a 404 from the source means
  `no preview`.

### 4.3 The four groups

| Group | What it answers |
| --- | --- |
| **File** | What this file is and where it sits on the stick. |
| **Slicer** | What the file was sliced as — every value that came from the name or from a `.bgcode` header. |
| **Print summary** | What has happened to it on this printer. |
| **Enrichment** | Where the metadata came from, and what was deliberately not read. |

### 4.4 Fields in each group

Every row is a label and a value. A value the module does not have is an em dash with the reason in
its title, never a blank (FR-49).

**File**

| Label | Field | Format |
| --- | --- | --- |
| Display name | `display_name` | as stored, selectable, wrapped if long |
| Printer | `printer_name` | the printer's name, from the record — the file's own printer, never a selector: a file exists on exactly one printer |
| Folder | `folder` | rendered, not as stored: the mount root reads `/` and every other folder `/rich/fence`. The mount segment (`usb`) is never shown, and no uppercase 8.3 form is ever drawn |
| Path | `path` | as stored, monospace, selectable — `usb/rich/fence`. It is the record's identity, and the one value that reconciles the two path forms a reader will see |
| Short name (8.3) | `short_name` | as stored, in a monospace face |
| Size | `size_bytes` | `1.4 GiB` / `742 KiB`; the exact byte count in the title |
| Modified on the stick | `modified` | `YYYY-MM-DD HH:MM` in the reader's zone |
| Type | `extension` | `gcode`, `bgcode`, `bbf`, or the extension as found |
| Read-only on the stick | `read_only` | `yes` / `no`. The module offers no write either way, so this never changes a control. |

**Slicer**

| Label | Field | Format |
| --- | --- | --- |
| Material | `material` | as stored |
| Nozzle | `nozzle_mm` | `0.4 mm` |
| Layer height | `layer_height_mm` | `0.2 mm` |
| Printer model | `printer_model` | as stored |
| Estimated duration | `estimated_seconds` | `8h 44m` |
| Filament used | `filament_g` | `3.1 g`, and the per-extruder list when the file carried one |
| Tool changes | `tool_changes` | `3, tools 0 to 2` when a full read counted them, otherwise `not counted — the settings at the end of this file have not been read` |

**Print summary**

| Label | Field | Format |
| --- | --- | --- |
| Times printed | `times_printed` | `4`, or `0` with the note `never printed on this printer`. A job printing now does not increment it: while one runs, the value carries `printing now` beside it and moves when the job settles (FR-38, data model §5) |
| Last printed | `last_printed_at` | `2026-11-02 19:41 · 3 days ago` |
| Last outcome | `last_outcome` | `finished`, `failed`, `cancelled`, or `unknown` with the note `the printer did not record how it ended`. `unknown` never reads as a failure. |
| Last duration | `last_duration_seconds` | `8h 41m`, or `not recorded` when the record has no duration |
| Total print time | `total_print_seconds` | `31h 12m`, computed only from records that carry a duration |

**Enrichment**

| Label | Field | Format |
| --- | --- | --- |
| Metadata source | `enrichment_source` | `file name`, `file name and the file's own settings`, or `none — this file's name carries no slicer metadata` |
| Settings inside the file | `config_state`, `config_keys` | `312 settings, read from the end of the file`, `9 settings, from the file's metadata block` (a `.bgcode`), `not read yet — reading them needs the whole file`, or `the read failed` |
| Preview | `has_thumbnail` | `available from the printer`, `this file has none`, or `not checked yet` |
| Content hash | `sha256` | `3f9a2b7c…21d4`, monospace, selectable, full value in the title — or `not computed: the file has not been read to the end, and it is never downloaded only to be hashed` |

### 4.5 The slicer configuration

**What it is.** Every key the file carries, rendered. For a `.gcode` read to its end that is the whole
`prusaslicer_config` block plus the `;` comment lines beside it — several hundred keys. For a
`.bgcode` it is the text metadata block. Nothing is dropped: a key the module does not recognise
appears under **Everything else** rather than vanishing (FR-79).

**Heading line.** `Slicer settings` on the left, a count and a source on the right:

- `312 settings, read from the end of this file on 2026-11-02 19:40`
- `9 settings, from this file's metadata block`
- `not read yet`, or `the read failed`

**The sections.** Fixed order, each collapsible, its heading carrying that section's key count. A key
is placed by its name, case-insensitively, and by name only — never by guessing its meaning — so a
setting from a newer slicer lands in `Everything else` instead of being mistyped into the wrong
section.

| Section | Keys gathered there (examples, not a closed list) |
| --- | --- |
| Filament | `filament_type`, `filament_settings_id`, `filament used *`, `total filament *`, `filament_cost`, `filament_density`, `filament_diameter`, per-extruder lists |
| Layers and perimeters | `layer_height`, `first_layer_height`, `perimeters`, `top_solid_layers`, `bottom_solid_layers`, `fill_pattern`, `fill_density`, `infill_extrusion_width`, `external_perimeters_first` |
| Supports | `support_material`, `support_material_type`, `support_material_style`, `support_material_threshold`, `support_material_angle`, `support_material_interface_layers`, `support_material_xy_spacing`, and the rest of the `support_material*` family |
| Adhesion and brim | `brim_width`, `brim_type`, `brim_separation`, `skirt_height`, `skirt_distance`, `raft_layers` |
| Surface finish | `fuzzy_skin`, `fuzzy_skin_thickness`, `fuzzy_skin_point_dist`, `ironing`, `ironing_type`, `ironing_flowrate` |
| Speed | `*speed*`, `max_volumetric_speed`, `first_layer_speed` |
| Temperatures | `temperature`, `first_layer_temperature`, `bed_temperature`, `first_layer_bed_temperature`, `chamber_temperature`, per-extruder lists |
| Multi-material | `tool_changes` and `tools_used` from the read, with the per-extruder filament rows gathered from Filament |
| Everything else | every remaining key, as a plain two-column table, **collapsed by default** |

Rules for the cells:

- The label is the key as the slicer wrote it, in a monospace face. Keys are not renamed, humanised or
  translated, because a renamed key can no longer be matched back to the file (FR-79).
- The value is as written. `support_material = 0` reads `0`, not "off"; `fuzzy_skin = none` reads
  `none`. A unit appears only where the key's own name states one, as in `filament used [g]`.
- A key written more than once shows its last value with a marker: `(written 3 times)`.
- A per-extruder list is one cell with the entries separated, plus a row per extruder beneath it when
  the list holds more than one entry. That is where a filament swap is visible as data rather than as
  a claim (FR-81).
- No value is interpreted for the reader. There is no derived "supports: yes/no" on this page: the
  block is the slicer's record and the sections let it be read.
- All sections, **including Everything else**, are collapsed on first view. Several hundred keys
  expanded would push the print history — which stays at the bottom of the page — an unreasonable
  distance down, and each heading carries its own key count, so folding hides nothing that the
  count does not announce. The open state is not stored.

**The four states, never an empty section.**

| `config_state` | What is drawn |
| --- | --- |
| `full` | The sections above, with the count and the read time. |
| `head` | The keys the block carried, and one line: `This file's metadata block carries <config_keys> settings. Slicer settings such as supports and brim are written into a plain gcode file's configuration block, not this one.` The number is the record's own key count, never a fixed one. |
| `none` | No sections. One paragraph: `The settings inside this file have not been read. They sit at the end of the file, and PrusaLink cannot read part of a file, so reading them means downloading all of it — <size> at this printer's measured speed, about <time>.` Both values are computed from the file's own `size_bytes` and the measured 128 KB/s: 691 MiB is `about 90 minutes`, a 320 KiB file is `about 3 seconds` (FR-87). Then: `The module reads them in the background when the deep read is switched on.` When the file is larger than a whole day's budget, that last sentence is replaced by `This file is larger than the deep read's whole daily budget, so it is not read unless the budget is raised.` (FR-83) |
| `failed` | `The settings inside this file could not be read. The reason is in the module's log.` Then the same computed cost line, so a retry is visibly possible. |

### 4.6 The print history grid

- Sits at the bottom of the page, full width, under its own heading `Print history` and a count line
  on the right reading `4 prints` (FR-51).
- Ordered newest first by `started`, always. There is no sort control and no filter on this grid: it is
  one file's record, and reordering it serves nothing.
- Columns, in this order:

| # | Column | Content |
| --- | --- | --- |
| 1 | Started | `YYYY-MM-DD HH:MM`, absolute, in the reader's zone |
| 2 | Ended | `YYYY-MM-DD HH:MM`, or an em dash when the record has no end |
| 3 | Duration | `8h 41m`, or an em dash when the record carries none (a record whose end equals its start has no duration) |
| 4 | Outcome | the word: `finished`, `failed`, `cancelled`, `unknown`. `unknown` is never styled as an error. |
| 5 | Job | the printer's own job number (`device_job_id`), monospace, selectable — the number the printer's own screen shows. The job's UUID (`job_id`) is the record's key and is not drawn; a machine reuses numbers, so the number is a label and the UUID is the identity (data model §4). |

- The grid shows every record the index holds for the file — no cap, no "showing the newest 50"
  line. The measured maximum is a handful of rows per file, and the count line already states the
  total, so a second count line and an unreachable tail would add nothing but a promise (FR-51).
- No history: the grid and its column headers are not drawn at all; in their place, one line: `No
  prints of this file are recorded on this printer.` (FR-52)
- A file's page never shows another file's rows. History rows that matched no file are counted once,
  on the Explorer's count area, as the fixed line of FR-21 — never here.

### 4.7 The Start Print confirmation

One dialog, used by the row action and by the details page. It is modal, it traps focus, `Escape`
cancels, a click outside cancels, and focus lands on **Cancel** rather than on the confirming button.

**How it reads, exactly.** Values in `<angle brackets>` are substituted.

```
Start print?                                              (title)

<display name>                                            (line 1, as stored)
on <printer name> (<printer model>)                       (line 2)
                                                          (blank line)
Estimated <8h 44m>. The printer will start printing       (line 3; the estimate clause is
immediately, using the material loaded in it.              omitted when no estimate exists)

                                              [ Cancel ]  [ Start print ]   (buttons)
```

- Nothing is sent before **Start print** is activated (FR-54). **Cancel** closes the dialog and sends
  nothing.
- The printer's name in line 2 is the name the instance holds for that device, never an address.
- Whether a start is possible is decided by the printer's own guard, never by a word the module
  interprets. When that guard refuses the printer's current state, the confirming button is disabled
  and line 3 is replaced by: `The printer reports <state word>. A print cannot be started until it
  reports a state it can start from.` (FR-56) The dialog states the printer's own word, not a
  paraphrase. `FINISHED` — the reference printer's measured resting state — is accepted and starts
  normally; the dialog never waits for a word such as "idle", because this printer does not report one.

### 4.8 While a print starts, and after it is sent

**When Start print is pressed.**

1. The dialog stays open. Both buttons become disabled, and the confirming button's label changes to
   `Sending…` (FR-57). The dialog cannot be dismissed while the request is in flight; `Escape` and a
   click outside do nothing during those seconds.
2. The module re-reads the printer's state word and its own start-print guard, then sends one print
   command. One confirmation sends at most one command; the re-read happens at the send, not when the
   dialog opened, so a print begun from the printer's own panel in the meantime is seen and refused
   (FR-56).
3. The module reads the printer's state back.

**What the dialog then says.** One of these, with a single **Close** button:

| Outcome | Text |
| --- | --- |
| Command accepted, printer reports a job | `Sent. The printer now reports PRINTING.` — quoting the printer's own state word, and only when the read-back says so (FR-58) |
| Command accepted, state not readable | `Sent. The printer did not report its state, so this page cannot confirm the print started.` |
| Printer refused | `Not sent. The printer did not accept the command.` |
| The file is gone | `Not sent. That file is no longer on the stick, so there is nothing to print.` — after a re-stat of the path (FR-98), never a "the printer refused" message for a stale index |
| The caller may not operate | `Not sent. This account may not start prints on this printer.` |
| Grant missing | `Not sent. The module has no operator grant on this printer yet.` |
| Printer unreachable | `Not sent. The printer is not answering.` |

The technical detail behind any of those lines goes to the module's log, never onto the screen
(§2). No line ever claims the print started on the strength of the module's own request.

A refusal ends that confirmation: there is no automatic retry. The person may open a new one, which
re-reads the printer before it sends again (FR-57).

**After the dialog closes.**

- The details page's identity block gains one status line under the heading: `The printer reports
  PRINTING as of 19:52.` It is a **second call**, `GET /printer-state?printer=<id>&path=<path>` — one device
  read per
  details view, answered at the moment the line is shown and never stored in the index (FR-92). When
  that call fails the line reads `The printer did not answer, so its state is unknown.`
- The Explorer's right pane is unchanged by starting a print. **Last printed** and **Count** move when
  the job settles — the module refreshes the history snapshot on `device.job.settled` (FR-64), so the
  change appears within a refresh rather than at the next daily sweep.
- The Explorer's left pane moves at once: its selection switches to the printer the command went to,
  and within one 2.5 s refresh it shows the file the host reports as printing (FR-106). Until the host
  reports a job, the pane says the print was sent and the printer has not reported it yet.

## 5. What the extension never offers

State plainly, in the README and in the module's description, and keep it true in the code:

> This extension only reads what is on the printer's storage and starts a print. It never offers
> download, delete, rename, move, upload or copy, and it never writes to the printer in any other way.
> There is no control, no route and no keyboard shortcut for any of those actions.

Concretely:

| Never present | Where it would otherwise appear |
| --- | --- |
| Download, save, export, open in a new app | row actions, details page, a file link |
| Delete, rename, move, copy | row actions, details page, a bulk bar |
| Upload, new folder, drag-and-drop | the Explorer's right pane, top row |
| Any other printer command — pause, stop, resume, tune, set temperature, send G-code | details page, the print confirmation |
| A link out to PrusaLink, the host's device page or any external site | both screens |

The only state-changing operations in the whole module are one print start and a printer's enabled
switch (FR-108). Both are routes in §6, both are checked against the caller, and neither writes to a
printer: the print start tells the printer to print, and the switch tells the module what to index.

## 6. What the UI calls

Each control maps to exactly one route of the module. No control calls an address the module does not
own, and no route exists only because the UI does not draw it (FR-71). These ten paths are exactly the
module's registrations (MR-13); the screens themselves are hash routes of the bundle (§1).

| UI element | Route | Method |
| --- | --- | --- |
| Explorer left pane: the printer list, each row's state and index line | `/printers` | GET |
| Explorer left pane: a row's enabled switch | `/printers` with the printer id and its new flag | POST |
| Explorer left pane: the live view, on selection and every 2.5 s | `/live?printer=<id>` | GET |
| Explorer right pane: query, filters, printer filter, sort, page | `/files` | GET |
| Explorer band 1: the tier line's deep-read counters | `/status` | GET |
| Row thumbnails, and the live pane's preview | `/thumbnail?printer=<id>&path=<path>` | GET |
| File details: all fields and the history | `/file?printer=<id>&path=<path>` | GET |
| File details: the live state line | `/printer-state?printer=<id>&path=<path>` | GET |
| Bridges: the five slots, their binding and their four choices | `/bridges` | GET |
| Bridges: one slot's four choices | `/bridges` with the slot and whichever value moved | POST |
| Start Print: the confirmation's send | `/print` with the printer's id, the file's path and the nonce | POST |
| No screen control | `/reindex` — the operator's rebuild trigger, refused without the operate class | POST |
| No screen control | `/openapi.json` — the host serves the fragment for client generators | — |

**The count line is not a `/status` call.** It is drawn from `/files`' own `index` block — the files, the
build state, the last completed read, the generation, the last full pass and the unmatched-history count
arrive with the grid. An earlier draft of this table mapped the count line to `/status`; that mapping is
**superseded** (DSG-30), and the ruling stands. What `#/` does read from `/status` is the tier line's
deep-read counters and nothing else: a head read is a fact only that route counts, `/files` carries no
such field, and asking for it once per grid load keeps the count line's single-answer rule intact
(DSG-35). `/reindex` stays unconsumed: no screen starts a rebuild. Both are still registered, still
checked, and still part of the module's surface for whoever calls them directly (FR-71).

## 7. The decisions this document is built to

Nothing here is open. Each line is a ruling that shapes a layout, recorded in full in
`docs/decisions.md`:

- **The fleet, not one printer** (OQ-2, overruled): every printer the caller can see is listed and
  indexed, one index each; more than one visible adds the printer filter (§3.4) and the second-line
  prefix (§3.6); one printer adds neither. The left pane and its live view are the operator's addition
  (FR-100 to FR-107).
- **The enabled set** (FR-108): every printer is enabled by default, each row carries a switch, and a
  switched-off printer shows why and contributes nothing.
- **Two enrichment switches** (OQ-4, split): the head read is on whenever the address and credentials
  are set; the whole-file read is off until the operator enables it, and the details page states its
  cost in the file's own numbers (§4.5).
- **Disabled, not hidden** (OQ-6): five reasons, always beside the control (§3.9).
- **The first run without the grant** (OQ-7): the grid says so, names the printer and hands over the
  request (§3.10); the manifest says it too, in one sentence.
- **Every key, folded** (OQ-8): all groups collapsed on first view, with the print history still at the
  bottom of the page (§4.5, §4.6).
- **The deep read's order and its ceiling** (OQ-9): history first, then modified descending, and a file
  larger than a whole day's budget is skipped and says so on its own page (§4.5).
- **The preview's two sources** (PMC-02): the module relays it from PrusaLink when that printer has one,
  and the browser asks the host's own device route when it does not — so an operator sees the picture and a
  viewer sees the reason, never a blank failure (§4.2, DSG-22).
- **The printer travels with the path** (DSG-06): `#/details?printer=<id>&path=<path>`, and the three
  parameterised routes take `printer=` beside `path`, because a path alone is ambiguous on a fleet (§1).
- **The count line comes from `/files`** (DSG-30), not `/status`; the tier line's deep-read counters
  are the one thing `/status` answers, and `/reindex` stays unconsumed (§3.4, §6, DSG-35).
- **Five bridges, four choices each** (PMC-03, FR-113 to FR-118): the Bridges screen is a hash route
  of this page (§8), it never shows a password and never offers a field for one, and an address is
  changed in the settings rather than from a screen.
- **A two-printer filter is a comma list** (DSG-21), and the default sort's ties break on folder then path
  (DSG-29) — both stated above so a reload or a shared link reproduces exactly what was on screen (§3.7,
  §3.11).

## 8. Screen 3 — Bridges (the five PrusaLink slots)

The module reads the settings inside files from the printers' own web interfaces, and a farm has more
than one printer. This screen is where the operator sees the five addresses the module holds, which
printer each one talks to, and the four working choices per address. It is a **hash route inside the
page** (`#/bridges`), not a second registration, and it is reachable from the Explorer's header — a
text link reading `Bridges`, not an icon (ui §1).

### 8.1 What it costs, and what it never asks for

- The screen makes **one** request: `GET /bridges`. It never calls a printer, never re-reads a folder and
  never starts a rebuild; the binding it shows is the one the module holds.
- It never shows a password, and it never offers a field that takes one. The credential is an option the
  operator writes in the module's settings; this screen only says `password set` or `no password`.
- It changes four things per bridge and nothing else: **enabled**, **head read**, **whole-file gcode
  read** and the **daily megabyte budget**. An address is changed in the settings, because a settings
  save is a restart and an address is a different kind of decision from a switch.
- It offers no upload, no delete, no rename, and no control over a printer's own storage (FR-45).

### 8.2 Layout, top to bottom

**Band 1 — the heading line.** `PrusaLink bridges` on the left; on the right, one line: `3 of 5 slots
configured · 2 bound`. With one bound it reads `1 bound`.

**Band 2 — the five rows**, one per slot, in slot order, never sorted or filtered. Each row is a
two-line block:

| Part | Content |
| --- | --- |
| The slot's number | `1` … `5`, as a plain number, not a badge |
| The address | the sanitised host, or `no address` in the muted colour |
| The credential | `password set` / `no password`; the username beside it when set |
| The state | `bound to Hermes MK4`, `no printer reports this address`, or the refusal's own sentence |
| The four controls | enabled, head read, full gcode read, daily budget in MiB |
| The hint | on an empty slot only: the suggested address with a **Copy** button beside it |

A refused slot draws its address struck through, the refusal sentence in the row's error line, and its
four controls **disabled with the reason beside them** — a control that cannot be used is shown, not
hidden, because the reason is the useful part (FR-112's rule, applied here).

**Band 3 — the one line under the rows.** `Changed values are kept by this extension and apply at once;
an address is changed in the module's settings.` It is a statement, not a control.

### 8.3 The four controls

- **Enabled** — a switch. Off means this bridge is not read at all: no head read, no whole-file read and
  no preview relay. It is **disabled with its reason** for a slot with no address, and for a refused
  address.
- **Head read** — a switch. On by default, or off if the module's `enrich_from_prusalink` was turned off.
  It is the `.bgcode` head read for the printers this bridge reaches.
- **Full gcode read** — a switch, off unless the module's `enrich_gcode_full_read` was turned on. Beside
  it, in the muted colour: `about 23 hours of the printer's time over a tree this size`. The figure is
  the measured one, never a guess.
- **Daily budget** — a number in MiB, 1 to 10240, defaulting to the module's
  `enrich_gcode_daily_mb`. A value outside the range is clamped on save and the field shows the value
  that was used.

Every change is one `POST /bridges` with the slot and the changed value; the answer replaces the screen's
state, so a refusal (a viewer, an operator without that printer, an empty slot switched on) is drawn
from the module's own words rather than from a guess. Each control takes effect at once — no settings
save, no restart (FR-116, FR-117).

### 8.4 The prepopulate hint

An empty slot shows `suggested: 10.0.0.115` with a **Copy** button. The value is the reported address of
a visible printer that no slot already holds, chosen in printer-name order so the same install offers the
same hint twice. Copying puts it on the clipboard and says `copied` for two seconds; it does **not**
write the option, because the option is the operator's. With no visible printer, or with every visible
address held, the slot draws no hint rather than an invented one (FR-118).

### 8.5 States of the screen

| Situation | What the screen says |
| --- | --- |
| No slot configured | `No PrusaLink address is set, so the settings inside files are not read.` Five empty rows, each with its hint. |
| Every configured slot bound | no banner; the heading line carries the count |
| One slot refused, the rest fine | the refused row carries its sentence; the heading line does not change |
| The caller may not change the module | the four controls are disabled with `this needs the operator permission on this module`; the rows still read |
| The caller may change the module but not a bound printer | that one row's controls are disabled with `this needs the operator permission on that printer` |
| The fleet answer failed | `the printers could not be listed, so no address can be matched` and no row claims a binding |

### 8.6 The Explorer's two new states

The Explorer is unchanged in its layout, and it gains one thing in the count line: the **last full pass**
and whether a **rebuild is being built** (band 1, ui §3.4). Both come from the `/files` index block.

- `1,248 files · last full pass 2 hours ago` — the ordinary completed state.
- `1,248 files · rebuilding · last full pass 2 hours ago` — a generation is being built beside the live
  one. The word `rebuilding` is not a control; the rows, the counts and every filter answer from the live
  index throughout, and nothing on the screen changes when the swap happens except that word going away.
- While the first pass runs the existing line stands: `812 files so far · indexing`. `indexing` is now
  driven by the pass's own rule — every folder it discovered has been read — so it is never left on
  beside a complete count (FR-122).
