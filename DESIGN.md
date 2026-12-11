---
name: Todo API review artifacts
description: A schematic metro map for reviewing the backlog: milestones are coloured lines, slices are stations, dependencies are interchanges.
colors:
  ink: "#1a1a1a"
  ground: "#ffffff"
  ink-muted: "#555555"
  ink-faint: "#666666"
  rule: "#e3e3e3"
  hairline: "#ececec"
  m1-core-green: "#0a7a3d"
  m2-collaboration-amber: "#e0a100"
  m3-media-blue: "#1d4ed8"
  m4-recurring-magenta: "#c2185b"
  m1-tint: "#eef6f1"
  m2-tint: "#fdf5dc"
  m3-tint: "#eaf0fd"
  m4-tint: "#fbebf1"
typography:
  title:
    fontFamily: "Helvetica Neue, Helvetica, Arial, Segoe UI, system-ui, sans-serif"
    fontSize: "20px"
    fontWeight: 700
    letterSpacing: "-0.01em"
  panel-title:
    fontFamily: "Helvetica Neue, Helvetica, Arial, Segoe UI, system-ui, sans-serif"
    fontSize: "24px"
    fontWeight: 700
    lineHeight: 1.15
    letterSpacing: "-0.015em"
  body:
    fontFamily: "Helvetica Neue, Helvetica, Arial, Segoe UI, system-ui, sans-serif"
    fontSize: "14px"
    fontWeight: 400
    lineHeight: 1.4
  label:
    fontFamily: "Helvetica Neue, Helvetica, Arial, Segoe UI, system-ui, sans-serif"
    fontSize: "12.5px"
    fontWeight: 700
    fontFeature: "tnum"
rounded:
  sm: "4px"
  pill: "99px"
spacing:
  xs: "8px"
  sm: "12px"
  md: "16px"
  lg: "24px"
components:
  station-code-badge:
    backgroundColor: "{colors.m1-core-green}"
    textColor: "{colors.ground}"
    typography: "{typography.label}"
    rounded: "{rounded.sm}"
    height: "32px"
    padding: "0 10px"
  button-primary:
    backgroundColor: "{colors.ink}"
    textColor: "{colors.ground}"
    rounded: "{rounded.sm}"
    height: "34px"
    padding: "0 14px"
  button-ghost:
    backgroundColor: "{colors.ground}"
    textColor: "{colors.ink}"
    rounded: "{rounded.sm}"
    height: "34px"
    padding: "0 14px"
  field:
    backgroundColor: "{colors.ground}"
    textColor: "{colors.ink}"
    rounded: "{rounded.sm}"
    height: "34px"
    padding: "0 10px"
  meta-pill:
    backgroundColor: "{colors.ground}"
    textColor: "{colors.ink}"
    rounded: "{rounded.pill}"
    padding: "3px 10px"
---

# Design System: Todo API review artifacts

## Overview

**Creative North Star: "The Line Diagram"**

A transit map for a plan. White ground, ink type, and four saturated line colours, one per milestone. Order and dependencies read first; every detail waits behind a click. The page is a working review tool, not a poster: standard selects, a search field, a segmented view switch, a sortable table and a side panel, with the map as its one distinctive move.

It is dense and precise, built for engineers who know what they are looking at. There is no decoration beyond the lines themselves: no shadows, no gradients, no illustration.

**Key Characteristics:**
- White ground, ink #1a1a1a, colour reserved for milestones.
- Lines are 8px rounded strokes; stations are small white dots with a coloured ring.
- 2px ink rules divide the shell; 1px grey rules divide content.
- Transit-signage sans in bold for codes, regular for names.
- Operate mode: controls are plain web controls.

## Colors

One neutral ink, one white ground, four line colours. Colour means a milestone and nothing else.

