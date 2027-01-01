# Frifim product and interface design

This document records the working product decisions from the initial design discussions. Use it alongside the [interactive prototype](../mockups/README.md) when planning implementation. The prototype uses fictional data and demonstrates interfaces. Business rules, persistence, authorization, security and concurrent updates still need implementation design.

## Product scope

Frifim is a shared space to plan, manage, and coordinate life at home. Its motto is **Home life, sorted.** Source code is freely available, and the application supports self-hosting. The first production feature is monthly financial planning. Shared shopping lists are another planned core feature.

- Main navigation: Home, Finances, Shopping. The Home dashboard remains open to further design discussion.
- Calendar can be explored later. General tasks, meal planning and document storage are outside the initial scope.
- A future retrospective module could offer collaborative, freely named boards with columns and cards for any household topic. The board may represent any period chosen by its members, and has no mandatory completion status. Retrospectives are independent of finances.

## Household and account

- A person has one account and may belong to multiple households. Each household owns its shared data. The current household is visible and switchable in the header.
- Remember the last accessible household for each user. If it is unavailable, select an accessible household or present household setup.
- Initially, assume invited adult members share responsibility and have full access to the household. Granular roles and per-item privacy are deferred.
- The public entry is a compact, responsive homepage with the Frifim identity, motto, GitHub link and login form. Its theme and language settings are immediately accessible.
- Initial signup checks the date of birth in the browser, requests a verification link by email, then lets the verified recipient choose a display name or nickname, password, language and theme. The account creation form displays the verified email in a read-only username field for password managers. Households and invitations will be added later.
- For the initial adult-only beta, signup asks for the date of birth neutrally and checks the 18-year minimum in the browser. Discard the date immediately after checking and keep age information, including the result, out of the account model and storage. If the check fails, replace the signup form with a generic unavailable message and a link back to sign-in. Revisit age eligibility and assurance before admitting minors or opening public registration.
- The initial application supports independent accounts and open registration controlled by deployment configuration, disabled by default outside local development. Users verify their email before creating an account. A future hosted public beta needs a separate review of eligibility, registration policy and privacy requirements. The prototype simulates earlier onboarding concepts with fictional credentials.
- See [signup and account planning](../mockups/signup-notes.md) for the account data proposal, authentication guidance and privacy research. The initial implementation uses email verification, password-based sign-in, persistent revocable sessions and administrator-initiated password recovery.

## Finances

The goal is low-maintenance planning by month, using a cash-oriented budget. The main questions are expected income, expected outflows, remaining money, and which planned items require attention. Users should be able to review the plan without recording individual purchases.

### Monthly budget

- A month has its own budget items, values and review states. Previous months preserve their recorded budgets. The ordinary planning and review experience is one monthly screen.
- Each current-month item can be marked to continue into the following month. Monthly continuation is the sole initial recurrence model. Continuation controls are editable in the current month only.
- Each item has a name, type (income or expense), amount or percentage-of-income calculation, original currency, optional payment source, status, essential flag, continuation flag and optional observations.
- Observations are ordinary free text for payment instructions, due dates, estimates, fixed-value notes, ceilings and other context. Dedicated due-date, category, estimate/fixed-value and separate payment-method fields are deferred. The amount itself is sufficient for ordinary estimated or fixed costs.
- **Essential** marks the costs considered necessary for the household. It is an optional classification. The item shows an icon, not a repeated label. Both the essential and observations icons open a small explanatory dialog with an edit action.
- Payment sources have user-defined labels, such as Santander debit, Santander credit or PayPal. Identify credit cards and other sources so the interface can distinguish and group them. The current prototype shows planned subtotals by source and filters the item list by a selected source.
- The mobile table favors item, amount and status. Wider screens can reveal payment source and continuation. Item editing provides the remaining details.

### Multi-currency

Each item preserves its original currency and amount. Users may choose a supported currency; the model should accommodate currencies beyond the original USD, EUR and BRL examples. Each household has a default currency for new items and the initial summary. A separate display currency selects how the monthly income, expenses and surplus totals are presented. Only the aggregate amounts are converted in the current design. The currency selection, exchange-rate source, timing and historical-rate policy need implementation design. Prototype rates are illustrative.

