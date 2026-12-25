# Prose

Keep the author's voice. Every cut keeps its fact; every rewrite names
something the reader can do, check, or look up.

- **Copied config:** replace prose tables of options, defaults, inventories,
  or commands with a link to the owning file and its key or symbol. Read the
  source first; if you can't, flag the suspected copy. Keep rationale,
  constraints, recovery a person must do, and examples the source can't hold.
- **Vague attribution:** "studies show", "experts agree", and similar unnamed
  authority. Name the source only if the materials do; if the claim is the
  author's own, say so; otherwise flag it. Keep uncertainty the evidence
  supports.
- **Puffery:** cut promotional words, AI vocabulary, intensifiers, and filler
  (seamless, robust, crucial, pivotal, transformative, delve, underscore,
  testament, incredibly, "it is important to note", "In conclusion") without
  rephrasing them into new filler. Where the materials give a number, the
  number replaces the praise. Cut volume counts (commits, PRs, lines); link
  the source of each outcome number.
- **Feeling over mechanism:** "SQL you can read" or "types that follow your
  schema" names a feeling. Name the mechanism instead: "`.toSQL()` returns
  the exact query string", "a column rename fails the build". Fluff test: a
  sentence or paragraph that could be pasted unchanged into another project's
  docs or someone else's article on the same topic gets cut, or replaced with
  something specific the author supplies: a measurement, an anecdote, a
  counterargument, a change of mind. Don't invent one.
- **Stand-in words:** write the real symbol, file, flag, or command. Plain
  verbs (use, help, is, has) replace leverage, facilitate, serves as,
  boasts.
- **Mannered prose:** metaphor nouns (substrate, wedge, vector, primitive as
  a noun, north star, flywheel, ratchet, endgame, load-bearing, connective
  tissue), personified code ("the
  plan holds it"), figurative verbs ("rides along"), and aphorisms become the
  literal phrase. A named pattern the doc defines on first use stays.
- **Template shapes:** ideas forced into threes; trailing "-ing" clauses
  that claim significance (", ensuring reliability"); false ranges ("from
  startups to enterprises"); a bold inline header the line repeats
  ("**Speed:** Speed improved"). State the point once, in its natural shape.
  A contrast becomes its positive half: "not just X", "Y, not X", "do Y, not
  X", "Y instead of X", "it isn't X; it's Y" become plain Y. A boundary
  nobody asked about ("this does A; B goes there") becomes what this does.
  Instructions for agents or people keep each stop, limit and named wrong
  choice.
- **One name per thing:** when a text calls one thing the worker, the daemon and
  the runner, pick one term, the real file or command name if it has one, and
  repeat it. A list of synonyms becomes that one name.
- **Hedges:** "could potentially possibly" becomes the single hedge the
  evidence supports. Cut a hedge that only signals unease about a claim; keep
  one where the writer is genuinely unsure. Don't strip every "I think", or
  the text reads as if nobody wrote it.
- **Fake reasoning:** between two adjacent short sentences, try "because",
  "although", or "so". If no connective fits without inventing the
  relationship, there is no argument there; fix or cut it. "The benchmark is
  saturated. The model still fails in production." becomes "Although the
  benchmark is saturated, the model still fails in production."
- **Chat residue:** "Great question", "Certainly!", "I hope this helps",
  "Let me know if", and decorative emoji go.
- **Over-compression:** arrows, symbol-speak, undefined abbreviations, and
  sentences missing their articles or verbs. "Bad date → exit 2, no write"
  becomes "The parser rejects a bad date, exits with code 2, and writes
  nothing."
- **Two readings:** untangle noun stacks ("the proto import budget check
  script" becomes "the script that checks the proto-import budget"); point
  "this" and "which" at one noun; keep "only" and "not"
  beside the word they change; name the actor a passive hides; replace "a/b"
  and "(s)" with words.
- **Structure:** keep heading case, useful headings, lists, and emphasis.
  Em dashes, colons, and short sentences are fine; cut punctuation only where
  it's repeated scaffolding.
- Add no jokes, opinions, or forced variety.
- As an optional final check, an AI-text detector such as Pangram can flag
  passages that still read as generated.