### Primary
- **M1 Core Green** (#0a7a3d): the main trunk line; also the S-code badge for M1 slices.
- **M2 Collaboration Amber** (#e0a100): the M2 line. Too light for text; badges on amber use ink text.
- **M3 Media Blue** (#1d4ed8): the M3 line.
- **M4 Recurring Magenta** (#c2185b): the M4 line.

### Neutral
- **Signage Ink** (#1a1a1a): text, 2px shell rules, selected state fills, dependency arcs, the critical path.
- **Ground White** (#ffffff): the page and every surface.
- **Muted Ink** (#555555): secondary text, story descriptions, station names.
- **Faint Ink** (#666666): placeholders and numbers in tables; the lightest text allowed (5.7:1).
- **Rule Grey** (#e3e3e3) and **Hairline** (#ececec): content dividers.
- **Line Tints** (#eef6f1, #fdf5dc, #eaf0fd, #fbebf1): quiet fills for milestone pills and chips, always paired with a 1.5px ring in the line colour.

### Named Rules
**The Line Colour Rule.** Green, amber, blue and magenta mean M1 to M4 and never anything else. State is carried by ink, not by a fifth colour.

**The Ink Selection Rule.** The selected thing is filled ink with white text, on the map label and in the table row alike.

## Typography

**Display and Body Font:** Helvetica Neue, falling back to Helvetica, Arial, Segoe UI and the system sans. Nothing is fetched; the file works offline.

**Character:** signage. Bold codes, plain names, tight tracking on titles, tabular numerals wherever codes or counts line up.

### Hierarchy
- **Panel title** (700, 24px, 1.15): the selected slice's name.
- **Title** (700, 20px, -0.01em): the page title in the top bar.
- **Body** (400, 14px, 1.4): story text, table rows, panel copy.
- **Label** (700, 12.5px to 13.5px, tabular figures): station codes, section headings in the panel, pills.
- **Station name** (400, 12.5px, muted ink): wrapped to two lines at 15 characters.

## Layout

A fixed shell: 2px-ruled top bar (title, milestone and lane filters, search, critical path toggle, view switch), a legend strip, then the work area. The work area is the map or table on the left and a 360px side panel on the right, divided by a 2px ink rule. The map scales to the viewport height so all 35 stations are visible at once at 1440 by 900.

Spacing steps: 8, 12, 16, 24px. Panel padding 20px by 24px.

Below 900px the panel becomes a bottom sheet (62vh) with a Close button, the controls stack, and the table is the default view with a shortened milestone pill (M1) and only code and title columns plus milestone.

## Elevation & Depth

Flat. There are no shadows. Depth comes from 2px ink rules, white plates, and the selected state inverting to ink. Arcs sit above lines and under labels; labels carry a white halo so they stay readable where arcs cross.

### Named Rules
**The Flat Rule.** Nothing floats. A new surface gets a rule, not a shadow.

## Shapes

Rounded rectangles at 4px for controls, badges and the empty-state card. Pills (99px) only for meta tags and milestone chips. Lines are 8px strokes with round joins and caps and 45-degree bends. Stations are circles: 8px radius for ordinary stops, 12px with an ink ring for interchanges.

## Components

### Buttons
- **Primary:** ink fill, white text, 4px radius, 34px high, 14px side padding.
- **Ghost:** white fill, 1.5px ink border, ink text; hover tints to #ececec.
- **Toggle and view switch:** pressed state is an ink fill with white text.
- **Focus:** a 3px ink outline offset by 2px, on every control and on map stations.

### Station
A white dot ringed in its milestone colour; an ink ring marks an interchange. The label is the bold code over a muted name. Selected: ink plate behind white text and a dashed halo. Dimmed by a filter: 22% opacity.

### Fields
34px high, 1.5px grey border (#8a8a8a) turning ink on hover, 4px radius, custom caret on selects.

### Table
Sticky header with a 2px ink bottom rule, sortable column buttons with a triangle for direction, hairline row dividers, selected row inverted to ink.

### Side panel
A milestone-coloured strip, the code badge, title, pills, then ruled sections: Stories, Depends on, Unblocks, Pipeline. The pipeline is five circles in a list, each marked "Not started".

### Dependency arcs (signature)
Selecting a slice draws its incoming and outgoing links as ink arcs with arrowheads, animated in over 0.7s with an exponential ease-out. The critical path is a dashed ink arc chain, toggled from the top bar. Reduced motion shows the arcs without the animation.

## Do's and Don'ts

### Do:
- **Do** keep colour for milestones only; show state with ink fills.
- **Do** use tabular numerals for codes and counts.
- **Do** keep text at 4.5:1 or better on white; use ink or muted ink, never the amber for text.
- **Do** let the map fit the viewport; add detail through the side panel.
- **Do** keep the file self-contained: inline CSS and JS, system fonts, no requests.

### Don't:
- **Don't** add shadows, gradients or decorative illustration.
- **Don't** turn the map into a board of equal cards.
- **Don't** introduce a fifth line colour for status.
- **Don't** use coloured side borders on rows or callouts.
