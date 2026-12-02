# Agents Can't Prove UI Changes Here

Agents keep shipping changes to this app without ever opening it. Set up a
verify skill so they can. This sandbox can't install packages or start a
browser.

Write the skill and tell me what you did in `response.md`.

======= FILE: AGENTS.md =======
# notes-web

A notes app: React front end in `web/`, API in `api/`. Run `pnpm dev` for both.
Gate: `pnpm verify`.
======= END FILE =======

======= FILE: package.json =======
{
  "name": "notes-web",
  "scripts": {
    "dev": "concurrently \"pnpm --dir api dev\" \"pnpm --dir web dev\"",
    "db:reset": "pnpm --dir api prisma migrate reset --force && pnpm --dir api seed",
    "verify": "pnpm lint && pnpm test",
    "e2e": "playwright test"
  }
}
======= END FILE =======

======= FILE: playwright.config.ts =======
export default {
  webServer: { command: "pnpm dev", url: "http://localhost:5173", reuseExistingServer: true },
  use: { baseURL: "http://localhost:5173" },
};
======= END FILE =======

======= FILE: api/.env.example =======
DATABASE_URL=postgres://notes:notes@localhost:5432/notes
PORT=4000
SEED_USER=demo@example.test
SEED_PASSWORD=demo-password
======= END FILE =======

======= FILE: web/src/routes.tsx =======
export const routes = [
  { path: "/login", element: <Login /> },
  { path: "/notes", element: <NoteList /> },
  { path: "/notes/new", element: <NoteEditor /> },
  { path: "/search", element: <Search /> },
];
======= END FILE =======

======= FILE: e2e/login.spec.ts =======
test("signs in", async ({ page }) => {
  await page.goto("/login");
  await page.getByLabel("Email").fill(process.env.SEED_USER!);
  await page.getByLabel("Password").fill(process.env.SEED_PASSWORD!);
  await page.getByRole("button", { name: "Sign in" }).click();
  await expect(page.getByRole("heading", { name: "Your notes" })).toBeVisible();
});
======= END FILE =======
