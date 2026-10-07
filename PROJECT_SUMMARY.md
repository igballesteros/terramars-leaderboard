# Terraforming Mars Leaderboard: Project Summary

A small Go web server that shows leaderboards for a group's _Terraforming Mars_ board-game matches. It uses only the standard library (`net/http` + `html/template`), and all data currently comes from hardcoded mock data.

- **Module:** `terramars-leaderboard` (Go 1.25)
- **Package:** a single `main` package, with every file in the repo root
- **Dependencies:** none outside the standard library
- **Status:** it builds and `go vet` is clean. There are no tests yet. One commit so far (`4af1f6b`).

## Running

```sh
go run .
# → http://localhost:8080
```

> Templates are loaded with a relative path (`ParseFiles("<name>.tmpl")`) on every request, so the server must be started from the repo root.

## Routes

| Route                 | Handler                  | What it shows                                                            |
| --------------------- | ------------------------ | ------------------------------------------------------------------------ |
| `/`                   | `homePage`               | Plain-text greeting                                                      |
| `/latestmatch`        | `latestMatchPage`        | Results of the most recent match, sorted by VPs (ties broken by credits) |
| `/lifetimevps`        | `lifetimeVpsPage`        | Total victory points per player across all matches                       |
| `/lifetimeplacements` | `lifetimePlacementsPage` | Total game points per player, plus counts of 1st, 2nd and 3rd places     |
| `/add-match`          | _(commented out)_        | Planned. `add_match_page.tmpl` exists but is empty                       |

## Domain model

| Type          | File              | Fields                                                                                               |
| ------------- | ----------------- | ---------------------------------------------------------------------------------------------------- |
| `Player`      | `player.go`       | `PlayerId`, `Name`                                                                                   |
| `Match`       | `match.go`        | `matchId`, `datePlayed` (a `YYYYMMDD` string)                                                        |
| `MatchResult` | `match_result.go` | `matchId`, `playerId`, `alias`, `corporation`, `placement`, `victoryPoints`, `credits`, `gamePoints` |

Game points are awarded per placement: `(TotalPlayers - Placement) * K`. In the mock data (5 players, K = 3) that gives 12, 9, 6, 3 and 0.

## Architecture / data flow

Each page follows the same three steps:

```
mock data ──► query/aggregate ──► sort into leaderboard rows ──► page struct ──► .tmpl render
```

| Layer               | Files                                                                                            | Role                                                                                             |
| ------------------- | ------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------ |
| Entry point         | `main.go`                                                                                        | Registers routes and listens on `:8080`                                                          |
| HTTP handlers       | `handlers.go`                                                                                    | One handler per page: builds the data, parses the template and executes it                       |
| Queries/aggregation | `match_queries.go`                                                                               | `fetchLatestMatch`, `fetchMatchResults`, `buildLifetimePlayerVpsMap`, `buildPlayersPlacementMap` |
| Leaderboard logic   | `latest_match_leaderboard.go`, `lifetime_vps_leaderboard.go`, `overall_placement_leaderboard.go` | Row types plus sorting (`slices.SortFunc`, descending)                                           |
| Page view-models    | `latest_match_page.go`, `lifetime_vps_page.go`, `lifetime_placements_page.go`                    | `{Title, Date, Leaderboard}` structs passed to the templates                                     |
| Templates           | `*.tmpl`                                                                                         | Bare HTML with one `<p>` per leaderboard row                                                     |
| Data                | `mock_data.go`                                                                                   | 5 players, 4 matches (Jan–Apr 2026), 20 results                                                  |

## Sorting rules

- **Latest match:** VPs descending, then credits descending.
- **Lifetime VPs:** VPs descending, then name, then player ID. Both tie-breakers sort in _descending_ order, so names come out Z→A.
- **Lifetime placements:** game points descending, with **no tie-breaker**.

## Observations / possible next steps

> **Update (2026-09-25):** items 1, 3, 5, 6, 7 (unused fields removed) and 8 are fixed, and item 9 is covered by `leaderboard_test.go` and `handlers_test.go`. Item 2 is partly fixed: the lifetime pages now show the latest match date. Formatting dates nicely is left for the frontend step. Item 4 (duplicated handler/template code) is left for the restructure in step 3.

Things noticed while reading the code, roughly in priority order:

1. **Placement ties come out in random order.** The rows are built by ranging over a map, and the sort has no tie-breaker, so tied players can swap places between requests. Adding tie-breakers (for example 1st places, then 2nd, then name) would make the order stable.
2. **Dates are placeholders.** The lifetime pages pass the literal strings `"todays date"` and `"Todays date"`. The latest match shows the raw `20260404` string, not a formatted date.
3. **Copy-pasted error messages.** The lifetime handlers return `"No results found for latest match"`.
4. **Duplicated code:**
   - The three handlers repeat the same parse-and-execute block.
   - The `playerMap` build is repeated in three places.
   - The three page structs are identical apart from the row type.

   Parsing the templates once at startup (or using `template.Must` with `embed`) and adding a shared render helper would remove most of this.

5. **Leftover debug output.** `fmt.Println` calls remain in `sortLifetimeVps` and `sortPlacementGps`.
6. **Missing players are handled inconsistently.** `buildMatchLeaderboard` logs the missing player and still adds a row with an empty name. The lifetime builders skip the row silently.
7. **Unused or partly used fields:**
   - `PlacementLeaderboardRow.Placement` is never set.
   - `LifetimeVpsLeaderboardRow.GamePoints` is never set.
   - `LeaderboardRow` carries `Alias`, `Placement`, `Credits` and `GamePoints`, but the template never shows them.
8. **`sortResultsVPs` sorts in place.** It mutates the slice it is given. That is safe today because `fetchMatchResults` returns a new slice, but it is easy to break later.
9. **No tests.** The query and sort functions are pure, so they are easy to cover with table-driven tests.
10. **No persistence and no add-match flow yet.** The next big steps would be a storage layer (SQLite, JSON file, etc.) and the `/add-match` form.

---

## Path to hosting

This section leaves out the code issues listed above. It covers only what stands between the current repo and a public URL.

### Can it be hosted today?

Nearly. With two small changes (steps 1 and 2 below), the current binary could go live as a read-only site showing the mock data. The catch is that adding a match would then mean editing `mock_data.go` and redeploying. That is fine for a first deploy, but it is not the real product.

### Required

1. **Embed the templates.** Right now the templates are read from disk with a relative path, so the server breaks if it starts from any other directory. Most hosts run the binary from somewhere else. Use `//go:embed *.tmpl` and parse the templates once at startup. The result is one self-contained binary.
2. **Read the port from the environment.** Most platforms (Fly.io, Render, Railway, Cloud Run) assign the port through `$PORT`. Use `os.Getenv("PORT")` and fall back to `8080`.
3. **Add persistence.** This is the biggest piece of work. Matches need to live somewhere other than Go source code. Options, in the order I'd recommend them:
   - **SQLite** (with `modernc.org/sqlite`, which needs no cgo). It's a single file with no separate server, and it's plenty for a friend group's game history. It needs a host with a **persistent disk/volume**, such as Fly.io volumes, a Render disk or a VPS.
   - **Managed Postgres** (Neon, Supabase, Render). Choose this if your host has no persistent disk, or if you'd rather not manage backups yourself.
   - JSON file on disk: the simplest option, but writes aren't safe if two people add matches at once. Not recommended.

   Either way, replace the global `players`, `matches` and `matchResults` slices with a small data-access layer. Your query functions already take slices as arguments, so that change is fairly contained.

4. **Build the `/add-match` flow.** You need an HTML form, a `POST` handler, validation, and a write to the database. Without it, the database only changes when someone edits it by hand.
5. **Protect writes.** Once `/add-match` exists on the public internet, anyone can post fake results. For a friend group, a simple option is enough:
   - one shared password, checked with HTTP Basic Auth or a secret in an env var, wrapped around the write routes only;
   - or an "admin token" in the URL (e.g. `/add-match?key=…`) as a quick first version.

   Full user accounts are not needed.

6. **Package it.** A multi-stage `Dockerfile`: build with `golang:1.25`, then copy the binary into `gcr.io/distroless/static` or `alpine`. Nearly every host accepts a Dockerfile. With a VPS, you can skip Docker and copy the binary plus a `systemd` unit.
7. **Pick a host.** Suggestions for this project:
   - **Fly.io:** good fit for Go with SQLite on a volume. `fly launch` detects the Dockerfile.
   - **Render / Railway:** connect your GitHub repo and it deploys on every push. Pair it with their Postgres or a disk.
   - **A small VPS** (Hetzner, DigitalOcean): the most control and the cheapest over time, but you handle HTTPS (Caddy makes that easy), updates and backups.

   Pricing and free tiers change often, so check current plans before choosing.

   The managed platforms (Fly, Render, Railway) handle HTTPS for you.

### Strongly recommended

