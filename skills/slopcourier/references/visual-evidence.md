# Visual evidence

Reuse existing evidence first. Pick the smallest view that answers the review
question and put it next to the claim it supports. Label diagrams and examples
as explanatory; they don't prove execution.

Text, tables, code, and Mermaid need no upload. Media goes up through the
PR's own forge.

## Recordings

- Start within about 2 seconds of the first relevant action; end when the
  outcome is visible.
- Trim:
  `ffmpeg -ss <start> -to <end> -i in.mp4 -c copy out.mp4`. Check the result
  with `ffprobe` before attaching.
- Transcode webm first: `ffmpeg -i in.webm -c:v libx264 -pix_fmt yuv420p out.mp4`.
- Show a long wait as a before/after pair or a short clip of the transition.
- Over about 15 seconds, a labeled screenshot sequence reads better.

## GitHub

`gh` 2.99+ takes a repeatable `--attach` on `pr create`, `pr edit`,
`pr comment`, and the `issue` equivalents. `gh pr review` takes it from 2.107;
before that, use `gh pr comment` for review media.

- Video embeds as a bare URL on its own line. No `![]()`, no alt text.
- `--attach` doesn't work with `--web` or `--dry-run`. Retry a failed upload
  with `gh pr edit --attach`.
- GitHub App installation tokens get a 404 from the upload endpoint
  ([cli/cli#14309](https://github.com/cli/cli/issues/14309)); fall through to
  [No upload route](#no-upload-route).

## GitLab

```bash
glab api "projects/:id/uploads" --form "file=@evidence.png"
```

Paste the response's `markdown` field into the description or a comment.

## Embedding

- Use the configured preview width, for example `<img src="…" width="300" alt="Account on a phone">`. Keep the original accessible at full size.
- Put comparisons side by side in a table with labeled columns.
- One primary aid inline; collapse the rest in `<details>`.
- After uploading, fetch the published description or comment. `--attach`
  can append full-size Markdown images below the signature. Reuse the returned
  URLs to replace those images in place, keeping the signature last.
  Read back the edit and verify the rendered widths, original links and order.

## No upload route

Paste the decisive excerpt as fenced, sanitized text, or link an artifact the
forge already hosts (CI artifact, check run). If nothing works, deliver
without the aid and say so.

Selection adapted from [HumanLayer's show-me skill](https://github.com/humanlayer/skills/blob/main/plugins/show-me/skills/show-me/SKILL.md).
