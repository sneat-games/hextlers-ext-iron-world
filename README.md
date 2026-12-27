# Iron World for Hextlers

The central desert becomes the board’s only iron mountain. It produces on a roll of **5**. Every other tile keeps its terrain and number.

Every player starts with one iron. Spend it to upgrade a settlement to a city or recruit a new knight. Both moves cost **one extra iron**. To earn more, build beside the iron mountain. Your settlements and cities collect iron when it produces. Promoting an existing knight costs no iron.

This optional [Hextlers](https://github.com/sneat-games/hextlers) pack requires Standard's `match.local@2` interface and can run alongside Farm. See the [rules](spec/features/iron-world/README.md), [manifest](pack/manifest.json), [Starlark policy](pack/iron.star) and [Lean model](pack/Iron.lean). The game selects reviewed revisions and owns all match debits.

## Verify changes

Run `bash check.sh` with Go 1.27.3, Lean 4.36.0 and Specs Core CLI 0.68.1. The checks exercise permissions, setup and callback behaviour. The model proves the success condition, rejection safety and single use of the permission slot. The game repository tests integrated board turns.

Contribute the updated specification, model, policy, pack revision and regression tests in a reviewed change. Licensed under [AGPL-3.0-only](LICENSE).
