# Paperwhite 11th generation

Target: Kindle Paperwhite, 11th generation, 2021. Device id 0x690 in FBInk. Codename Malbec, platform Bellatrix.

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
