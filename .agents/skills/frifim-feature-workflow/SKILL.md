---
name: frifim-feature-workflow
description: Plan, independently review, implement, and validate substantive Frifim product features or backend and interface changes together with the user. Use when requirements or design decisions need discussion before implementation.
---

# Frifim feature workflow

The user wants to collaborate on requirements and approve the design before implementation. Apply this workflow for substantive features and changes with product, data, architecture, security, or interface decisions. Keep small, clearly requested fixes and documentation-only work proportionate to their scope. Resume an ongoing feature at its current stage using the decisions and approvals already recorded in the conversation or project documents.

## Understand and plan

- Read the applicable `AGENTS.md`, `docs/product-design.md`, and `mockups/README.md` from the repository root. Inspect the relevant mockup screens and interactions before discussing the feature. For authentication, also read `mockups/signup-notes.md`. Review the existing Go code, database schema, and tests for the feature's actual starting point.
- Discuss functional and non-functional requirements with the user. Identify genuine gaps and propose defaults so the user can approve or adapt them. Cover affected workflows, data ownership and permissions, performance, security, privacy, localization, and deployment constraints as relevant. Distinguish current scope from future plans.
- Present the proposed backend and data changes visually. Prefer readable ASCII diagrams for components, request flows, and table relationships. Show proposed columns, data types, keys, constraints, relationships, and relevant lifecycle rules. Explain important optimizations and tradeoffs in the context of Frifim's scale and the agreed requirements.
- Iterate on the plan with the user. Treat a planning-only request as read-only. Implementation starts only after the user explicitly authorizes it.

## Independent plan review

- Before implementation, ask a fresh sub-agent to evaluate the proposed design. Use `fork_turns="none"` when supported so the reviewer receives no conversation history. Provide a neutral summary of the requirements, proposed design, constraints, and relevant repository references. Ask for prioritized concerns, edge cases, alternatives where justified, and an approval verdict.
- Discuss material findings and incorporate accepted changes into the plan. Ask for approval of significant scope or product decisions and the final implementation direction. An existing explicit go-ahead covers ordinary implementation details within the approved scope.
- If independent review is unavailable, state that limitation and ask the user how they want to proceed when their approval depended on that review.

## Implement, preview, and iterate

- Implement the agreed scope following `AGENTS.md`. Keep the user informed about meaningful progress, discovered issues, and choices that need their input.
- Run the appropriate repository checks and exercise the real flows, including database behavior and edge cases. Keep test data isolated or clean up only the fixtures created for the task.
- When the feature is previewable, start the relevant development server as soon as there is something useful to test. Find the machine's actual LAN IP, verify the URL, and share it with the user so they can test from another device on the same Wi-Fi network. Use the existing LAN preview commands and boundaries in `AGENTS.md`.
- Incorporate the user's feedback and repeat verification. If the user asks to test or approve an intermediate version before proceeding, allow them that opportunity.

## Independent implementation review and delivery

- Ask a fresh sub-agent without conversation history to review the implementation. Provide the exact diff or commit, the approved requirements, relevant repository instructions, and concise verification context. Ask for prioritized findings with file and line references, concrete corrections, and an approval verdict.
- Resolve justified findings within the agreed scope, either directly or through explicitly scoped delegation. Have the reviewer verify material fixes and repeat relevant tests. Discuss remaining product decisions or material unresolved findings with the user.
- Commit the completed changes when requested or authorized by the user. Keep generated files and migrations consistent with the repository's rules.
- At completion, leave the relevant local development server running and include its verified LAN URL. Report the implemented behavior, meaningful decisions made, validation results, independent review verdict, commit identifiers when applicable, and remaining limitations or work the user explicitly deferred.