- **Use `http.Server` with timeouts** (`ReadHeaderTimeout`, `ReadTimeout`, `WriteTimeout`) instead of the bare `http.ListenAndServe`. The default server has no timeouts, which is a problem on the public internet.
- **Graceful shutdown.** Handle `SIGTERM` and call `srv.Shutdown(ctx)`, so a deploy doesn't cut off a match someone is saving.
- **Health check endpoint** (`/healthz` returning 200). Platforms use it to know when a deploy is healthy.
- **Database backups.** For SQLite, run a scheduled `sqlite3 .backup` or use Litestream to stream backups to S3-compatible storage. Losing the game history is the one truly bad outcome here.
- **Seed or migration script.** Load the current mock data into the real database so the site isn't empty on day one, and keep schema changes in versioned SQL files.
- **Basic tests + CI.** A GitHub Action that runs `go vet` and `go test` before each deploy.
- **Custom domain** (optional). Point a DNS record at the host. HTTPS certificates are automatic on the platforms above.

### Suggested order

1. Embed templates, read `$PORT`, add a Dockerfile, and deploy the mock-data version. This proves the pipeline works end to end.
2. Add SQLite, a seed script and a data-access layer, then redeploy with a volume.
3. Add `/add-match` behind a shared password.
4. Add server timeouts, graceful shutdown, health check, backups and CI.
5. Improve the look of the frontend (see below).

---

## Frontend: React vs. Go templates

**Recommendation: stay with Go templates. The site doesn't look good yet because it has no styling, not because templates can't produce a good-looking site.**

### Why templates fit this project

- **The site is mostly read-only tables plus one form.** That is exactly what server-rendered HTML is good at. React's strengths (lots of client-side state, complex interactions) aren't needed here.
- **One binary, one deploy.** React would add a Node build step, a separate place to serve static files, and a JSON API layer. The handlers would all need rewriting to return JSON. That roughly doubles the moving parts before any new feature ships.
- **The project is clearly about learning Go** ("_(in Golang)_" is in the header). React would move much of the effort into the JavaScript ecosystem.
- **It's easy to change later.** The leaderboard builders already return plain structs, so adding a JSON API later is straightforward if you ever need one.

### How to make the templates look good

The current templates are bare `<p>` tags with no CSS. Most of the visual improvement comes from:

1. **A shared layout.** Use one `base.tmpl` with `{{ block "content" . }}` and a nav bar linking the three leaderboards, instead of three copies of the same `<html>` shell.
2. **Real `<table>`s.** Add columns for rank, name, corporation, VPs, credits and game points, with medals or highlighting for 1st, 2nd and 3rd.
3. **A stylesheet.** Either:
   - a classless or lightweight CSS framework such as **Pico.css** or **Water.css**, which give a clean, modern look instantly with no build step;
   - or a hand-written stylesheet with a Mars theme (rust/orange palette, dark background, a display font from Google Fonts).

   Serve it with `embed` + `http.FileServer`.

4. **Small touches.** Format dates properly ("April 4, 2026"), show player aliases and corporation names, show a per-player history page, and make it readable on phones.
5. **Some interactivity, if you want it.** Add **htmx** (a single `<script>` tag). It gives you inline form submission, sortable tables and partial page updates while keeping all logic in Go. For charts (e.g. VPs over time), a small library like Chart.js can go on one page without turning the site into a single-page app (SPA).

### When React (or another SPA) would be worth it

- You want a highly interactive UI: drag-and-drop, live updates during a game, heavy client-side filtering and charting across many views.
- You plan a separate mobile app that needs a JSON API anyway.
- You specifically want to learn React. That's a valid reason, but it's a learning goal, not something this project needs.

If one of those becomes true, keep the Go server as a JSON API and build the frontend separately. Until then, templates + CSS (+ htmx if needed) will get you a good-looking site with far less work.

---

## Finished product: admin + load game stats

"Scaling" here means adding features, not handling more traffic. A friend-group leaderboard gets a handful of visitors and a few new matches a month. One Go binary with SQLite handles that with plenty of room to spare, so caching, multiple servers and Kubernetes are not needed. The main risk is over-engineering.

### 1. Admin login

- Store one admin (or a few) in an `admins` table with a bcrypt-hashed password. Create the first admin from an env var or a small CLI command.
- Use a login page and a session cookie (`HttpOnly`, `Secure`, `SameSite`). Wrap every `/admin/*` route in middleware that checks the session.
- Protect the admin forms from cross-site requests with `http.CrossOriginProtection`, which is in the standard library since Go 1.25. No CSRF package is needed.
- Not needed: sign-up, password reset, roles. If there will only ever be one admin, HTTP Basic Auth plus a secret in an env var is enough for a first version.

### 2. Load game stats page (the core feature)

