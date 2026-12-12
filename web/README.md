# sv

Everything you need to build a Svelte project, powered by [`sv`](https://github.com/sveltejs/cli).

## Creating a project

If you're seeing this, you've probably already done this step. Congrats!

```sh
# create a new project
npx sv create my-app
```

To recreate this project with the same configuration:

```sh
# recreate this project
npx sv@0.16.1 create --template minimal --types ts --no-install web
```

## Developing

Once you've created a project and installed dependencies with `npm install` (or `pnpm install` or `yarn`), start a development server:

```sh
npm run dev

# or start the server and open the app in a new browser tab
npm run dev -- --open
```

## Style guide

Run `pnpm dev` from `web` and open [the style guide](http://127.0.0.1:15173/style-guide) or choose **Style guide** in the development user menu. It runs without a backend, account or seed data. The direct URL also works in a static build. Each example has a shareable path, such as `/style-guide/selection`. Search by component name or purpose, use **Reset** to restore the initial state, and open **Code** to see the Svelte file behind the preview.

### Applying the guide

- Start a screen with `PageHeading`. Use `SectionHeading` for sections, `Card` for related content, and `EmptyState` when a collection is empty.
- Pair `Label` with `Input`, `Textarea` or `Choice` for one value. Use `MultiSelect` for multiple values. Give each control its own name, including in repeated rows.
- Use `Button` for a named action, `AddButton` for creation, and `IconButton` with a descriptive label for compact actions. Use its confirmation option when removal requires confirmation.
- Use `Notice` for inline messages, `NoticeStack` for brief feedback, and `Badge` for a short status. The `info`, `success`, `warning` and `danger` colors are defined in `src/styles.css`. Always include text that explains the state.
- Use `MediaPosterCard` in a `PosterGrid` for browsing and `ResultCard` for search and request rows. Keep actions separate from the details link so keyboard users can reach either one.

The catalog tests check that shared controls are searchable and screens use the shared UI primitives. Keep native controls inside their primitives so keyboard behavior, spacing and focus styling stay consistent.

### Adding examples

- Reuse the primitives in `src/lib/components/ui` and the shared controls in `src/lib/components/shared`. Add variants to an existing control when behavior and semantics match. Keep feature data and API calls in the caller.
- Add a Svelte example under `src/lib/features/style-guide/examples/<group>/<id>.svelte`. Use local sample values and callbacks. Register it in `catalog.ts` with a description, icon and search terms. The catalog pairs each component with its source automatically.
- Use the color and radius tokens from `src/styles.css`. Label fields and icon buttons, provide visible keyboard focus and textual states, and use the shared confirmation dialog for destructive actions.
- Run `pnpm test:browser src/lib/features/style-guide` and check keyboard interaction, reduced motion and narrow layouts when adding a demo.

## Building

To create a production version of your app:

```sh
npm run build
```

You can preview the production build with `npm run preview`.

> To deploy your app, you may need to install an [adapter](https://svelte.dev/docs/kit/adapters) for your target environment.
