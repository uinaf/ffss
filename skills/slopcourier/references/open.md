# Open

1. **Gates.** The repo's required checks pass on this revision. Commit no
   media the project does not own, such as other people's avatars: a pushed
   commit stays fetchable by SHA.
2. **Branch.** One task branch. Update the existing PR when one exists. Open
   ready for review unless asked for a draft.
3. **Title.** One user-visible outcome, 72 characters at most including any
   prefix. Follow explicit repository requirements, then the user's title
   convention. Check the issue or ticket the change addresses for its ID.
   Use recent merged titles only as a fallback.
4. **Body.** Write to `body.md`. Use the repo template first, then the owner's
   `<owner>/.github` default template, else: outcome sentence, one visual aid,
   up to 5 one-line bullets for what the aid omits. Describe the change as it
   stands. Put a closing keyword (`fix:`, `fixes`, `closes`, `resolves`) only
   before an issue this change resolves; use `Related:` for other links. With
   semantic-release, the `BREAKING CHANGE:` footer holds the complete caller
   migration list.
   Omit file lists, test counts, command logs, review history, finding counts,
   fix hashes, reviewer names, and iteration narrative. Add proof only where
   CI cannot show it.
5. **Visual aid.** Screenshot or short recording for UI, Mermaid for a flow,
   table for numbers, before/after code for an API. Capture and upload rules:
   [visual-evidence.md](visual-evidence.md). After attaching media, check
   the configured disclosure and its placement, including on edits.
6. **Bodycheck.** Cuts keep every fact: the bug, its cause, and each risk.
   Apply the [prose checks](../../slopclean/references/prose.md) to `body.md`.
   Then, from the target repo, run
   `go run <this skill's dir>/scripts/bodycheck/main.go -title "<title>" body.md`
   (see `bodycheck -h` for `-before`, `-template`, and `-footer` flags). Fix
   what it flags and rerun until it exits 0, or explain why a flag is wrong.
   No Go: say `bodycheck` did not run.
7. **Submit the checked file.** `gh pr create --body-file body.md` or
   `gh pr edit --body-file body.md`; on GitLab,
   `glab mr create --description "$(cat body.md)"` or
   `glab mr update --description "$(cat body.md)"`. Remove `body.md` once
   submitted so later commits never stage it.

Report the PR URL and head commit, then continue to [Babysit](babysit.md).
