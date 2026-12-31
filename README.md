# Iron World for Hextlers

With Iron World enabled, the desert becomes the board’s only iron mountain. Choosing a replacement base resource instead turns off Iron World. With Standard pack revision 13 it produces on **7**, before anyone checks hand limits. A settlement earns one iron. A city or metropolis earns two. A farm linked to the mountain adds one for its owner. No other tile pays on a seven.

If you hold seven cards and earn one iron, you now have eight. With no wall you must discard four. With one wall your limit is nine and you keep all eight.

When the host turns on **1 of each resource**, every player starts with one iron. Otherwise the hand holds no iron until the mountain pays, during placement or on a seven. Spend iron to upgrade a settlement to a city or recruit a new knight. Both moves cost **one extra iron**. To earn more, build beside the iron mountain. Your settlements and cities collect iron when it produces. Promoting an existing knight costs no iron.

This optional [Hextlers](https://github.com/sneat-games/hextlers) pack requires Standard's `match.local@2` interface and can run alongside Farm. See the [rules](spec/features/iron-world/README.md), [manifest](pack/manifest.json), [Starlark policy](pack/iron.star) and [Lean model](pack/Iron.lean). Standard sets the tile position and production number and applies payments. Games pinned to earlier rules use their original build for replay.

## Verify changes

Run `bash check.sh` with Go 1.27.3, Lean 4.36.0 and Specs Core CLI 0.68.1. The checks exercise permissions, setup and callback behaviour. The model proves the success condition, rejection safety and single use of the permission slot. The game repository tests integrated board turns.

Contribute the updated specification, model, policy, pack revision and regression tests in a reviewed change. Licensed under [AGPL-3.0-only](LICENSE).
