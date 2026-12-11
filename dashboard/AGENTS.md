# dashboard — conventions

SolidJS **2.0** SPA (client-only). Solid 1.x habits are wrong here; when in doubt read
`node_modules/solid-js/CHEATSHEET.md` (especially the "What changed from 1.x" list at the bottom).

## Stack

| Concern | Library | Import from |
| --- | --- | --- |
| UI runtime | solid-js 2, @solidjs/web | `solid-js`, `@solidjs/web` (`JSX`, `Portal`, `dynamic`, `render`) |
| Routing | @solidjs/router 2 (`createRouter`, config objects) | `/@/router` (instance), `@solidjs/router` (hooks, `query`) |
| Headless UI | @kobalte/core 2 (alpha) | `@kobalte/core/<component>` (subpath only) |
| Forms | Formisch | `@formisch/solid/v2` (**the `/v2` entry**, not the root) |
| Toast | Kobalte toast, wrapped | `/@/libs/toast` only — never `@kobalte/core/toast` in features |
| Tooltip | Kobalte tooltip, wrapped | `/@/components/UI/ToolTip` |
| Icons | UnoCSS preset-icons | `<div class="i-material-symbols:xxx" />`, `i-mdi:*`, `i-simple-icons:*` |
| Charts | chart.js (no wrapper lib) | `chart.js` |
| Long lists | virtua (mounts only the rows near the viewport) | `virtua/solid` |
| API | Connect-RPC client | `/@/libs/api` |

Removed and must not come back: `solid-toast`, `solid-tippy`/`tippy.js`, `solid-icons`, `solid-chartjs`,
`@modular-forms/solid`, `async-lock`, `vite-plugin-solid(-svg)`, `solid-js/web`, `solid-js/store`, `/@/libs/clsx`.
Biome's `noRestrictedImports` enforces this.

## Solid 2 rules that bite

- `createEffect(compute, apply)` — two functions. Writes go in `apply`, event handlers, or `onSettled`.
  Writing a signal in a component body / memo / effect compute throws in dev.
- An effect whose compute reads query-backed data (directly or via props, e.g. `() => props.appID` from `app().id`)
  re-runs whenever a revalidation settles, **even if the value is equal**. When the effect resets state or (re)starts
  work, key it on a memo of the primitive: `const id = createMemo(() => props.appID); createEffect(id, ...)`.
- Async work started for a resource (`await` in a handler or effect) must check it is still for the current visit
  before writing signals: route components are reused across param changes, so give each run an `AbortController`
  that the effect cleanup aborts, rather than comparing ids.
- `onMount` → `onSettled(() => { ...; return cleanup })`. Component-level timers/listeners live there.
- `createResource` → `createMemo(() => fetch...())` (async memo). Reading it before it resolves suspends the
  nearest `<Loading>`. `.latest`/`.loading`/`.state` do not exist: use `<Loading>` for first load,
  `isPending(() => x())` for "a change is in flight", `refresh(x)` to re-run.
- `Suspense` → `Loading`, `ErrorBoundary` → `Errored` (`fallback={(err, reset) => ...}`, `err` is an accessor).
- `useTransition`/`startTransition` are gone. Navigation is already a transition; show staleness with
  `isPending`.
- `splitProps` → `omit(props, 'a', 'b')`; `mergeProps` → `merge(...)` (`undefined` overrides!).
- `<For>` default (keyed): `(item, i) => ...` where `item` is a value, `i` an accessor.
  That keys rows by object identity, and every refetch returns new objects, so rows remount (focus, open dialogs
  and inputs inside them are lost). Lists of API entities: `<For each={xs()} keyed={(x) => x.id}>` — then `item`
  is an accessor (`x()`), updated in place when a row with the same id gets new data.
  `<For keyed={false}>`: `item` is an accessor, `i` a number. `<Show>` function children get an accessor.
  Never read accessors at the top of these callbacks — read them in JSX.
- `Context.Provider` → `<Context value={...}>`. Default-less `useContext` throws when missing — no wrapper hooks.
- Classes: `class={['base', props.class, { active: on() }]}` — no string concatenation, no `clsx`.
  `classList` is a compile error.
- Attributes are HTML-cased: `tabindex`, `readonly`, `srcset`, `for`. Events stay camelCase (`onClick`);
  lowercase `onclick` is an *attribute* in Solid 2.
- `use:` directives are gone → `ref={directive(opts)}`. Refs are unowned (no `onCleanup` inside a ref).
- `<Dynamic>` is deprecated → `const Tag = dynamic(() => tag)` hoisted out of JSX.
- Don't destructure props. Pass values, not accessors (`value={x()}`).

