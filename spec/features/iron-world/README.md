---
format: https://specscore.org/feature-specification
status: Implementing
---

# Feature: Iron World

> [SpecsCore.**Studio**](https://specscore.studio): | [Explore](https://specscore.studio/app/github.com/sneat-games/hextlers-ext-iron-world/spec/features/iron-world?op=explore) | [Edit](https://specscore.studio/app/github.com/sneat-games/hextlers-ext-iron-world/spec/features/iron-world?op=edit) | [Ask question](https://specscore.studio/app/github.com/sneat-games/hextlers-ext-iron-world/spec/features/iron-world?op=ask) | [Request change](https://specscore.studio/app/github.com/sneat-games/hextlers-ext-iron-world/spec/features/iron-world?op=request-change) |
**Status:** Implementing
**Source Ideas:** —

## Summary

Add iron terrain and charge one iron for cities and new knights.

## Problem

A player who spends the last iron on a city needs another source before recruiting a knight. Other actions must remain available when their own requirements are met.

## Behavior

#### REQ: iron

Enable this optional module only with the Standard provider of `match.local@2`. Standard supplies resource lists beginning with wood, stone, brick and iron. For two, three or four seats (four by default), give each seat one iron at setup and add one iron to the city and recruit costs. Preserve all other resource entries.

On boards with placement (the `opening` key exists, including zero), return exactly `{9: 3}`. Standard replaces the central desert with the only iron mountain and sets its production number to 5. All other tiles stay unchanged. Legacy single-die boards without placement retain iron at zero-based tiles 3, 6, 12 and 15 and their original numbers.

The host pays each adjacent habitation according to its production rules. Legacy single-die boards pay one iron per adjacent owner. Farm can add its own bonus. Iron World creates no new action and never pays income or debits a player itself. Standard filters the current menu by the full cost and the selected modules' permissions, then debits exactly once on acceptance.

For a ready slot, propose `allowed` for `city` and `recruit` if funded, otherwise `short`. All remaining kinds use the `other` class and pass the iron check even with no iron. Existing knight recruitment, promotion and habitation rules still apply. The isolated CLI permission check emits one `iron.allowed` event on success and consumes the slot. A shortage preserves a ready slot. A spent slot stays spent and the host skips the permission evaluation.

## Acceptance Criteria

### AC: iron

**Given** every action class, funding state and slot, **when** checking the model, **then** all twelve rows agree with the policy and slot contract, six ready rows invoke Starlark and four grant permission. A city or recruit with zero iron fails, both pass with one or more iron and an existing knight can be promoted without iron.

**Given** fresh vectors for two, three or four players, **when** setup runs, **then** the overlay, costs and balances match Lean and the other resources remain intact. Check a single centre overlay on placed boards and the original four overrides on unplaced boards. Neither branch edits terrain directly. Querying the menu, handling a roll or applying a Farm action must leave the iron balance unchanged in these callbacks. Verify each player's own balance independently. Integrated tile income and spending belong to the game tests.

## Open Questions

How often does a seat without access to the centre need to trade after spending its starting iron?

---
*This document follows the https://specscore.org/feature-specification*
