# Planning artifact

## Start

Use the user's location or the established project or workspace convention.
Otherwise make a private temporary directory (e.g. `mktemp -d`). Ask where
to keep it only when durability, access or sharing matters. Tell the user
when the copy is temporary. Resume an existing artifact in place; read its
handoff and check what changed before editing. Copy the contents of
[the starter](../assets/artifact/) into a **new** directory once.

Infer language, naming, audience and visual style from the user, project
and organization. Look at the actual product, tokens, controls and logo.
Use permitted local assets. Put project overrides in `assets/brand.css`;
[base.css](../assets/artifact/assets/base.css) supplies a compact neutral
dark theme. Place a logo beside the title in `.identity` if appropriate.
Match the project's spacing, type, control sizes and diagrams across tabs.
`?theme=neutral` skips the brand stylesheet and hides the logo.

## Work in the artifact

1. Set `board.json`'s title and replace the sample article in `index.html`.
   Show a first cut while choices are still open. Lead with the problem,
   what the user would experience and the smallest useful change. Keep
   the phase visible: proposal, agreed, executing or complete. Add
   `data-tracking` to `#phase` when tracking live work to show WIP.
2. Investigate what could change the recommendation. Trace affected callers
   across repositories. Use existing evidence or measure with permission;
   aggregate at the source. Label measurements with source, window and limits.
   Distinguish observations, estimates and simulations. Link precedents with
   one takeaway each. For a requested council, verify findings before use.
3. Show the alternatives and tradeoffs where the reader makes the choice.
   Use a diagram for boundaries or transitions; an input/output example
   for a contract. Add a [prototype](#prototypes) when trying it helps.
   Make the cheap option and the option to stop easy to evaluate.
4. As the design settles, add proposed work, dependencies and questions to
   `board.json`. In the plan, tie stable IDs to execution order, owners,
   proof, rollout and rollback as relevant. Say what remains unknown.
   Record answers and rationale in the plan, clear the matching open need
   and update affected work and prototypes. Revise the same artifact as
   evidence changes. Remove obsolete options and placeholder content.
5. Share the working page or a portable folder. For handoff, add a short
   `handoff.md` with how to open it, the scope and authority granted,
   where to find decisions and proof, source revisions, unsettled items
   and the next safe step. A fresh agent should need no chat history.
   Include local dependencies; exclude credentials, raw logs and unrelated
   material. Zip the folder when requested. Keep it local unless asked to
   publish, commit or host it.

## Board and decisions

Use the [board contract](../scripts/board/main.go) with `epics`, `nodes`
and `edges` arrays. Start with empty arrays. For unfiled work use local IDs
and omit URLs. Example:

```json
{
  "title": "Offline export",
  "epics": [{"id":"cli","title":"Export command"}],
  "nodes": [
    {"id":"C1","ref":"C1","epic":"cli","kind":"issue","state":"needs-you",
     "title":"Existing files","need":{"kind":"decision","since":"2026-12-14T12:00:00Z",
     "question":"What if the destination exists?","options":["Fail","Overwrite"],
     "recommend":"Fail"}},
    {"id":"C2","ref":"C2","epic":"cli","kind":"issue","state":"queued","title":"Write the archive"}
  ],
  "edges": [{"kind":"blocked-by","from":"C1","to":"C2"}]
}
```

Use actual timestamps. A recommendation stays open until answered. Link to
`#board/C2` or `#decisions/C1` (URL-encode the ID). The page collects one
copyable reply; choices in the browser are drafts. After an answer, remove
`need` and set the actual state. Keep settled decisions in the plan.
When execution starts, map local IDs to tracker references before refreshing
from the [issue tree](formats.md#board). Preserve the mapping, plan and
prototypes. Mark snapshots with their revision or time.

## Prototypes

Give each experiment a standalone `proto-<name>.html`. Add a nav link:

```html
<a href="#export" data-src="proto-export.html">Try export</a>
```

Load `assets/base.css` then `assets/theme.js` in its head. Use `.shell` for
the standalone heading. The parent lazy-loads the frame with `embed=1` and
the theme, and resizes it to content. Avoid viewport-height layouts inside
the frame. Put presets in the URL, e.g. `#export?exists=1`; read the query
with `URLSearchParams`. Let people change inputs, see the consequences and
repeat the comparison. Use the same inputs for both designs. Model actual
constraints where known and label simulated output. Keep actions local.

## Show and check

Serve the folder through an available local preview or
`python3 -m http.server 8765 --bind 127.0.0.1 --directory <folder>`.
Open the HTTP URL, not `file://`. No build or installed skill is needed
to read the artifact. Include the command in a portable handoff.

Review the page in a browser at wide and narrow widths. Try direct links,
decisions, copied replies and each prototype. Check spacing, contrast,
control alignment and diagram labels. Render diagrams once their view is
visible (listen for `show` on the article). Use plain prose and cut filler.
Report any checks you could not run.