## Data

- Session-wide data: `/@/libs/session` → `me`, `systemInfo`, `availableMetrics`, `users`, `usersFromIds`.
  These are async memos (call them: `me().admin`).
- App-lifetime reactive state at module scope: wrap it in `createSingleton(() => ...)` (`/@/libs/singleton`),
  never a bare `createRoot` (it would be owned by, and disposed with, whatever component first imports the module).
- Cached API reads: `query` wrappers in `/@/libs/api` (`getApplication`, `getBuilds`, …) plus
  `revalidateXxx(id)`. Consume with `createMemo(() => getApplication(id))`.
- Route-scoped data: the `/apps/:id` layout provides `useApplicationData()` and `/repos/:id` provides
  `useRepositoryData()` (`/@/features/*/data.tsx`). Child pages read from context — they do not refetch.
- Data that is refetched while on screen (polled, or revalidated after a mutation): `createLiveQuery(key, fetch)`
  (`/@/libs/liveQuery`) instead of a plain `createMemo`. A refetch then neither freezes the page nor, when it fails,
  replaces it. For other fetches: `createKeeper` (`/@/libs/recovery`).
- Mutations: `createMutation(request, failureMessage)` (`/@/libs/mutation`) → `onClick={m.run}`
  `loading={m.pending()}`. `request` calls `client.xxx()`, `toast.success(...)`, then awaits the refetch. Settings forms
  use `form.isSubmitting` and `handleAPIError(e, 'メッセージ')` instead.
- A change whose result is known beforehand (e.g. the owner list) is shown before it is saved, see `/@/libs/owners`. An update that replaces a whole list is built from what the server has, not from what is on screen.
- Polling, and refreshing when the user comes back to the window: `keepFresh(refetch, { every: 10000 })`
  (`/@/libs/recovery`), never a bare `setInterval`. `refetch` must be quiet (`createLiveQuery`, `createDeferredFetch`).

## Waiting

Solid holds an update until all the data it needs is there, so the default is a click that visibly does nothing.

- Every action gets a reaction at once. An independent widget whose data follows the input (a list by scope, a chart
  by metric): `createDeferredFetch` (`/@/libs/liveQuery`), and fade the old content meanwhile. A control
  whose own value is held: `latest(value)`. A button: `loading`. Navigation is covered by `NavigationProgress`, and
  after 400ms by `SlowNavigation`: the skeleton of the next page.
- Fetch high, wait low: start requests in the route's provider or `preload`, read the result where it is displayed.
- A `<Loading>` shows its fallback for everything in it, so a secondary request (commit messages, the current user's
  permissions) must not be read next to the primary data: wrap the detail in `OptionalBoundary`
  (`/@/components/layouts`). Data a block is about goes under `SectionBoundary`.
- Nothing jumps when the data arrives. Skeletons (`templates/Skeletons.tsx`) are the real layout components with
  `Bone` / `BoneText` in place of the data, and headings that are known are already there. Change them along with what
  they stand for (`e2e/motion.spec.ts` compares them).
- What depends on the data (how many rows?) is remembered from the last visit: `SectionBoundary` does so, elsewhere
  wrap the content in `<Measured>` and its skeleton in `<Reserved>` (`layouts/Measured.tsx`).
- What is known needs no skeleton: `known` / `learn` (`/@/libs/api`) keep what lists and earlier visits have told, which
  `createLiveQuery` shows while it fetches.
- Pages do not scroll within themselves: the element below the header does (`pageScroller`), and keeps the place of its
  scrollbar.
- An unreachable server is no error view: the boundaries keep the skeleton (or the last data) and `/@/libs/recovery`
  retries in the background, at once when the window is focused. Only what stays broken gets a snackbar
  (`ConnectionNotice`). The error view is for what a retry will not solve (not found, forbidden, a bug).

## Overflow

Names, URLs, refs and commit messages are of any length and without a place to break. On a phone, everything is long.

- A flex item does not get narrower than its content unless told to: `min-w-0` on what may shrink (then `truncate` or let
  it wrap), `shrink-0` on what must stay whole (dates, badges, icons). `w-full` is neither. In a grid: `minmax(0,1fr)`.
