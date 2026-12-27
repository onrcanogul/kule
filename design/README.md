# design

| File | What |
|---|---|
| `main-window.png` | Main window, 1360×1020, 1:1 pixels |
| `menu-bar.png` | Menu bar window, 380×540, 1:1 pixels |
| `source/main-window.dc.html` | Design source of the main window |
| `source/menu-bar.dc.html` | Design source of the menu bar window |

The pictures and sources show the first design, drawn with Turkish labels and a larger type size (see K-35 in `docs/07-decisions.md`).

## About the source files

The `.dc.html` files were taken from Claude's design canvas. They do not open on their own in a browser (they depend on the canvas runtime); they are here **to be read**:

- Every size, color and spacing value is written inline as `style="..."`. If you are not sure about a value, look here.
- The `<script type="text/x-dc">` block at the end of the file holds the sample data and the mapping from status to color and shape.
- `{{ ... }}` expressions are data bindings; `<sc-for>` is a loop and `<sc-if>` is a condition. Translate these to React, do not carry the syntax over.

The sample data (the shop-api project, 4 phases, 9 tasks) is also the source of `testdata/snapshot.json`; task 0b converts it to the `PlanSnapshot` type.

## In the design but not decided yet

- The plan bar controls in the screenshot (counter, switch, pause) work in the design, but their real behavior depends on the scheduler rules in `docs/04`.
- There is no design for the screen that the "edit plan" button opens.
- There is no design for the first-time setup screen (connecting the hooks); the "Edge cases" table in `docs/06` describes the interim solution.
