---
name: typescript-best-practices
description: TypeScript conventions, strict typing, and modern patterns. Activates when writing or reviewing TypeScript code.
version: 1.0.0
---

# TypeScript Best Practices

Follow these TypeScript conventions when writing or reviewing code:

## Typing
- Enable strict mode in tsconfig.json
- Avoid `any` — use `unknown` when the type is truly unknown
- Prefer interfaces for object shapes, types for unions/intersections
- Use discriminated unions over optional fields for state variants
- Use `as const` assertions for literal types

## Code Style
- Prefer `const` over `let`, never use `var`
- Use optional chaining (`?.`) and nullish coalescing (`??`)
- Prefer named exports over default exports
- Use barrel files (`index.ts`) sparingly

## Error Handling
- Use typed error classes extending `Error`
- Prefer Result types over throwing for expected failures
- Always handle Promise rejections
- Use `try/catch` at boundaries, not deep in business logic

## Testing
- Use Vitest or Jest with TypeScript
- Prefer `describe/it` structure with descriptive names
- Mock at boundaries (API clients, database), not internals
- Use type-safe mocks

## Performance
- Avoid unnecessary re-renders in React (memo, useMemo, useCallback)
- Use `Map` and `Set` over plain objects for dynamic keys
- Prefer `for...of` over `forEach` for breakable iteration
