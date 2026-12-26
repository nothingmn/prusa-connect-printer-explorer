# UI specification — the two screens

Two screens, and nothing else: the **Files** screen (a results grid) and the **File details**
screen. Both live in the module's own UI bundle, which the host serves; neither leaves the module's
page. Requirement IDs refer to `docs/product-requirements.md`, and field names refer to
`docs/data-model.md`.

Written to be built from without asking a question: every control, every label, every state and every
order is stated. Where a value's formatting could be guessed, it is given.

## 1. Screens and routes

| Screen | Route (relative to the module's mount) | Opened by |
| --- | --- | --- |
| Files | `/` (the module page's default screen) | The module's entry in the host's navigation |
| File details | `/details?path=<the file's path, URL-encoded>` | **View Details** on a row, or a direct link |

Both are routes of the module's UI bundle, and both read their state from the URL, so a reload, a
shared link and the browser's back button all land on the same screen with the same content. Neither
screen navigates outside the module's page, and neither opens the host's own device pages or a
PrusaLink page.

## 2. Conventions that apply to both screens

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

## 3. Screen 1 — Files (the results grid)

### 3.1 Layout, top to bottom, in this order

```
┌──────────────────────────────────────────────────────────────────────────────────────────┐
│  ┌────────────────────────────────┐                                                       │
│  │ Search files…                  │          1,248 files · index built 2 minutes ago       │  1
│  └────────────────────────────────┘                                                       │
├──────┬──────────────────────────┬──────────────┬──────────────┬──────────────┬────────┬────┤
│      │ Filename             ▲   │ Material  ↕  │ Modified  ↕  │ Last printed │ Durat… │ …  │  2
│      │                          │ [Any        ▾│ [Any       ▾]│ [Any       ▾]│ [Any  ▾│    │  3
├──────┼──────────────────────────┼──────────────┼──────────────┼──────────────┼────────┼────┤
│  ▭   │ skull-bowl_0.4n_0.2mm…   │ PLA          │ 2026-11-02   │ 3 days ago   │ 8h 44m │  4 │  4
│      │ /RICH/SKULL              │              │              │              │        │    │
├──────┼──────────────────────────┼──────────────┼──────────────┼──────────────┼────────┼────┤
│  ▭   │ fence-post_0.4n_0.2mm…   │ PETG         │ 2026-10-18   │ never        │ 2h 10m │  0 │  5
│      │ /RICH/FENCE              │              │              │              │        │    │
│  ⋮   │                          │              │              │              │        │    │
├──────┴──────────────────────────┴──────────────┴──────────────┴──────────────┴────────┴────┤
│                                                              ‹  1  2  3  …  12  13  ›        │  6
└──────────────────────────────────────────────────────────────────────────────────────────┘
```

| Band | What it is | Requirement |
| --- | --- | --- |
| 1 | The top row: the search input on the left, the total count line on the right. Nothing else sits in this row. | FR-9, FR-65 |
| 2 | The header row: one header per column, each filterable and sortable column carrying its sort control in the header itself. | FR-22, FR-31 |
| 3 | The filter row: one filter control per filterable column, sitting directly under that column's header. | FR-15 |
| 4–5 | The data rows: 25 per page, one line each for the row plus a second line inside the filename cell. | FR-27, FR-33 |
| 6 | The paging control, at the bottom right. | FR-28 |

Nothing else is on the screen: no toolbar, no bulk-selection bar, no column chooser, no export, no
"upload" or "new folder" control, no breadcrumb. The three bands and the two controls specified here
are the whole surface.

### 3.2 Band 1 — the top row

**Search input** (left, 320–420 px wide, grows to fill spare width up to 420):

- Placeholder: `Search files…`. Label for assistive technology: "Search files by name".
- Empty by default. Focused on first load when the URL carries no query (FR-9).
- A clear control (a cross) appears inside the field whenever it holds text; activating it empties the
  field and restores the unfiltered list.
- Typing updates the grid after 250 ms of no keystroke and writes `q` into the URL (FR-13).
- `Enter` applies immediately. `Escape` clears the field.
- Matching is case-insensitive; `*` and `?` are wildcards (FR-10, FR-11).

**Count line** (right, one line, right-aligned, never wraps):

| Situation | Text |
| --- | --- |
| No query, no filters | `1,248 files` |
| Query and/or filters active, index complete | `37 of 1,248 files` |
| Index building | `812 files so far · indexing 214 of 341 folders` |
| Index complete, last build older than an hour | `1,248 files · index updated 3 hours ago` |
| Index complete, built within the hour | `1,248 files · index built 2 minutes ago` |
| Printer not answering, showing the last index | `1,248 files · last read 2 hours ago · the printer is not answering` |
| No printer the caller can see | `no printer available` |

The number is the count of files matching the current query and filters, over the whole index, not
the page (FR-21, FR-69). The line is plain text; it is not a link.

### 3.3 Bands 2 and 3 — headers, sort controls, filter controls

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
- Every active filter is written into the URL (`material=a,b&modified=30d&last=printed&duration=2-6h&count=2plus`),
  so a reload restores it.
- Filters combine with AND. Each returns to `Any` on its own.

### 3.4 The columns, in order

Exactly eight, in this order, with these widths at a 1,248 px viewport (FR-31, FR-40).

| # | Column | Width | Alignment | Cell content |
| --- | --- | --- | --- | --- |
| 1 | icon | 64 px | centre | The thumbnail fitted into a 48×32 box with its aspect ratio preserved, or a neutral placeholder glyph in the same box. Never larger, never stretched. |
| 2 | filename | remainder, minimum 260 px | left | Line 1: the display name, single line, middle-truncated. Line 2: the folder path in a lighter weight, single line, middle-truncated. Both carry the full text in the title attribute. |
| 3 | material | 110 px | left | The material, or an em dash. |
| 4 | modified | 120 px | left | `YYYY-MM-DD`, title carries `YYYY-MM-DD HH:MM` in the reader's zone. |
| 5 | last printed | 140 px | left | A relative time with the absolute in the title, or the word `never`. |
| 6 | duration | 110 px | right | The estimated duration from the file name. When the name carries none, the last actual duration followed by the word `printed`. When neither exists, an em dash. |
| 7 | count | 80 px | right | An integer, `0` when never printed. |
| 8 | actions | 190 px | right | Exactly two controls: **Start Print** (button) and **View Details** (link). |

Row height is fixed at 56 px so the paging control does not move as rows change. Below 1,100 px the
grid scrolls horizontally; cells never wrap and rows never grow to two lines of their own.

### 3.5 Sort controls and sort keys

The sort control is the header cell itself, a button carrying the column name and a direction marker:

| State | Marker | Accessible state |
| --- | --- | --- |
| This column is the sort key, ascending | `▲` | `aria-sort="ascending"` |
| This column is the sort key, descending | `▼` | `aria-sort="descending"` |
| Not the sort key | a faint `↕` | `aria-sort="none"` |

- One sort key at a time (FR-23). Activating a header that is not the key sorts that column ascending.
  Activating the current key toggles ascending to descending and back.
- **Default sort:** filename ascending, case-insensitive on the display name, ties broken by folder
  path and then by path (FR-24). The default is not written into the URL, so a bare URL always means
  the default.
- Sort is applied to the filtered set before paging, and changing it returns to page 1 (FR-26).

| Column | Sort key | Files with no value |
| --- | --- | --- |
| filename | `display_name`, case-folded, then `folder`, then `path` | never absent |
| material | `material`, case-folded, alphabetical | sort last in both directions |
| modified | `modified` as an instant | never absent |
| last printed | `last_printed_at` as an instant | `never` sorts last in both directions |
| duration | `estimated_seconds`, falling back to `last_duration_seconds` | sort last in both directions |
| count | `times_printed` | never absent (`0` is a value) |

### 3.6 Band 6 — paging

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

### 3.7 The actions column

Exactly two controls per row, and nothing else in the row is interactive except **View Details**
(FR-41):

| Control | Form | Behaviour |
| --- | --- | --- |
| **Start Print** | Button, primary weight | Opens the confirmation of §4.7 for that row's file. Sends nothing until confirmed. Shown disabled, with the reason in its title and a plain line beside it, when the caller may not operate the printer, the grant is missing, or the printer is not connected (FR-44, OQ-6). |
| **View Details** | Link | Navigates to `/details?path=<that file's path>`. Keyboard reachable, opens in the same tab on a plain click, and can be opened in a new tab from the keyboard or a middle click (FR-42). |

The row itself is not clickable. There is no overflow menu, no context menu, no selection checkbox
and no other action hidden behind a control (FR-45).

### 3.8 States

Every state below is a full-area state of the grid region; the top row keeps its search input, disabled
where the state makes searching meaningless.

| State | When | What is drawn |
| --- | --- | --- |
| **Loading (first)** | The first page request has not answered | 25 placeholder rows at the fixed row height, the count line reading `…`. No spinner over the grid, so nothing jumps when the data arrives. |
| **Building, nothing indexed yet** | The index is on its first pass and has no completed folder | A centred block: `Indexing the printer's files` followed by `214 of 341 folders read, 812 files so far` and a progress bar. Search disabled with the reason "the index is still being built". |
| **Building, partly indexed** | The index has rows and is still on its first pass | The grid, drawn from what is indexed, with the count line in its building form (§3.2) and a one-line note above the grid: `Still indexing — some folders are not listed yet.` (FR-66) |
| **Empty storage** | The index completed and the printer has no files | `This printer's storage has no files.` and `Files copied to the stick appear here after the next refresh.` |
| **No match** | A query or a filter matches nothing | `No file matches these filters.` when filters caused it, `No file matches “<query>”.` when the query did, and one control: **Clear search and filters**, which empties the query and every filter and returns to page 1 (FR-14). |
| **Grant missing** | The printer is visible but the module may not read its folders | `The module cannot read this printer's folders yet.` then `An administrator must grant this module the operator role on the printer.` and a code block holding the paste-ready request (FR-74), with a copy control. The search input stays enabled; the grid is not drawn. |
| **No printer visible** | The caller cannot see the configured printer | `This module has no printer you can see.` No printer name, no device id, no hint that one exists — this is the same answer as for a printer that does not exist (FR-68). |
| **Printer not answering** | The last read failed | The grid from the last completed index, the count line naming the age of the last read (§3.2), and a one-line note: `The printer is not answering. Showing the files from the last read.` No retry control in the UI: the module retries on its own schedule (FR-64). |
| **Load error** | The page's request failed for any other reason | `The list could not be loaded.` and **Try again**, which repeats the request. The plain reason is in the module's log, not on screen. |

### 3.9 URL state and navigation

| Parameter | Meaning | Example |
| --- | --- | --- |
| `q` | the search text | `q=skull` |
| `material` | comma-separated materials, or `none` for "not in file name" | `material=PLA,PETG` |
| `modified` | `7d`, `30d`, `12m`, `older` | `modified=30d` |
| `last` | `never`, `printed`, `7d`, `30d`, `12m` | `last=printed` |
| `duration` | `none`, `lt30`, `30to120`, `120to360`, `gt360` | `duration=120to360` |
| `count` | `never`, `once`, `2plus` | `count=2plus` |
| `sort` | a column key: `name`, `material`, `modified`, `last`, `duration`, `count` | `sort=last` |
| `dir` | `asc` or `desc` | `dir=desc` |
| `page` | a page number, 1-based | `page=3` |

Absent parameters mean their defaults, so `/` is the default view. Browser back and forward move
between states of this screen; returning from the details page restores the query, filters, sort and
page exactly (FR-50).

## 4. Screen 2 — File details

### 4.1 Layout, top to bottom, in this order

```
┌──────────────────────────────────────────────────────────────────────────────────────┐
│  ‹ Back to files                                                                      │  1
├──────────────────────────────────────────────────────────────────────────────────────┤
│  ┌──────────────────────┐   skull-bowl_0.4n_0.2mm_PLA_MK4IS_8h44m.gcode             │  2
│  │                      │   /RICH/SKULL                                                │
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
- The image is fetched from the host's device thumbnail route as the signed-in person; the module
  never proxies it and never stores it (data model §6).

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
| Folder | `folder` | as stored; a file at the storage root reads `/` |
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
| Times printed | `times_printed` | `4`, or `0` with the note `never printed on this printer` |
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
- All sections except **Everything else** are expanded on first view. The open state is not stored.

**The four states, never an empty section.**

| `config_state` | What is drawn |
| --- | --- |
| `full` | The sections above, with the count and the read time. |
| `head` | The keys the block carried, and one line: `This file's metadata block carries 9 settings. Slicer settings such as supports and brim are written into a plain gcode file's configuration block, not this one.` |
| `none` | No sections. One paragraph: `The settings inside this file have not been read. They sit at the end of the file, and PrusaLink cannot read part of a file, so reading them means downloading all of it — about 49 MB at this printer's speed, roughly 6 minutes.` Then: `The module reads them in the background when the deep read is switched on.` (FR-87) |
| `failed` | `The settings inside this file could not be read. The reason is in the module's log.` Then the same cost line, so a retry is visibly possible. |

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
| 5 | Job | the job id, monospace, selectable |

- The grid shows every record for the file up to 50 rows. Above that it shows the newest 50 and the
  count line reads `showing the newest 50 of 87` — the older rows are not reachable from this page,
  and the line says so rather than implying the list is complete.
- No history: the grid and its column headers are not drawn at all; in their place, one line: `No
  prints of this file are recorded on this printer.` (FR-52)
- History rows that could not be matched to any file are counted on the *Files* screen's count line
  only when the operator asks for them; a single file's page never shows another file's rows.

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
- When the printer's state is not idle, the confirming button is disabled and line 3 is replaced by:
  `The printer reports <state word>. A print cannot be started until the printer is idle.`
  (FR-56) The dialog states the printer's own word, not a paraphrase.

### 4.8 While a print starts, and after it is sent

**When Start print is pressed.**

1. The dialog stays open. Both buttons become disabled, and the confirming button's label changes to
   `Sending…` (FR-57). The dialog cannot be dismissed while the request is in flight; `Escape` and a
   click outside do nothing during those seconds.
2. The module re-reads the printer's job state, then sends one print command. One confirmation sends
   at most one command.
3. The module reads the printer's state back.

**What the dialog then says.** One of these, with a single **Close** button:

| Outcome | Text |
| --- | --- |
| Command accepted, printer reports a job | `Sent. The printer now reports PRINTING.` — quoting the printer's own state word, and only when the read-back says so (FR-58) |
| Command accepted, state not readable | `Sent. The printer did not report its state, so this page cannot confirm the print started.` |
| Printer refused | `Not sent. The printer did not accept the command.` |
| The caller may not operate | `Not sent. This account may not start prints on this printer.` |
| Grant missing | `Not sent. The module has no operator grant on this printer yet.` |
| Printer unreachable | `Not sent. The printer is not answering.` |

The technical detail behind any of those lines goes to the module's log, never onto the screen
(§2). No line ever claims the print started on the strength of the module's own request.

**After the dialog closes.**

- The details page's identity block gains one status line under the heading: `The printer reports
  PRINTING as of 19:52.` It is read from the printer at the moment it is shown and it is not stored in
  the index.
- The Files screen is unchanged by starting a print. **Last printed** and **Count** move only when the
  job settles and the history refresh reaches the index, because until then there is nothing truthful
  to show (data model §5).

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
| Upload, new folder, drag-and-drop | the Files screen's top row |
| Any other printer command — pause, stop, resume, tune, set temperature, send G-code | details page, the print confirmation |
| A link out to PrusaLink, the host's device page or any external site | both screens |

The only state-changing operation in the whole module is one print start, and it is the route in §6
that the confirmation calls.

## 6. What the UI calls

Each control maps to exactly one route of the module. No control calls an address the module does not
own, and no route exists only because the UI does not draw it (FR-71).

| UI element | Route | Method |
| --- | --- | --- |
| Files screen: query, filters, sort, page | `/files` | GET |
| Files screen: the row thumbnails | the host's device thumbnail route, called as the signed-in person | GET |
| File details: all fields and the history | `/file?path=<path>` | GET |
| Details block: the printer's state word | `/file?path=<path>` (same answer) | GET |
| Start Print: the confirmation's send | `/print` with the file's path | POST |
| No control | `/openapi.json` | — (the host serves the fragment for client generators) |

## 7. Open items carried from the requirements

These change the layout when they are decided, so they are listed here rather than left implicit:
OQ-1 (the search box's scope), OQ-6 (a disabled action versus a hidden one — this document draws it
disabled, with its reason), OQ-7 (the first-run state when the grant is missing), OQ-8 (the grouping of
the slicer configuration — this document draws every key, in the sections of §4.5, with the remainder
collapsed) and OQ-9 (which files the deep read takes first). Everything else in this document is
settled and can be built.
