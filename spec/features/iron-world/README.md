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

Enable this optional module only with the Standard provider of `match.local@2`. The rules described here for placed boards require Standard pack revision 13 or a compatible successor. Earlier revisions of the same interface used a different token. Standard supplies resource lists beginning with wood, stone, brick and iron. For two, three or four seats (four by default), `setup` gives each seat one iron and adds one iron to the city and recruit costs. In a placed game Standard has the last word on the starting hand and removes this iron when the host does not choose **1 of each resource**. Preserve all other resource entries.

On boards with placement (the `opening` key exists, including zero), return exactly `{9: 3}`. Standard pack revision 13 initially puts the only iron mountain in the centre and assigns it a 7 with six probability dots. Standard then moves it to the selected desert position and resolves the other numbers. A replacement base resource on 5 disables Iron World. Legacy single-die boards without placement retain iron at zero-based tiles 3, 6, 12 and 15 and their original numbers.

On a placed board, resolve the event die where present. When the total is seven, pay iron to all eligible owners before computing any discard. Give one per adjacent settlement, two per adjacent city or metropolis and one extra per linked farm. Standard pays both units for its cities. In Cities & Knights, Standard pays one unit and the city provider adds the second for cities and metropolises because iron has no associated commodity. Give no commodity, other terrain production or extra active-player harvest. Standard computes discard counts once from the updated hands, including commodities, with existing wall protection. No further payout occurs on a discard, timeout or return to ordinary actions. Legacy single-die boards pay one iron per adjacent owner. Farm can add its own bonus. Iron World creates no new action and never pays income or debits a player itself. Standard filters the current menu by the full cost and the selected modules' permissions, then debits exactly once on acceptance.

For a ready slot, propose `allowed` for `city` and `recruit` if funded, otherwise `short`. All remaining kinds use the `other` class and pass the iron check even with no iron. Existing knight recruitment, promotion and habitation rules still apply. The isolated CLI permission check emits one `iron.allowed` event on success and consumes the slot. A shortage preserves a ready slot. A spent slot stays spent and the host skips the permission evaluation.

## Acceptance Criteria

### AC: iron

**Given** every action class, funding state and slot, **when** checking the model, **then** all twelve rows agree with the policy and slot contract, six ready rows invoke Starlark and four grant permission. A city or recruit with zero iron fails, both pass with one or more iron and an existing knight can be promoted without iron.

**Given** fresh vectors for two, three or four players, **when** setup runs, **then** the overlay, costs and balances match Lean and the other resources remain intact. Check a single centre overlay on placed boards and the original four overrides on unplaced boards. Neither branch edits terrain directly. Querying the menu, handling a roll or applying a Farm action must leave the iron balance unchanged in these callbacks. Verify each player's own balance independently. Integrated tile income and spending belong to the game tests.

**Given** the combined providers in the Hextlers game, **when** two players share the mountain, **then** verify both receive iron before either discards. Test a player moving from seven cards to eight with one iron and no wall discarding four. Test a player reaching ten cards with one wall discarding five. Check one iron for a settlement, two for a city or metropolis and one extra for a linked farm. No commodity or other terrain pays.

## Open Questions

How often does a seat without access to the iron mountain need to trade after spending its starting iron, or when it starts without iron?

---
*This document follows the https://specscore.org/feature-specification*
