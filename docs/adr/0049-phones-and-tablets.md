# 0049. The dashboard on phones, unfolded phones and tablets

- **Status:** Accepted
- **Date:** 2026-12-14

## Context

The dashboard was built for a laptop: both of its shells had a minimum width of 960 px, so a phone
showed the whole page shrunk to a third of its size, a field zoomed the page in when it took focus
and left it zoomed, and everything scrolled sideways. Phones that fold open into a small tablet
(the iPhone Duo: about 466 points wide closed, about 669 × 951 open, 951 × 669 turned) change size
while a page is open, so a layout fixed when the page loads is wrong a moment later.

Someone checking on a deploy, a failed service or an offline server from a phone should get the
same dashboard, readable and usable with a thumb; on an unfolded phone or an iPad mini it should
look like a tablet, not like a stretched phone. The breakpoints and the way each part changes at
them are used by every page, so they are expensive to change later.

## Decision

1. **Three layouts, by width alone**: a phone below 640 px, a tablet from 640 px (an unfolded
   phone, an iPad mini, a phone turned), and the laptop layout from 1024 px, which stays exactly as
   it was. The layout follows the width as it changes, with CSS only: opening, closing or turning
   a device moves nothing sideways and needs no reload.
2. **Nothing zooms and nothing scrolls sideways.** The viewport is the device's width at scale 1;
   on a touch screen every field's text is at least 16 px, which is what keeps Safari from zooming
   in on focus (pinch zoom stays, for those who need it). The app fills the dynamic viewport
   (`100dvh`), so the browser's bars coming and going do not cut it off, and the root clips
   anything wider than the screen.
3. **On a phone**: page margins of 16 px; the top bar keeps the workspace, search (as an icon),
   status (as its dot) and the account; inside a project the rail becomes a tab bar at the bottom
   and the inspector takes the whole screen; settings, project settings and the first-run steps
   show their sections as one row that scrolls sideways; tables keep their first and last columns
   and say the rest in a line under the name; a setting's control goes under its description;
   dialogs sit near the top, as wide as the screen, so the keyboard does not cover the field.
4. **On a tablet**: the laptop's structure with less room: the project keeps its rail, the
   inspector opens over the canvas with a margin, settings keep their side list from 768 px.
5. **Touch has no hover.** What a row reveals on hover (a remove button, a chevron) is shown on a
   touch screen, and keyboard hints (⌘K, Esc, /) are not shown there.
6. **The canvas follows the screen**: when it changes shape by a fifth or turns, the project is
   fitted to it again, unless an inspector is open.

## Consequences

- Every new screen is checked at 375, 669 and 951 px as well as on a laptop, in both themes; a
  fixed width wider than a phone needs a phone alternative.
- The project canvas works on a phone (pan and pinch), but arranging cards by dragging is a
  laptop task; the inspector, logs and settings are the phone's main use.
- The fit padding of the canvas is a percentage (the canvas library reads a bare number as
  pixels since its version 13), which also gives the laptop canvas its margin back.
