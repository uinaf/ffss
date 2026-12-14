# Planning with artifacts

## Find the decision

Start with what the user wants to understand, try or settle. Inspect the
current behavior and the people or systems that depend on it. Find the
uncertainty most likely to change the plan. Show a first cut early enough
for the user to change direction.

Resume an existing artifact in place. Otherwise infer where it belongs
from the project, organization and user preferences. Use a private
temporary directory when no convention applies. Tell the user where it
lives and whether it will expire. Ask when the choice affects who can
see it or how long it must survive.

## Design for this project

Choose the form around the decision. A caller comparing API contracts
might need two requests and their consequences side by side. Someone
choosing a recovery policy might learn more by interrupting a running
simulation. Treat references as examples of what worked in their context.
Choose the layout, navigation, tools and files for this task.

Use the project's design guidance and inspect a real adjacent surface.
Borrow its language, typography, controls and interaction conventions.
When available, use `design-taste` for visual direction and critique.

Without a house style, aim for a clean, native-feeling desktop tool in
the style of Linear, Cursor and OpenCode. Start with near-black and gray
surfaces, small system type and restrained contrast. Give reading and
comparison tasks the space they need.

- Linear: make the important text easiest to scan. Align metadata, use
  quiet status marks and group related rows with spacing or fine dividers.
- OpenCode: keep controls compact and familiar. Align labels and actions
  so focus, hover and selection never shift the content.
- Cursor: respond immediately to input. Update results in place and
  preserve the user's position and selections as they compare options.

Use platform controls, shortcuts and visible keyboard focus. Add a view
only when it makes a task easier. Check the primary interaction with the
keyboard and pointer before showing it.

## Iterate together

- Put the evidence beside the choice it informs. Trace relevant callers,
  measure where possible and link sources. Distinguish observed behavior,
  estimates and simulated outcomes. Explain what could make the smallest
  change sufficient.
- Prototype the uncertain part when trying it would settle a question.
  Compare alternatives on the same realistic input. Let the user change
  the conditions that matter and see the consequences.
- Show the working artifact locally. Try the main task yourself, including
  a consequential failure or edge case. Inspect visual work at the intended
  size and a narrow width. Check whether a newcomer can find the choice
  and a returning user can find what changed.
- Revise the same artifact as answers and evidence arrive. Keep open
  choices distinct from recommendations and settled decisions. Preserve
  the reason for each consequential choice. Drop obsolete proposals.

## Make it portable

As the plan takes shape, connect decisions to the work they imply, its
order, dependencies and how to verify the outcome. Keep tracking within
the artifact where it helps the user. Once work is filed, reflect the
[tracker](formats.md#board) rather than maintaining a second backlog.

Check the handoff from a fresh reader's perspective. Can they open it,
understand the goal and constraints, reproduce the key example, tell what
is agreed or still uncertain, and identify the next authorized step
without the chat? Include only the dependencies and instructions they
need. Keep credentials and private source data out. Package it on request.
Publish, commit or deploy the artifact only when asked.