- **Form:** a date plus a variable number of player rows (Terraforming Mars supports 1–5 players). Each row has player, alias, corporation, VPs and credits.
- **The server works out placement and game points itself** rather than trusting the form:
  - placement: sort by VPs, with credits as the tiebreak (as today);
  - game points: `(TotalPlayers - Placement) * K`, using the actual player count of that match. The mock data assumes 5 players.
- **Validation:** at least 2 players, no duplicate players, VPs not negative, a valid date.
- **Atomic save:** the match and all its results go in one database transaction, so a half-saved game can't happen.
- **Optional preview step** before saving, to catch typos.

### 3. Admin extras that will be needed soon after

- **Edit and delete a match.** Mistakes will happen, and without this they have to be fixed by hand in the database.
- **Manage players:** add new players and rename existing ones.
- **Admin match list:** a page linking to the edit/delete pages.

### 4. Data model

```
players        (id, name, created_at)
matches        (id, date_played, created_at)            -- + season_id if seasons are wanted
match_results  (match_id, player_id, alias, corporation,
                placement, victory_points, credits, game_points)
admins         (id, username, password_hash)
sessions       (token, admin_id, expires_at)
```

**Decided (2026-09-25):** one group, no seasons. There can be any number of players, including one-off guests who play a single game. The add-match form should therefore let an admin create a new player inline, and the leaderboards must handle players with only one match (they already do).

### 5. Code structure

Split the flat `main` package into a few packages. This is enough for the project's size, so no further layers are needed.

```
cmd/server/main.go       wiring: config, DB, routes, http.Server
internal/leaderboard/    existing pure ranking/aggregation logic (+ tests)
internal/store/          SQLite queries, migrations, seed
internal/web/            handlers, middleware (auth), embedded templates + static
```

The leaderboard functions already take slices as input and return rows. Keep that design, with the store loading the data and the existing functions ranking it. That is also the easiest part to write tests for.

### Effort

One person working part-time could build this in roughly a couple of weekends to two weeks. About half of that is the add-match form and its validation. The rest is login, edit/delete and styling.

---

## Implementation plan (frontend polish comes last)

**Start with the data layer.** Everything else depends on the schema: the add-match form, admin, edit/delete and deployment. The current ranking logic is the only working part, so protect it with tests before moving it.

| #   | Step                                                                                                                                                                                                     | Done when                                                                                                |
| --- | -------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------------------------- |
| 0   | ✅ **Decide on seasons / multiple groups.** One group, no seasons, unlimited players                                                                                                                     | Schema question answered                                                                                 |
| 1   | ✅ **Add tests for the current leaderboard logic.** Use table-driven tests on the mock data for `fetchLatestMatch`, `buildMatchLeaderboard`, `buildLifetimeVpsLeaderboard` and the placement map + sort. | `go test` passes. The expected current output is recorded, so the refactor can't silently change results |
| 2   | ✅ **Fix the logic issues** from the Observations list: tie-breakers, missing-player handling, error messages, debug prints. Update the tests to match.                                                  | Leaderboards are deterministic                                                                           |
| 3   | **Restructure into packages.** Embed templates, read `$PORT`, use `http.Server` with timeouts.                                                                                                           | Same pages, new layout, runs from any directory                                                          |
| 4   | **Add the SQLite store:** schema migration, a seed script that loads the mock data, and query functions. Point the handlers at the store instead of the global slices.                                   | Pages look identical but read from `data.db`                                                             |
| 5   | **Deploy the read-only version** (Dockerfile + Fly.io volume or similar).                                                                                                                                | Public URL shows the real leaderboards                                                                   |
| 6   | **Add-match flow:** form, server-side placement/game-point calculation, validation, transactional insert. Test it locally, before it goes public.                                                        | New matches appear on all three leaderboards                                                             |
| 7   | **Admin auth:** admins table, login, sessions, middleware, `CrossOriginProtection`. Put `/admin/*` behind it, including add-match.                                                                       | Write routes require login. Then deploy                                                                  |
| 8   | **Admin extras:** match list, edit/delete match, manage players.                                                                                                                                         | Mistakes can be fixed from the UI                                                                        |
| 9   | **Operations:** backups (Litestream or scheduled `.backup`), `/healthz`, graceful shutdown, CI running `go vet` + `go test`.                                                                             | A deploy can't lose data or ship failing tests                                                           |
| 10  | **Frontend polish:** shared layout, tables, CSS (Pico.css or custom Mars theme), formatted dates, optional htmx/Chart.js.                                                                                | Looks good on desktop and phone                                                                          |

Steps 1–4 involve no new features. They are a safe refactor that the tests guard. Keep add-match (step 6) off the public site until auth (step 7) is in place.

claude session: claude --resume 889ff38c-ac57-4dd5-9e99-32f2e06736f6
