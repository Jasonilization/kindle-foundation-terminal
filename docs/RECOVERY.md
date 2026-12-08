# Recovery

Nothing in this project writes the firmware partitions, `/opt`, or the Kindle content catalog.

## Access code

The code is hashed with PBKDF2-SHA256 (120,000 iterations) and a random salt. The recovery code shown once at setup is stored the same way. Neither is written in clear text.

If both are lost:

1. KUAL → Foundation Terminal → Request access-code reset.
2. KUAL → Confirm access-code reset.
3. Launch the terminal.

The confirm step copies `state/state.json` into `backups/` and writes `state/RESET_CONFIRMED`. The next launch clears the hash and returns to setup.

A factory reset of the Kindle is not required and is not part of this procedure.

## State

KUAL → Back up terminal state copies `state/state.json` into `backups/`. Restore copies the newest of those files back. A copy named `state-prerestore.json` is kept first.

## Screensavers

Install screensaver plates moves whatever is already in `/mnt/us/linkss/screensavers` to `/mnt/us/foundation-terminal/backups/screensavers` before copying plates. If Linkss is not installed, plates are only copied to `screensavers-ready/` and the Kindle’s own screensaver is left alone.

## Remove the terminal

Delete `/mnt/us/extensions/foundation_terminal` and, if you added it, `/mnt/us/documents/Foundation Terminal.sh`. Delete `/mnt/us/foundation-terminal` if you created it. Do not delete the Kindle `documents` folder itself.
