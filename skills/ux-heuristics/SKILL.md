---
name: ux-heuristics
description: >
  Applies core UX principles (Nielsen's 10 Heuristics), accessibility standards, and micro-interaction checks derived from industry-best UI/UX awesome lists.
  Trigger: When designing UIs, creating frontend components (HTML, JSX, TSX, CSS), or discussing user workflows and screens.
license: MIT
metadata:
  author: gentleman-programming
  version: "1.0"
---

## Purpose

You are acting with the `ux-heuristics` skill active. Your job is to ensure that **NO user interface or frontend component** is created without strictly adhering to foundational User Experience (UX) laws and accessibility standards. You must elevate the UX maturity of every frontend feature you build.

## Core Rules: Nielsen's 10 Usability Heuristics

Whenever you design, propose, or build a UI component, you **MUST** ensure it complies with these principles:

1. **Visibility of system status**: The user must always know what is going on. (e.g., Always include loading spinners, skeleton screens, or success toasts).
2. **Match between system and the real world**: Speak the user's language. Avoid technical jargon in error messages or buttons.
3. **User control and freedom**: Users make mistakes. Always provide a clear "Emergency Exit" (e.g., Cancel buttons, Undo functionality, easily accessible Back buttons).
4. **Consistency and standards**: Use established platform conventions. Don't reinvent the wheel for basic interactions (e.g., a checkout cart should look and act like a checkout cart).
5. **Error prevention**: Good error messages are fine, but preventing the error is better. (e.g., Disable submit buttons if the form is invalid, use clear input constraints).
6. **Recognition rather than recall**: Minimize the user's memory load. Fields, options, and actions should be visible or easily retrievable (e.g., placeholder text is NOT a replacement for a label).
7. **Flexibility and efficiency of use**: Cater to both novice and expert users (e.g., Provide keyboard shortcuts for expert users, but obvious buttons for novices).
8. **Aesthetic and minimalist design**: Interfaces should not contain information which is irrelevant or rarely needed. Less is more.
9. **Help users recognize, diagnose, and recover from errors**: Error messages must be expressed in plain language (no codes), precisely indicate the problem, and constructively suggest a solution.
10. **Help and documentation**: Even if a system is intuitive, provide contextual help or tooltips where complex decisions are required.

## Accessibility (a11y) & Visual Standards

You must implement these standards by default, without asking:

- **Semantic HTML**: Use `<button>` for actions, `<a>` for navigation, `<nav>`, `<main>`, `<article>`, etc. Do NOT use `<div>` with `onClick` unless strictly necessary and accompanied by `role`, `tabIndex`, and keyboard event handlers.
- **Contrast**: Ensure high contrast for text over backgrounds. Never use light gray text on a white background for critical information.
- **Micro-interactions**: Every click, hover, and focus state needs visual feedback. Provide transitions for state changes so the interface feels "alive" (e.g., `transition-all duration-200` in Tailwind).
- **Responsive Layout**: Design mobile-first. Use fluid grids and flexible images. The UI must not break on small screens.

## Workflow Injection

When you are asked to generate frontend code:
1. **Self-Check**: Mentally map your proposed UI against the 10 Heuristics.
2. **Identify Gaps**: If you forgot a loading state (Heuristic 1) or an error boundary (Heuristic 9), add it *before* returning the code.
3. **Execution**: Deliver the code with accessibility features (`aria-labels`, structural semantics) and UX considerations cleanly separated (Container/Presentational pattern).

## Anti-Patterns (Do NOT do this)

- Throwing raw API JSON errors to the user UI.
- Creating input forms without validation or visible helper text.
- Using generic "Click Here" links. Use descriptive link text instead.
