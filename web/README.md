# gotorrent dashboard

React, TypeScript and Vite, with Tailwind and shadcn/ui. The folder layout follows
[bulletproof-react](https://github.com/alan2207/bulletproof-react/blob/master/docs/project-structure.md).

| Command | What it does |
|---|---|
| `pnpm dev` | start the dev server |
| `pnpm build` | type-check and build into `dist/` |
| `pnpm lint` | lint, including the import rules below |
| `pnpm test` | run the tests |
| `pnpm dlx shadcn@latest add <name>` | add a component to `src/components/ui` |

## Layout

- `src/app`: routes, router and providers
- `src/features/<name>`: everything for one feature (`api`, `components`, `hooks`, ...)
- `src/components`, `hooks`, `lib`, `stores`, `types`, `utils`: shared code
- `src/config`: global configuration
- `src/testing`: test setup

## Import rules

Code flows one way: shared, then features, then app.

- Shared code must not import features or the app.
- Features must not import the app or each other. Combine them in `src/app`.
- Import files directly; don't add `index.ts` barrel files.