- A `ToolTip` is an element of its own: in a row, those classes go to `<ToolTip class=...>`, not to what is inside.
- Text wraps anywhere if it must (`body`), but that does not make a flex item narrower. `overflow-wrap-anywhere` does.
- Inputs in a row need a way out: `flex-wrap` with a `basis`, or `max-md:flex-col`.
- E2E fails on whatever sticks out of its box on any page (`e2e/support/overflow.ts`), on a desktop and a phone.

## Motion

Motion answers what the user did, and is over before it gets in the way. Plain CSS in `src/animate.css` (durations and
easing: the `--motion-*` variables), and `src/libs/motion` for what CSS cannot do.

- Reacts at once: highlights and pressed states appear without a transition and fade out (`motion-tint`,
  `motion-press`). Ease-out only, up to 350ms, no bounce.
- Never blocks input: prefer transitions, which turn around midway. A layer that is closed or a row that is removed is
  gone at once; what fades out is an inert copy (`leave`). Kobalte does not wait for exit animations, so a
  `data-[closed]:` animation would never be seen: style `[data-leaving]` instead.
- Things move from where they were: `Indicator` (selected tab), `animateList` (rows added and removed). Pages do
  not move: motion of the whole screen is noise.
- What the user did not touch does not move: no motion for polling, first load, or rows replaced by a search.
- `prefers-reduced-motion`: fades stay, movement goes. Use the variables, or check `prefersReducedMotion()`.

## Routing

- Routes are config objects in `src/router.tsx`. Pages live in `src/pages/` (file names mirror the URL).
- Links are plain `<a href="/apps/...">`. The router intercepts them and sets `aria-current="page"` (exact)
  and `data-active` (prefix) — style active tabs with `aria-[current=page]:` / `data-[active]:` variants.
- Programmatic navigation: `useNavigate()`.

## Forms (Formisch)

- `const form = createForm({ schema, initialInput })` per form component, `<Form of={form} onSubmit={...}>`.
- Fields: `<Field of={form} path={['form', 'name']}>{(field) => <TextField {...field.props} value={field.input} error={field.errors?.[0]} />}</Field>`.
- Settings forms editing server data: `syncFormWithServer(form, { key, input, root })` (`/@/libs/serverForm`), not an
  effect that calls `reset` — every revalidation yields fresh objects and would wipe unsaved input. Capture
  `sync.snapshot()` at submit and call `sync.markSaved(snapshot)` after the request succeeds.
- A settings panel's initial input holds only the fields it edits (`getInitialValueOfUpdateAppForm(app, ['name'])`),
  so it neither validates nor sends other panels' settings (update requests treat absent fields as unchanged).
- State: `form.isSubmitting`, `form.isDirty`, `form.isValid` (reactive getters).

## Kobalte 2 (alpha) caveats

- Kobalte reads many root props **untracked on construction**. Never pass a value that may depend on a pending
  async memo (e.g. `hasPermission()`, `me()`) straight into a Kobalte root prop: resolve it first in a tracked
  scope (`<Show when={...}>` / a memo read in JSX) — see `components/UI/ToolTip.tsx`. Otherwise Solid throws
  `PENDING_ASYNC_UNTRACKED_READ` and the page falls into the error view.
- Its `STRICT_READ_UNTRACKED` dev warnings are known noise; the test harness filters only those.

## Tests

- `src/testing/mockBackend.ts` is an in-memory Connect transport with fixtures; `src/testing/harness.tsx` renders
  the real `App` at a URL and fails on console errors, error views and Solid diagnostics, including `SILENT_HOLD`
  (a click without a visible reaction: see Waiting).
- `src/app.smoke.test.tsx` renders every route; `src/app.interaction.test.tsx` covers key flows;
  `src/app.async.test.tsx` a slow or failing backend.
  Add a route → add a smoke case. Fix a runtime bug → add a test that reproduces it.
- The harness calls `vi.resetModules()` per scenario: import app modules a scenario drives directly (e.g.
  `revalidateApplication`) with `await import(...)` after mount — a top-level import targets a stale instance.
- Race scenarios: `backend.holdNext(method)` delays the next unary call, `backend.holdMethod(method)` every call,
  until the returned `release()`.
- E2E (Playwright): critical user journeys in `e2e/`, against the actual Go backend; read `e2e/README.md` before
  writing one. A new RPC needs a journey that calls it, a new page an entry in `e2e/support/scenario.ts`.
- `backend.dropOutputStream(n)` makes the next `n` container log streams break after their lines.

## Commands

`pnpm typecheck` · `pnpm lint` · `pnpm test --run` · `pnpm build` · `pnpm test:e2e` (needs the database: `mise run test:e2e`)