### Review states

The current status set is predefined. A new item defaults to pending, and choosing a status is optional during creation. Finance settings explain each state with read-only descriptions; payment sources are editable there.

| Kind | States |
| --- | --- |
| Income | Received, received less, received more |
| Expense | Paid, paid less, paid more |
| Common | Pending, automatic, acknowledged, did not occur |

Received/paid states express a qualitative comparison to the budget. Automatic identifies a movement expected to happen automatically. Acknowledged captures items whose budget is understood and which require no individual confirmation. Did not occur marks a planned movement that was skipped or did not happen in that month. Preserve the distinction between that month’s review state and whether an item continues into the next month.

Questions around the exact status semantics, handling of edits to earlier or future months, percentage rounding, credit-card payment review and currency conversion are business rules to settle before implementation. The prototype is a starting point for those decisions.

Separate reserve balances, savings goal tracking, transaction histories, bank connections, financial retrospectives and detailed recurring schedules are outside the first finance implementation. A user may still budget a planned contribution or other outgoing amount as an ordinary item.

## Shopping

- A shopping list is a persistent named list whose current state is continuously updated, rather than a monthly or weekly historical record. The names Weekly shopping and Monthly shopping are user-chosen labels.
- A household can create multiple lists. Each list has a currency for optional prices and may include user-defined sections organized by supermarket aisle.
- Items can have an optional quantity, price, notes and reference photo, such as the preferred product packaging. Prices are independent of the financial budget.
- States: pending, purchased, skipped and not found. The primary checkbox gesture covers the common purchased/reopen action, with additional states available from item options. Resolved items move to the bottom of their own section.
- Reuse lists by reopening all items or individual items; offer duplication when a separate list is useful. A template library and a shopping-history feature are unnecessary in the initial scope.
- Shared lists and their item states should update across household members' devices. The exact concurrent update mechanism belongs to implementation planning.

The shopping interface, especially phone navigation and the presentation of multiple lists and sections, remains open to further design iteration. The current mockup demonstrates the intended feature set rather than a final layout.

## Visual identity

The application uses a modern, restrained interface that feels appropriate for everyday household administration. The approved brand colors and adjusted UI palette are:

| Role | Light | Dark |
| --- | --- | --- |
| Background | `#F6F7F9` | `#14141C` |
| Card/surface | `#FFFFFF` | `#1E1E28` |
| Primary text | `#161616` | `#FFFCF8` |
| Secondary text | `#5D626D` | `#A9A9B6` |
| Border | `#E2E4E9` | `#343442` |
| Primary accent | `#FF7624` | `#FF7624` |

Use dark text on the orange primary buttons for contrast. The dark theme takes inspiration from daisyUI Sunset; the light theme uses the neutral modern surface colors above. Both are intended as customized daisyUI themes if that library is adopted. The standalone mockup currently uses CSS custom properties with these values. Use the supplied light/dark Frifim logos and favicon in `mockups/assets/`.

- Design with Inter or a suitable system sans-serif fallback.
- Use a sidebar on larger desktops and bottom navigation on smaller screens. Make financial tables progressively reveal useful columns as space permits.
- Keep the theme control in the upper-right header. Support system, light and dark preferences.
- Support English (US), Portuguese (Brazil) and Spanish (Spain), using system/request language initially and an explicit per-user preference when supplied.
- Use concise labels, icons with accessible names and clear textual states. Provide explanations through focused dialogs. The user liked the prototype header and theme selector; dashboard and shopping layouts still need feedback.

## Prototype and implementation

See [mockups/README.md](../mockups/README.md) for how to run and view the screens. The mockups are separate from the Go app, using HTML, CSS and JavaScript for sample interactions. They are intentionally flexible and can be revised as planning progresses. Do not treat their sample figures, temporary client state or simulated form submission as production data contracts.
