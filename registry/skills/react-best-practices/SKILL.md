---
name: react-best-practices
description: React patterns, hooks, performance, and accessibility. Activates when writing or reviewing React components.
version: 1.0.0
---

# React Best Practices

## Component Design
- Prefer functional components with hooks
- Keep components small and focused — one responsibility per component
- Extract custom hooks for reusable stateful logic
- Use composition over prop drilling

## State Management
- Use local state (useState) for UI-only state
- Lift state to nearest common ancestor
- Use context for cross-cutting concerns (theme, auth)
- Consider external state management (Zustand, Jotai) for complex global state

## Performance
- Memoize expensive computations with `useMemo`
- Stabilize callback references with `useCallback` when passed as props
- Use `React.memo` for components that re-render with same props
- Avoid creating objects/arrays inline in JSX
- Use virtualization for long lists (react-window, tanstack-virtual)

## Hooks
- Follow the Rules of Hooks (top level, React functions only)
- Custom hooks should start with `use`
- Keep dependency arrays accurate — lint with exhaustive-deps
- Prefer `useReducer` for complex state transitions

## Accessibility
- Use semantic HTML elements
- Add ARIA labels where needed
- Ensure keyboard navigation works
- Test with screen readers
- Maintain sufficient color contrast
