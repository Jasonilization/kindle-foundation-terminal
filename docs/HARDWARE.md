# Kindle hardware

Target and test unit: Kindle Paperwhite, 11th generation, 2021. Device id 0x690 in FBInk. Codename Malbec, platform Bellatrix.

- Panel: 6.8 inch Carta, 1236×1648, 300 ppi. The terminal draws exactly that.
- Framebuffer: sysfs on current firmware often reports a padded stride (1248) and a doubled virtual height. Drawing uses the visible 1236×1648 and the stride from `/sys/class/graphics/fb0/stride` when writing `/dev/fb0` directly.
- Userspace: 32-bit ARM (armhf) on a 64-bit kernel. The shipped binary is `GOARCH=arm GOARM=7`.
- Touch: capacitive, typically `pt_mt` on an evdev node. The 32-bit `input_event` is 16 bytes. The reader looks up the handler in `/proc/bus/input/devices`.
- Waveforms: FBInk on this model accepts GC16, GL16, DU, A2, and several Kindle-specific modes. The terminal asks for GC16 on each new frame, or GL16 when partial refresh is selected in System. It does not animate by refreshing in a loop.
- Jailbreak: LanguageBreak or WinterBreak, depending on firmware. KUAL (coplate booklet) is the menu. On firmware where KUAL does not open, the Winterbreak scriptlet in `documents/` is the launcher. Neither path flashes firmware or edits files outside `/mnt/us`.
- Storage: the user store is `/mnt/us`. The extension, state, logs, and backups live there.
- Reader: books already in the Kindle library stay there. This program does not register itself as the system reader and does not write the content catalog.

Firmware strings observed in the field for this model run from the 5.16 line through 5.19.x. KUAL has failed to open for some people on later 5.19 builds; the scriptlet exists for that case.

## Frontlight

powerd owns the light, and so does the terminal's rail. The scale is the device's own, 0–24, and both values travel over LIPC:

```sh
lipc-get-prop     com.lab126.powerd flIntensity        # intensity, 0..24
lipc-get-prop -i  com.lab126.powerd currentAmberLevel  # warmth, warmth models only
lipc-set-prop     com.lab126.powerd flIntensity 18
lipc-set-prop     com.lab126.powerd currentAmberLevel 9
```

Writing backlight sysfs directly desynchronises the system reader's own slider, so the terminal does not do it. A device with no warm light answers nothing for `currentAmberLevel`, which the rail reads as "no warm light" and draws cold rather than as a broken number. On first launch the terminal inherits whatever level the device already has; from then on the saved steps are restored at start-up and pushed to powerd on every change, so a suspend and the Kindle's own brightness menu cannot lose them.

Warmth covers the 2021 Paperwhite Signature Edition. The basic Paperwhite 11 has no warm light and is otherwise identical.

An earlier optimized build was installed on the owner's PW5. The current revision still needs its on-device validation pass; actual stride, touch axis maximum, frontlight range, live battery/sysfs behaviour, and the selected FBInk path must be recorded from that unit rather than assumed.

## Panels other than the Paperwhite 11

The interface has one layout, drawn at 1236×1648. It is not re-laid-out per device; a finished frame is resampled to the panel the device reports, and raw touch reports are mapped back into design coordinates. That keeps one code path, one set of fonts and one set of hit targets for every Kindle, at the cost of a resample the design panel does not pay.

- Probe order: `SCP_ARCHIVE_PANEL` (for example `758x1024`), then `/sys/class/graphics/fb0/virtual_size`, then `FBIOGET_VSCREENINFO` on `/dev/fb0`. A failure falls back to the design panel, which is the Paperwhite 11 and therefore the common case.
- Published panel sizes the terminal can name: 600×800 (Kindle 1–3), 758×1024 (Kindle 4–5, Touch, Paperwhite 1–2), 824×1200 (DX), 1072×1448 (Voyage, Oasis 1, Paperwhite 3–4, Kindle 8–11), 1236×1648 (Paperwhite 11), 1264×1680 (Paperwhite 12, Oasis 2–3, Colorsoft), 1860×2480 (Scribe). A resolution not on that list still fits; it is simply unnamed in the status line.
- A smaller panel averages the source box that covers each destination pixel, so a 1236-wide page on a 758-wide panel keeps every stroke. A larger one interpolates. Both land as a plain gray frame, which is the only shape the panel path writes.
- Touch: a report that is within the panel's own pixel range is scaled by the ratio between the panel and the design size; the 4096 capacitive range common on this generation is scaled as it always was, which reaches the same place either way.
- Devices without a touchscreen (Kindle 1–5, DX) cannot drive the interface: the reader takes taps and the power key only. They are named here because the fit code path covers their panels, not because they are supported.
- To validate on another unit, record in this file: the panel the probe reads, whether the resampled frame is legible at that density, and the maximum value the touchscreen reports per axis.
