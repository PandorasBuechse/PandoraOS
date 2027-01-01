# PANDORA//OS

**Free firmware for the Caddx Ascent VRX Pro, the BETAFPV P1 HD VRX, P1 VRX Nano and VR04 HD, and the Ascent Lite and Lite+ air units.** Built on [fpvOS](https://github.com/gehee/fpvOS) by gehee. Without fpvOS there would be no PandoraOS.

🇩🇪 **[Deutsche README](README.md)** · 🌐 **[Website](https://pandorasbuechse.github.io/PandoraOS/en/)** · 🪄 **[Patcher for Windows](https://github.com/PandorasBuechse/PandoraOS/releases/latest/download/PandoraOS-Patcher.exe)** · 🐼 **[Instead of a coffee: WWF](https://donate.panda.org/)**

Current: **release 2.1** (1 January 2027) with **PandoraOS 2.1** (VRX Pro, Ascent Goggles, P1 HD VRX, P1 VRX Nano, VR04 HD), **PandoraOS Air 1.14** (Ascent Lite and Lite+) and **Patcher 2.1**. What is new [as a video](https://youtu.be/PGVS9tNbAO4) (6:31).

<a id="beta"></a>
<details>
<summary><picture><img src="docs/media/beta-buechse-en.png" alt="A closed neon box with two eyes looking out from under the lid. Next to it: Beta, box closed, sensible" width="640"></picture><br><b>Beta: more devices</b> (click to open)</summary>

Everything still being tested is in here. The VRX Pro, P1 HD VRX, P1 VRX Nano, VR04 HD (not the Pro), Ascent Goggles, Ascent Lite+ and Ascent Lite are in the normal version, for those you can leave the box closed.

> **⚠ The beta isn’t finished.** In the worst case your device won’t start again and is bricked. You do this at your own risk.

> **⚠ P1 AIO, SteadyDigital, Draco VRX and VR04 HD Pro: PandoraOS has never run on a real device.** All of it has only been checked on a PC. Your device can break for good, and then there may be no way back either. Only install it if you can write the device off.

#### What does beta mean?

The packages for these devices have been checked on a PC, but testing on real devices is still missing, partly or completely. That’s why the patcher only shows them when you turn on the beta switch. They have the same version number as the normal version. It’s the device that is beta, not the number.

On **all devices but the VRX Pro** the internal memory gets written. If that goes wrong, the device can be dead. Only try it there if you can live with that.

**[⬇ Patcher 2.1](https://github.com/PandorasBuechse/PandoraOS/releases/download/v2.1/PandoraOS-Patcher.exe)** · [Release page](https://github.com/PandorasBuechse/PandoraOS/releases/tag/v2.1) · [Discord](https://discord.gg/VGj9Cy5uRA)

#### New devices, never tried on a real one

> **⚠ PandoraOS has never run on a real Skyzone SteadyDigital, HGLRC Draco VRX or BETAFPV VR04 HD Pro.** I don’t own any of them. All of it was only checked on a PC, in simulated devices. On Caddx Ascent Goggles it has run on two real pairs so far and hasn’t been tested much there. Your device can break for good. You do this at your own risk. If you can’t afford to lose it, wait until others have reported back.
>
> Use external power for the whole process, not a battery that is nearly empty, and don’t unplug anything. If the power goes at the moment the device switches to the other firmware, it may never start again.

- **Skyzone SteadyDigital**: installed over USB, the original firmware stays on the device in a second place. The device has only one boot record, and every switch rewrites it: once when installing, once when going back, twice with every update. If the power fails right then, the device is dead and the patcher can’t bring it back.
- **HGLRC Draco VRX**: the same as the SteadyDigital, with the same weak spot. fpvOS itself has only run on one that we know of, with the original firmware `HGLRC_VRXPro_V2.0.0B07`. We know of nobody who has tried it with another version.
- **SteadyDigital and Draco look the same to the PC** while the original firmware is on them. Check in the patcher that you’ve picked the right one. HDMI is 720p or 1080p at 50 or 60 Hz.
- **Known fault on SteadyDigital and Draco**: if the system in the package arrives damaged, the device starts its USB rescue, but that refuses every new package. From there, go back to the original firmware with the patcher and install again.
- **BETAFPV VR04 HD Pro**: riskier than the VR04 HD. From the original firmware it is installed in two steps, and the screen stays black between them. Don’t unplug it then, the patcher carries on by itself. If it stops there, start the installation again. The goggles don’t warn you when their battery runs low here either.
- **Pick the right VR04.** The VR04 HD (not the Pro) is no longer a beta and is in the list without the beta switch. With the package for the other goggles the screen stays black.
- **Caddx Ascent Goggles**: **⚠ Ascent Goggles: the power must not fail while installing.** If it does, the goggles can be bricked. The way back to the Caddx firmware has worked for one tester on real goggles so far, otherwise it was only checked on simulated devices. The goggles must run exactly Caddx 18.21.10. You need the patcher for Windows, a USB connection (there is no USB port on the outside, you have to open the goggles and fit one) and external power. Since 2.0.1 you no longer need the beta switch for it.
- **Back to the original firmware** (all but the Ascent Goggles): connect the device over USB, pick it in the patcher and choose the way back to the original firmware. The patcher starts the copy that is still on the device. If that copy is damaged, there is no way back.

The package for the P1 Air Unit still comes from [1.12.5 Beta 2](https://github.com/PandorasBuechse/PandoraOS/releases/tag/v1.12.5-beta2). What is new in 1.12.6 is [further down](#new-1126).

#### In since 1.12.5 Beta 3

- **VRX crash through the gallery**: pressing Back on the live picture opens the gallery. It needs about 40 MB of memory, but the P1 HD VRX only has about 15 MB free while it shows live video. In a tester’s logs the VRX software ended three times after that, and once the picture stayed frozen. That was very likely the cause. The VRX now checks the memory first. If there isn’t enough, the live picture stays and “GALLERY: NOT ENOUGH MEMORY” shows up at the bottom for a moment. The same goes for the crash replay. On the P1 HD VRX this means the gallery practically no longer opens, even without live video. You can watch your recordings on a PC from the card. The Ascent VRX (not the Pro) gets the same protection. The VRX Pro has enough free memory, so the gallery opens there as before.
- **Temperature in every HUD style**: ARENA, ARENA FULL, JET, ANALOG and SQUAD now show it too. Some styles only show the hottest part: air unit, VRX or flight controller.
- **ARENA on the P1**: latency and its bar are right now. Before, there was no number and the bar was always full.

What was new for the VRX Pro and the Ascent Lite+ in the betas is now in the normal version [1.12.5](#new-1125). The fix for connecting after power-on doesn’t apply to the P1 HD VRX, the Ascent VRX (not the Pro) and the Nexus, they still had their previous radio firmware there. With 1.12.6 the P1 HD VRX, the P1 VRX Nano and the Ascent VRX (not the Pro) have it too.

#### In since 1.12.5 Beta 2

- **Ascent Lite without the plus**: the Lite+ package is meant for it too. Two people have now flown a real Lite with a VRX Pro running PandoraOS, one with Air 1.14, the other with the Caddx firmware on the air unit.
- **BETAFPV P1 AIO**: **installing is locked since 1.12.8** until the way back has been tested on a real board. Going back to BETAFPV still works. About the beta so far: it needs BETAFPV firmware 2.1.2, with any other the patcher stops. If you have changed the board’s password, it asks for it. The original firmware stays on the board, and the patcher starts PandoraOS as a trial first before making it permanent.
- **Caddx Nexus X5/X5S**: the first version for this AIO, with its own package of Air 1.14. It needs Caddx firmware 18.21.17 or 18.21.18. Only the video transmitter gets written, the patcher just reads the flight controller. Betaflight and your settings there stay as they are. The package isn’t available right now. It did install on a real X5S, but it never connected to the VRX. A new version is being tested.
- **P1 HD VRX and Ascent VRX (not the Pro)**: if the link drops after a live picture, the screen now says “Searching for air unit …”. Until now it stayed black. The log has more in it for finding faults.
- **Safer update for the Ascent VRX (not the Pro)**: it has only one copy of its kernel and device tree. Until now every update rewrote both, and a power failure at that moment could brick it. Now they’re left alone if nothing in them has changed. The first installation, the way back and the update from Beta 1 still write them, so the power must not fail there.
- **Protection with OpenIPC**: if OpenIPC is running on a Caddx air unit or the P1 AIO, the patcher and the phone app write nothing. Go back to the original firmware with OpenIPC’s own tool first. Otherwise the original firmware that’s still on the device could be overwritten.
- **One game at a time**: the trick counter and races no longer run together. Switch one on and the other goes off, and the VRX tells you on screen.
- **Fixed from Beta 1**: the arming animation no longer covers the clock, the recording sign and warnings. If there’s already a warning on screen, it doesn’t play at all. When you change the accent with TORONTOFPV, the VRX prepares the style’s pictures bit by bit instead of all at once.
- **Game Boy emulator**: rebuilt because of a licence, and it hasn’t run on a VRX yet.
- **Source code**: the source code of the free programs comes with the release.

#### Known bug

**P1 VRX Nano stops responding after the air unit is disconnected**: for one tester nothing worked for several minutes after disconnecting the air unit, not even the menu. Then the VRX restarted. That was with an earlier test version. The cause is unknown, so it can happen with this beta as well. If you get it too, please send me the log.

#### In since 1.12.5 Beta 1

- **HUD style TORONTOFPV**: comic look in white, grey, black and pink, with hearts for the battery. The first time you arm with a battery, a heart bursts and ARMED! jumps out. You’ll find it under HUD//ALERTS › HUD Style and in the patcher. It switches the accent to EXPLODING HEART, and your old colour comes back when you pick another style.
- **HUD on the P1 and Ascent VRX**: drawing takes less computing time, with the other styles too.
- **Patcher**: it now takes the radio values for the VRX Pro from the original Caddx firmware on your PC. The finished image stays the same.

#### In since the 1.12.4 beta

- **Stutter**: One cause is found and fixed. After short radio disturbances the air unit stopped the picture too early, and it then stood still for 70 to 250 ms. For this you need the beta on the VRX and Air 1.13 or newer on the air unit. There can be other causes too.
- **Air 1.13**: after a signal loss the picture comes back without the half-second wait, and in the dark the camera uses a shorter exposure. That goes for Air 1.14 too.
- **French**: the VRX and the patcher now speak seven languages. The VRX asks at the first start, with English preselected. A language you’ve already picked stays. The subtitles next to recordings (.srt) are in your language too.
- **Colour scheme EXPLODING HEART**: pink, white, grey and black, under SCREEN//LOOK › Accent.
- **Smoothing STEADY**: a third choice under SIGNAL › Smoothing (profile CUSTOM), still experimental: fewer jumps in the picture for about 7 ms more latency. ON stays the default.
- **Menu**: moving over a row no longer changes it. Before, Camera Tilt lost its AUTO that way.

The rest is in the [changelog](CHANGELOG.md) (German).

#### Which devices, and what has already run?

As of 1 January 2027. “Has run” only lists what worked on real devices, mine or a tester’s. 1.12.6 itself has run on the VRX Pro, the P1 VRX Nano and the VR04 HD so far, for the others it has only been checked on a PC. Air 1.14 has run on several Ascent Lite+ and on one Ascent Lite without the plus.

| Device | Has run | Still open |
|---|---|---|
| **Caddx Ascent VRX Pro** | With the test version 2.0 was made from, two short flights with an Ascent Lite+ (Air 1.14), 0 of 4180 pictures lost. With 1.12.6 two short flights with an Ascent Lite+ (Air 1.14), the longer one 31 s and up to 15 m away. With 1.12.5 a tester flew three times, up to 130 m away and up to 2:50 minutes long. According to the flight reports no picture was lost in any of these flights. PAL was first confirmed by Arrrghmage (31 December 2026). Installing, recordings and the menu worked too | Farther than 130 m, and long flights with 1.12.6. |
| **Caddx Ascent Lite+** | Air 1.14 with the VRX Pro, the P1 VRX Nano and the Ascent Goggles. Installing over USB worked, and so did the update over the radio | Long range, and the way back to Caddx from Air 1.14. |
| **Caddx Ascent Lite without the plus** (without the beta switch since 1.12.6) | Two people have flown it, both with a VRX Pro running PandoraOS: one with Air 1.14, the other with the Caddx firmware on the air unit. With Air 1.14 the log shows no picture lost in flights of up to 58 s. It has also run with the Ascent Goggles | Long flights, long range and the way back to Caddx. Leave the Ascent Lite+ selected on the right in the patcher, the package is the same. 100 mW at most, the Lite can’t do more. |
| **BETAFPV P1 HD VRX** (without the beta switch since 1.12.7) | Analog reception first ran for NYTROPUKE (30 December 2026). The package is the same as for the P1 VRX Nano, the patcher can’t tell the two apart. | Long range and long flights. |
| **BETAFPV P1 VRX Nano** (without the beta switch since 1.12.7) | One tester reports a flight: fluid, a bit noisy in low light. With 1.12.6 on the bench: installing with the patcher, menu, about 10 minutes of live picture in 1080p60 with an Ascent Lite+ (Air 1.14) at 25 mW, 35,199 pictures, none of them lost in the decoder, recordings fine. After the link dropped once, the picture came back. One tester reports that PandoraOS runs well on it (1.12.5 Beta 1). With 1.12.5 Beta 3 the same tester reported a test flight with INAV and an Ascent Lite+ (Air 1.14), and INAV’s OSD was on screen (BFHDCOMPAT). Analog reception first ran for MarioFPV (26 December 2026), on 28 December in flight too. Reported: single dots on strong blue and short snow when the signal drops | Long range. The chip got up to 84.5 °C on the bench. And a bug from an earlier test version with an unknown cause: after the air unit was disconnected, the VRX didn’t respond for several minutes. |
| **BETAFPV VR04 HD** (no beta switch since 2.0) | With 1.12.6 on one real pair of goggles: installing, restarting, menus, buttons, brightness, binding with an Ascent Lite, a smooth live picture and recording. The recordings could be watched and downloaded in the browser, with telemetry, and read from the SD card on a PC. About 10 minutes without a crash. Analog first ran for ShadowM3 (31 December 2026, in flight, test version 2.0.3-h1), with 30 instead of 60 fields per second. | There is no report yet on the way back to the original firmware. 2.1 itself hasn’t run on one yet. Playing recordings in the goggles doesn’t work, they don’t have enough memory for that. Before installing, the goggles have to be on BETAFPV version 2.0.6, 2.0.8 or 2.1.3. Only for the VR04 HD, not the Pro. With the package for the other goggles the screen stays black. The goggles don’t warn you when their battery runs low. |
| **BETAFPV P1 Air Unit** (beta only) | Nothing, no feedback yet | Everything. Only with the camera SC231AI (board marked SMX-231). If yours says M25007, don’t install it. |
| **Caddx Ascent VRX (not the Pro)** (beta only) | With an Ascent Lite (Air 1.14) about 7 minutes in 1080p60, 1 picture lost, 68 °C. | It stays on 1.12.6, because we have no tests of 2.x on a real device. If you have one and want to test, get in touch on Discord. Whether recordings play on the device hasn’t been reported yet. If the power fails during the first installation, the update from Beta 1 or the way back, it may not start again. |
| **BETAFPV P1 AIO** (beta only) | Nothing, never on a real device. Installing is locked since 1.12.8. | Everything. Made for the camera SC231AI, nobody has tried it with the NT99235. |
| **Caddx Nexus X5/X5S** (beta only) | Installed on a real X5S, but no connection | Everything. No package available right now, a new version is being tested. |
| **Skyzone SteadyDigital** (beta only) | Nothing, never on a real device | Everything. If the power fails while the firmware is being switched, the device is dead. |
| **HGLRC Draco VRX** (beta only) | Nothing, never on a real device | Everything. The same weak spot as the SteadyDigital. |
| **BETAFPV VR04 HD Pro** (beta only) | Nothing, never on a real device | Everything. Riskier than the VR04 HD, because it is installed in two steps. |
| **Caddx Ascent Goggles** | Test versions on two real pairs. With an early test version one tester flew 27 times with an Ascent Lite+ (Air 1.14), 24 flights without losing a picture, up to 53 m away. With the version that 2.0.1 was made from, one tester did the guided test: 5 of 5 steps good, 18,024 pictures decoded, none dropped, plus a flight indoors. Analog first ran for Wandwuff (31 December 2026, test version 2.0.2-g1). | **⚠ Ascent Goggles: the power must not fail while installing.** If it does, the goggles can be bricked. The way back to the Caddx firmware has worked for one tester on real goggles so far, otherwise it was only checked on simulated devices. Long range. With race gates the HUD draws slowly, the live picture keeps running. The goggles show their battery voltage about 0.2 to 0.3 V too high, so the warning comes too late. |

#### How to get the beta

1. **Download the patcher:** Get [PandoraOS-Patcher.exe](https://github.com/PandorasBuechse/PandoraOS/releases/download/v2.1/PandoraOS-Patcher.exe) and start it. The SteadyDigital, Draco VRX, VR04 and Ascent Goggles only work with the patcher on a PC, not with the phone app.
2. **Pick your language:** Top right: English, German, French, Spanish, Italian, Chinese or Japanese.
3. **Flip the beta switch:** The big switch is under **More options** and is off by default. Once the box opens, you see the devices that are still being tested, and older versions.
4. **VRX:** Pick your device on the left, then the version: 2.1 for the VRX Pro, the Ascent Goggles, P1 HD VRX, P1 VRX Nano and VR04 HD, 1.12.6 for all others (only listed with the beta switch). **P1 HD VRX, P1 VRX Nano, Ascent VRX (not the Pro), SteadyDigital, Draco VRX, VR04 and Ascent Goggles:** install over USB and keep the unit on external power the whole time. **VRX Pro:** patch the SD card. Everything on the card is erased, the patcher offers a backup first.
5. **Air unit:** **Ascent Lite+ and Lite:** if Air 1.14 is already on it, there’s nothing to do. From Air 1.12 on, the VRX offers the update to 1.14 over the radio. For anything older, or if you want the new radio firmware too, pick version 2.0 on the right in the patcher, click **Version from GitHub** and flash it by USB. **P1 Air Unit:** pick it on the right with version 1.12.5 Beta 2 (the list says `1.12.4 (v1.12.5-beta2)`) and install over USB. Its package is the same as in Beta 1, so it’s still called PandoraOS-1.12.4-P1-Air. **P1 AIO:** installing is locked since 1.12.8. **Nexus X5/X5S:** there is no package to install right now. The old one never connected, a new version is being tested.
6. **Check and test:** The menu row “Version” should say `2.1` (Ascent VRX (not the Pro), SteadyDigital, Draco VRX and VR04 HD Pro: `1.12.6`), and with the Ascent Lite+, Lite and Nexus INFO › Air App says `pandora-1.14`. Then props off first, with a fan in front of the VRX and air unit (the Ascent Goggles and the VR04 HD have one built in): does it connect, is the picture there, does it come back after you power-cycle the air unit, do the menu and recording work? Don’t skip the fan, an Ascent Lite+ got to 86 °C without good airflow. After that fly close and low, over open ground.

![The beta switch in the patcher: an open box with neon drones](docs/media/beta-schalter-en.jpg)

![The patcher with the beta switched on: VRX on the left, air unit on the right](docs/media/patcher-neu-en.jpg)

#### How to go back

- **Ascent Lite**: click **Back to Caddx firmware** on the right. If that is Caddx 18.21.17 or newer, the air unit then only takes Air 1.14, no longer 1.12 or 1.13.
- **BETAFPV P1, VR04 HD and VR04 HD Pro**: under “More for this device” click **Back to BETAFPV firmware**. The original firmware stays on the device when you install PandoraOS. There is no report from a real VR04 HD on this way back yet.
- **BETAFPV P1 AIO**: as with the P1, click **Back to BETAFPV firmware** under “More for this device”. That should work as long as the board still shows up over USB. Nobody has tried it yet.
- **Ascent VRX (not the Pro)**: under “More for this device” click **Back to Caddx firmware**. The power must not fail here either, and this way back has never run on a real unit.
- **Caddx Nexus X5/X5S**: under “More for this device” click **Back to Caddx firmware**. If that doesn’t work, there’s also **Rescue: write the Caddx firmware again**. Both need the USB connection and have never run on a real device.
- **SteadyDigital and Draco VRX**: under “More for this device” click **Back to the stock firmware**. The patcher starts the copy that is still on the device. If that copy is damaged, there is no way back. If the power fails while it does this, the device is dead.
- **Ascent Goggles**: under “More for this device” click **Back to Caddx firmware**. The patcher needs Caddx’s firmware 18.21.10 for that, and the power must not fail. This has worked once on real goggles.

Turn the beta switch off again and the patcher only shows the normal version and its devices.

#### Something’s broken? Or all good?

Tell me on [Discord](https://discord.gg/VGj9Cy5uRA), please with a log, also if everything worked. Click **Fetch logs & flight reports** in the patcher, then send the newest `PandoraOS_<date>.log` from `Documents\PandoraOS-Logs`. Good to know: which device, which profile, how far away, and roughly when it happened.

Logs from the beta have no GPS position in them. Logs from older versions can, so delete the line `finder: last GPS position` first. Flight reports, .srt and .gpx files do contain positions, I don’t need those.

If a device stops responding after the installation: leave the power on and tell me on Discord.

</details>

<a id="new-1128"></a>
## New in 2.1

Released on 1 January 2027. 2.1 comes out for five receivers: Caddx Ascent VRX Pro and Ascent Goggles, BETAFPV P1 HD VRX, P1 VRX Nano and VR04 HD. Analog reception is now on all five. The VRX Pro comes from 2.0, the P1 and the Ascent Goggles from 2.0.1, the VR04 HD from 1.12.6. The air units stay on Air 1.14. The Ascent VRX (not the Pro), SteadyDigital, Draco VRX and VR04 HD Pro stay on 1.12.6. Much of it has only run on a PC and not on a real device yet, each item says so.

### Analog on all five receivers

- **New here:** the Ascent Goggles and the VR04 HD. On the Ascent Goggles and the VR04 HD analog ran on real devices with earlier test versions.
- **Fixed antenna:** with antenna A or B instead of AUTO the picture jumped sideways and showed wrong colours. The bug is in 2.0 and 2.0.1 too. Leave the antenna on AUTO there until you have installed 2.1. (only checked on a PC so far)
- **White Letters** (new, off by default): meant to reduce the snow on white OSD letters. It is in the menu under VIDEO SYSTEM with analog. (only checked on a PC)
- **Single black and white dots** on a good signal should be almost gone. In the measurement 4 instead of 34 per field were left with PAL. A weak signal still has them. (measured only on a PC; in flight with a test version on the Ascent Goggles, Wandwuff saw fewer of them)
- **PAL:** white letters have less snow. This step changes nothing with NTSC. (only checked on a PC)
- **PAL on the VRX Pro** was first confirmed by Arrrghmage on 31 December 2026, still with 2.0.1.
- **Recording** in analog works on the VRX Pro and the Ascent Goggles. The P1 HD VRX, the P1 VRX Nano and the VR04 HD only record digital.
- **The quad’s voltage:** when it didn’t arrive for 3 seconds, the HUD showed the VRX’s voltage instead, and the curves in the TELEMETRY style started again. Now the last value stays for up to 10 seconds with a “?”, after that it says “-.--”. (only checked on a PC)
- **Switching to analog:** if the second try fails too, the VRX goes back to HD with a message. (only checked on a PC)
- **Three bugs** in how parts of the program work together are fixed. That also removes a crash seen in the test. (only checked on a PC)

### VRX Pro

- **Breakup Style GLITCH:** the style let too much data wait in the air unit, so the picture could arrive late. It now leaves more room and backs off at once when the link gets weaker. I tested it in flight myself.
- **VRX menu on the PC:** the Event Center in the Windows patcher can read and change some of the VRX settings. Turn on “Remote Menu” on the VRX under INFO//WI-FI, the code is right below it. It is off from the factory. Changes only work while the quad is disarmed. Turn Remote Menu and WiFi off again before you fly if you don’t need them. I tested an earlier state myself: once it stuttered and lost the connection, the second time it worked.
- **Weak WiFi:** if the connection can’t carry the live picture, the picture pauses and the menu goes first. If the VRX is stuck at the slowest rate despite a good signal, it reconnects while on the ground. (only checked on a PC)
- **Analog:** Auto Record now works without a flight timer in the OSD, the VRX reads from the picture whether the quad is armed. With a steady weak signal more detail stays in the picture. You can hear and record the sound of a video transmitter with a microphone over HDMI, it is off from the factory. (only checked on a PC)
- **Analog, receive only:** in analog the VRX no longer sends anything. Before, it could answer a digital air unit nearby on its start channel. (only checked on a PC)
- **AR games:** the object warning rests while an AR game is on. I tested it myself.
- **AR courses:** you can choose the start height (AUTO, 1, 2 or 3 m). A saved course and its best lap are still there after switching off. (only checked on a PC)

### P1 HD VRX and P1 VRX Nano

- **Analog:** less snow on white letters. Less radio data should go missing in the first seconds after switching. (only checked on a PC)
- **Digital:** the VRX stays at 20 MHz bandwidth at most until the air unit has shown that it can do 40 MHz. (only checked on a PC)
- **Menu:** the new menu of the VRX Pro is now here and on the VR04 HD and the Ascent Goggles too, ANALOG is on the page SIGNAL. What the device can’t do is no longer in the menu. Menu and gallery need less computing time. (only checked on a PC)

### On all five receivers

- **HUD style TORONTOFPV:** a new style replaces the old one, closer to what TorontoFPV flies. The battery is now a pill at the top centre with small bolts from the warning on, and the radio’s RSSI is above the link. (only checked on a PC)
- **UI Scaling** now ends at 1.5, above that there was no room for too many values. Up to 1.5 nothing runs out of the picture or over each other in the HUD styles any more. (only checked on a PC)
- **VRX battery warning:** it is now in the picture in every HUD style, with ARENA and ARENA FULL there was only the sound before. White letters on red and black on yellow, so it is easier to read. (only checked on a PC)
- **VRX battery:** you can set the number of cells (2S, 3S, 4S, 6S) or leave it on AUTO, and choose LiPo or Li-Ion. I tested 2S and 3S on the VRX Pro myself. For the VR04 HD the battery reading and warning are not confirmed.
- **Picture:** damaged parts of a picture no longer go into the decoder. After a dropout the picture is back after about 1.5 seconds, even if it arrives unevenly. (only checked on a PC)
- **Flight report:** it no longer picks up a wrong distance right after arming. (only checked on a PC)
- **Radio settings** that restart the radio are locked in flight and while recording. (only checked on a PC)

### Patcher

- **Installing survives short dropouts:** if the program doesn’t answer the page once, the installation no longer stops. If the program really is closed, the page now says so in plain words instead of “Failed to fetch”. Skippy31 reported the bug. (only checked on a PC)

### Who had analog running first

- **VRX Pro:** Zedsispeho, 26 December 2026
- **P1 VRX Nano:** MarioFPV, 26 December 2026, in flight on 28 December
- **P1 HD VRX:** NYTROPUKE, 30 December 2026
- **Ascent Goggles:** Wandwuff, 31 December 2026, with the test version 2.0.2-g1
- **VR04 HD:** ShadowM3, 31 December 2026, in flight, with the test version 2.0.3-h1

### BETAFPV P1 AIO with fpvOS on the VRX Pro

- A P1 AIO with current fpvOS works with PandoraOS on the VRX Pro: smooth picture, right colours, OSD there. Confirmed by Arrrghmage on 31 December 2026, with 2.0.1 on the VRX Pro.
- This is not PandoraOS on the AIO. PandoraOS has not run on any P1 AIO yet, and installing it stays locked in the patcher.

### Known issues and please note

- **Voltage in analog:** On the VRX Pro our HUD often doesn't show the drone's battery voltage in analog and shows `-.--` instead. The battery field can also cover numbers in the drone's picture. Go by your drone's own OSD.
- **P1 VRX Nano V2.3:** on one Nano of this revision the screen stays black with our latest test versions, on another Nano PandoraOS runs. We are still looking for the cause. If yours stays black, you can go back to BETAFPV with the P1 Maintenance Tool.
- **Ascent VRX (not the Pro):** stays on 1.12.6, because we have no tests of 2.x on a real device. If you have one and want to test, get in touch on Discord.
- **Nearly empty VRX battery at power-on:** with the cells on AUTO the warning can then come later than before. Set the number of cells of your battery yourself.
- **Nexus X5/X5S:** the old package is gone. It did install on a real X5S, but it never connected to the VRX. A new version is being tested.
- **Analog on the VR04 HD:** in the test flight with NTSC the goggles showed only 30 of the 60 fields per second, so movement is less smooth there. Changes from bright to dark looked bad too.
- **Analog on the Ascent Goggles:** Here, too, only 30 instead of 60 fields per second were shown in the tests with NTSC. With strong interference the picture still stutters a bit.
- **Power while installing:** it must not fail, or the device may never start again. Use a full battery or a power supply and leave power and USB connected until the patcher is done.
- **Ascent Goggles:** there is no USB port on the outside. You have to open the goggles and fit one. For the first installation they must run exactly Caddx 18.21.10.
- **Fan:** put a fan in front of the VRX and the air unit while installing and testing on the bench, they get very hot otherwise. The Ascent Goggles and the VR04 HD have one built in, keep the air vents clear.

### Thanks

**MarioFPV** is an outstanding tester. Without all the tests, recordings and logs from the P1 VRX Nano there would be no analog reception on it.

Thanks to Zedsispeho, NYTROPUKE, Wandwuff, Skippy31, ShadowM3 and Arrrghmage for testing, to TorontoFPV for the style and to Phosporite for ideas. The analog reception is built on AnalogAscention by abdukir.

## New in 2.0

**2.0.1:** Analog on the P1 HD VRX and P1 VRX Nano was improved. The Ascent Goggles now work without the beta switch. The VRX Pro stays at 2.0.

<a href="https://youtu.be/PGVS9tNbAO4"><img src="docs/media/promo-20-play.jpg" alt="Video: what is new in PandoraOS 2.0" width="560"></a>

The main additions are analog reception, 13 AR games, home WiFi and new menus. Most of it is only on the VRX Pro. The P1 HD VRX and P1 VRX Nano get analog reception.

### Digital HUD in analog mode

On the **VRX Pro** the PandoraOS HUD styles also sit on top of the analog picture. The VRX reads the Betaflight OSD that the flight controller writes into the picture. The HUD style draws its own horizon from the bar in that OSD, and the bar disappears.

| Before: only the flight controller’s OSD | After: HUD style FIGHTER JET on the VRX Pro |
|---|---|
| ![Before: only the flight controller’s OSD](docs/media/analog-vorher.jpg) | ![After: HUD style FIGHTER JET on the VRX Pro](docs/media/analog-nachher.jpg) |

Made-up test picture from the PC, not a recording of a flight.

- Artificial Horizon has to be on in Betaflight Configurator under OSD.
- While the bar can’t be read for certain, it is back in the picture. With “Horizon” on PICTURE it always stays.
- In ANALOG the VRX in 2.0 only knows that the quad is armed from a flight timer in the OSD.

### Analog reception *(experimental)*

The **VRX Pro**, the **P1 HD VRX** and the **P1 VRX Nano** now receive normal analog 5.8 GHz video, without extra hardware. You pick it in the menu. The reception is built on [AnalogAscention](https://github.com/abdukir/AnalogAscention) by abdukir.

- **Switching it on, VRX Pro:** menu, page SIGNAL, ANALOG, OK and OK again. On the P1 the choice is in the VIDEO SYSTEM tab in 2.0, since 2.1 in the new menu as on the VRX Pro. There is no picture for about 15 seconds while it switches.
- **You set band and channel yourself.** There is no channel search. Without a transmitter you see snow.
- **From then on the VRX always starts in ANALOG**, also after you switch it off and on.
- **Back to digital:** in the menu, or hold BACK for 5 seconds (works without a picture too), or hold BACK while switching on.
- **Changed radio settings while in ANALOG?** Then restart the VRX afterwards.

**What isn’t perfect yet:** on the P1 VRX Nano a tester reports occasional static and, rarely, short picture glitches. On the VRX Pro analog first ran for Zedsispeho (26 December 2026), very smoothly. On the P1 HD VRX analog first ran for NYTROPUKE (30 December 2026).

### 13 AR games without GPS

The games appear right in your live picture, and you play them by flying: go through boxes, catch neon drones or race against yourself. You don’t need GPS. There are 8-bit sounds, and your best scores stay on the card.

They are only on the **VRX Pro** and only in digital mode with an Ascent air unit. They are new and haven’t been flown much.

[The games on video](https://youtu.be/PGVS9tNbAO4?t=26) (from 0:26)

#### All 13 games

<table>
<tr>
<td width="50%" valign="top"><img src="docs/media/ar/box.webp" alt="PANDORA’S BOX" width="100%"><br><b>PANDORA’S BOX</b><br><b>Goal:</b> Catch every drone that escapes from the box.<br><br>Fly to the box, it opens and neon drones swarm out. Fly through them to catch them. Several in quick succession score more. Golden Hope comes out last and is worth the most.<br><br><b>Ends:</b> 90 seconds, or all caught</td>
<td width="50%" valign="top"><img src="docs/media/ar/lids.webp" alt="LID RUSH" width="100%"><br><b>LID RUSH</b><br><b>Goal:</b> Get through as many boxes as you can.<br><br>Open boxes hang in front of you, one behind the other. Fly through each of them. They get tighter and the course gets twistier. Flying fast and not missing any scores more.<br><br><b>Ends:</b> after three missed boxes</td>
</tr>
<tr>
<td width="50%" valign="top"><img src="docs/media/ar/dropabox.webp" alt="DROP A BOX" width="100%"><br><b>DROP A BOX</b><br><b>Goal:</b> Build your own track and fly the best lap.<br><br>Press OK on the VRX or flip a switch on your radio to hang boxes in the air, right where you are flying. With three or more, flying through the first one closes the track. Your best lap flies along as a neon drone.<br><br><b>Ends:</b> after three laps, the fastest one counts</td>
<td width="50%" valign="top"><img src="docs/media/ar/twin.webp" alt="NEON TWIN" width="100%"><br><b>NEON TWIN</b><br><b>Goal:</b> Beat your own twin.<br><br>Fly any lap you like, the gates place themselves. When you pass the start again, your twin takes off and flies exactly that lap. If you are faster, your new lap becomes the twin. On higher levels it flies a little faster than you did.<br><br><b>Ends:</b> after four laps against the twin</td>
</tr>
<tr>
<td width="50%" valign="top"><img src="docs/media/ar/wingmate.webp" alt="WINGMATE" width="100%"><br><b>WINGMATE</b><br><b>Goal:</b> Stay close behind the neon drone.<br><br>She flies ahead, and a ring shows your place right behind her. The better you hold it, the more you score. She keeps getting faster. Stay away too long and she flies home alone.<br><br><b>Ends:</b> 90 seconds, or she gets bored</td>
<td width="50%" valign="top"><img src="docs/media/ar/lockpick.webp" alt="LOCKPICK" width="100%"><br><b>LOCKPICK</b><br><b>Goal:</b> Pick 16 locks by banking at the right angle.<br><br>Every slot has its own angle. Bank the quad so it fits through. Up to 8 degrees off gives 150 points, less after that. Several perfect ones in a row give a bonus.<br><br><b>Ends:</b> after 16 locks</td>
</tr>
<tr>
<td width="50%" valign="top"><img src="docs/media/ar/mothership.webp" alt="MOTHERSHIP" width="100%"><br><b>MOTHERSHIP</b><br><b>Goal:</b> Fly through a drone as big as a house.<br><br>Go through her props, under her belly, between her arms, and finally from above into the open box in the middle. Every part scores, bumping into her costs 50. Finish one ship and her sister turns up.<br><br><b>Ends:</b> after 2 minutes</td>
<td width="50%" valign="top"><img src="docs/media/ar/stack.webp" alt="BOX STACK" width="100%"><br><b>BOX STACK</b><br><b>Goal:</b> Hit the open box before it shuts.<br><br>A wobbly pile of six boxes stands in front of you. Only one is open, and never for long. Slip through and another one opens. Higher boxes score more, and so does being quick. Bumping into the pile costs 50.<br><br><b>Ends:</b> after 2 minutes</td>
</tr>
<tr>
<td width="50%" valign="top"><img src="docs/media/ar/lasso.webp" alt="LIGHT LASSO" width="100%"><br><b>LIGHT LASSO</b><br><b>Goal:</b> Catch neon drones with a rope of light.<br><br>You pull the rope behind you. Fly a tight loop around the drones. When it closes, everything inside is caught. One is worth 100 points, two at once 400, three 900. Touching the rope does no harm.<br><br><b>Ends:</b> after 90 seconds</td>
<td width="50%" valign="top"><img src="docs/media/ar/snap.webp" alt="SNAP LIDS" width="100%"><br><b>SNAP LIDS</b><br><b>Goal:</b> Be through before the flaps close.<br><br>Three boxes hang around you, and all of them are slowly closing. Pick the one you can still make. The wider it still is, the more it scores. Without mistakes the points go up to three times as much.<br><br><b>Ends:</b> after 75 seconds</td>
</tr>
<tr>
<td width="50%" valign="top"><img src="docs/media/ar/keys.webp" alt="KEY RING" width="100%"><br><b>KEY RING</b><br><b>Goal:</b> Collect all 40 keys before time runs out.<br><br>The keys hang in the air in rows of five. Each one gives points and a little time, a whole row gives a bonus. You start with 35, 28 or 22 seconds, depending on the level.<br><br><b>Ends:</b> time is up, or all 40 found</td>
<td width="50%" valign="top"><img src="docs/media/ar/showoff.webp" alt="SHOW OFF" width="100%"><br><b>SHOW OFF</b><br><b>Goal:</b> Show eight tricks to a crowd of drones.<br><br>The game calls a trick, such as a roll, flip, power loop, split-S or a dive through four rings. The trick counter in the VRX checks whether you did it. At the station it counts in full, elsewhere half. Being quick gives a bonus.<br><br><b>Ends:</b> after eight dares</td>
</tr>
<tr>
<td width="50%" valign="top"><img src="docs/media/ar/weather.webp" alt="RADIO WEATHER" width="100%"><br><b>RADIO WEATHER</b><br><b>Goal:</b> Find out where your signal is good.<br><br>As you fly, the VRX paints the signal strength into the air, from clear sky to thunder. Every new piece of sky gives 10 points. It shows you, for example, behind which tree the signal drops.<br><br><b>Ends:</b> when you have covered almost everything, or when you stop it</td>
</tr>
</table>

*The clips show the real games from the firmware over a drawn landscape, flown by the test pilot on a PC. They are not recordings of a flight.*

#### How to start

1. On the VRX, open the page **GAMES//RACES//TRICKS** and then **AR Games**.
2. Pick a game. **Space** (SMALL, MEDIUM, LARGE) fits the size to your quad, **Difficulty** has three levels.
3. **Arm only after that.** If you were armed already, disarm and arm again.
4. Climb at least half a metre and it starts.

> ⚠ **The games can’t see trees, walls or people.** Pick open space and keep away from others. If the battery or the signal gets weak, the game ends by itself and your result is saved.

### New menus with 7 pages

On the **VRX Pro** the menu now has seven pages: SIGNAL, VIDEO, HUD//ALERTS, SCREEN//LOOK, RECORDING, GAMES//RACES//TRICKS and INFO//WI-FI. A small drone flies along with the selected row.

![The new menus on the VRX Pro](docs/media/menue-20-en.jpg)

**In 2.0 all other receivers still had the old menu.** Since 2.1 the new one is also on the P1 HD VRX, P1 VRX Nano, VR04 HD and Ascent Goggles. Devices on 1.12.6 keep the old one. The tabs there are called RADIO (now SIGNAL), HUD and DISPLAY (now HUD//ALERTS and SCREEN//LOOK), DVR (now RECORDING), TRICKS & RACE (now GAMES//RACES//TRICKS), SYSTEM and INFO (now mostly INFO//WI-FI).

### Home WiFi

The **VRX Pro** can join a WiFi that is already there, or your phone’s hotspot. You then open the live picture, recordings and flight reports in the browser, behind a code. 2.4 GHz only, the VRX can’t see 5 GHz networks.

> **⚠ Only with an external WiFi antenna.** Open the VRX and plug a small 2.4 GHz antenna with a U.FL connector into the little green WiFi chip before you switch WiFi on. The antennas on the outside are only for the video link. Without its own antenna the WiFi chip can be damaged.

> **⚠ “WiFi in Flight” is OFF at first.** Switch it on if others should watch you fly, otherwise WiFi goes off when you arm. WiFi and 2.4 GHz ELRS share a band. I had no problems in flight, but check your control link on the ground first.

- **Switching it on:** page INFO//WI-FI, “WiFi” to HOME WIFI, pick the network, enter the password. The VRX then shows its address and the code.
- After every start of the VRX WiFi is off.
- With “WiFi in Flight” OFF, spectators lose the picture when you arm.
- If you fly ANALOG, leave WiFi off.

### Event Center in the patcher

A PC in the same network fetches the live picture from the VRX once and passes it on to spectators. They open it in the browser with a code of their own.

- Bring the VRX Pro into your home WiFi, click EVENT CENTER in the patcher, enter the VRX’s address and code, start.
- Best connect the PC to the router with a cable.
- With a weak WiFi signal, a test only got one picture every few seconds. 2.0 sends less in that case, so far that is only checked on a PC.

### HUD editor for every style and two new cockpits

Both are on the **VRX Pro**:

- **HUD editor:** the parts of every HUD style can be moved and hidden, and each style keeps its own layout. Instruments inside a cockpit stay in place.
- **REALISTIC CHOPPER** and **REALISTIC CHOPPER WIDE**: two more helicopter cockpits. With CHOPPER, CHOPPER SLIM and FIGHTER JET that makes five.

### Known bugs and what has been tested

- **Flight report:** right after arming it can pick up a distance that is too large.
- **Tested on the VRX Pro:** two short flights with the test version 2.0 was made from and an Ascent Lite+ (Air 1.14), 0 of 4180 pictures lost. Home WiFi and an AR game ran with it too.
- **Tested on the P1 VRX Nano:** analog reception ran on a tester’s bench, with the test version 2.0 was made from there. For digital, 2.0 uses the radio firmware of 1.12.6. The two together have not run on a real P1 yet.
- **BETAFPV VR04 HD (not the Pro):** no longer a beta. With 2.0 it still got 1.12.6, now it gets 2.1. Has run on one real pair of goggles: installing, restarting, menus, buttons, brightness, binding with an Ascent Lite, a smooth live picture and recording. The recordings could be watched and downloaded in the browser, with telemetry, and read from the SD card on a PC. About 10 minutes without a crash. Analog first ran for ShadowM3 (31 December 2026, in flight, test version 2.0.3-h1), with 30 instead of 60 fields per second. Playing recordings in the goggles doesn’t work, they don’t have enough memory for that. There is no report yet on the way back to the original firmware. 2.1 itself hasn’t run on one yet.
- **Other devices:** the receivers in the beta still get 1.12.6, the air units Air 1.14.

### Thanks

**MarioFPV** is an outstanding tester. Without all the tests, recordings and logs from the P1 VRX Nano there would be no analog reception on it.

Thanks also to Phosporite for good ideas, to gehee for [fpvOS](https://github.com/gehee/fpvOS), to abdukir for [AnalogAscention](https://github.com/abdukir/AnalogAscention), and to mh1412 and gehee for Open8030.

## New in 1.12.8

1.12.8 is a small version. Only the patcher is new, for Windows and as the phone app:

- **The BETAFPV P1 AIO can’t be installed for now.** The current beta makes PandoraOS permanent there before anyone has tried the way back on a real board. A version with better protection is in the works. Installing comes back once the way back has worked on a real board.
- **Going back to the BETAFPV firmware still works** if your P1 AIO already runs PandoraOS.
- Please don’t use an older patcher for the P1 AIO, it would still install PandoraOS.
- **Phone app:** the fix from app 1.12.7.1 is included. With some card readers (NS1081) app 1.12.7 stopped while checking the card.
- **Phone app 2.0:** It writes PandoraOS 2.0 for the VRX Pro to the card, with the same settings as the Windows patcher. The Event Center is only in the Windows patcher. If your app is older than 1.12.8.1, please update it before you format cards: if the card was swapped while the safety question was open, the old app could hit the wrong drive.

**No other device is affected.** The firmware is still 1.12.6, unchanged, and the air unit stays on Air 1.14. SYSTEM › Version therefore still says `1.12.6`. If you already have that, there is nothing to install on the device again.

<a id="new-1127"></a>
## New in 1.12.7

1.12.7 is a small version. Only the patcher is new, for Windows and as the phone app:

- **The BETAFPV P1 HD VRX and P1 VRX Nano are no longer beta.** They are now in the list without the beta switch.
- The version list names the firmware and the release when their numbers differ: `1.12.6 (v1.12.7)` is firmware 1.12.6 from release 1.12.7.

**The firmware is still 1.12.6, unchanged**, and the air unit stays on Air 1.14. SYSTEM › Version therefore still says `1.12.6`. If you already have that, there is nothing to install on the device again.

**What has been checked on the P1:** Zedsispeho tested 1.12.6 on a real P1 VRX Nano on the bench: installed with the patcher, then about 10 minutes of live picture in 1080p60 with an Ascent Lite+ at 25 mW. According to the log 35,199 pictures arrived, none was lost in the decoder, and the recordings are fine. The chip got up to 84.5 °C, so give the VRX some air. On 28 December the same tester reported a flight with a Curve 16 (the log doesn’t say which version was running): fluid, a bit noisy in low light. According to the log no picture was lost in flight.

The P1 HD VRX gets the same package, the patcher can’t tell the two apart. **The first feedback from a P1 HD VRX came from NYTROPUKE on 30 December 2026.** The texts for 1.12.7 had that wrong: the test was on a Nano. MarioFPV’s Nano has run 1.12.5 Beta 1 and Beta 3, with Beta 3 on a test flight too.

**Still beta:** Ascent VRX (not the Pro), SteadyDigital, Draco VRX, VR04 HD, VR04 HD Pro, P1 Air Unit, P1 AIO and Nexus X5 / X5S. The Ascent Goggles still only have “Check only”. HDZero and analog are not included.

### Installing on the P1 HD VRX and P1 VRX Nano

1. Put the VRX on external power and connect it to the PC over USB. The power has to stay on until the end. If something goes wrong, it may not start again in the worst case.
2. In the patcher pick “BETAFPV P1 HD VRX (+ Nano)” on the left and click **Install PandoraOS**. The VRX has to be on BETAFPV version 2.0.8 or 2.1.4. If yours is different, cancel and ask on Discord. The patcher tells you every step. The first installation only works on a PC, not with the phone app.
3. To go back, use **Back to BETAFPV firmware** under “More for this device”. The original firmware stays on the device during the installation.

**No picture with the original firmware on the air unit?** If your Ascent Lite or Lite+ still runs Caddx’s firmware, the link to the P1 probably drops again after about a second. That is what happened to a tester with the Ascent Goggles, it hasn’t been tested on the P1 itself. This helps:

- Put PandoraOS Air 1.14 on the Ascent Lite or Lite+. The test on the P1 VRX Nano ran that way.

The setting **Link › VRX Radio Firmware › STOCK** doesn’t help on the P1 yet: because of a bug it has no effect there. This will be fixed. A tester also couldn’t bind a BETAFPV P1 AIO with its original firmware to PandoraOS on the P1 VRX Nano.

<a id="new-1126"></a>
## New in 1.12.6

![PandoraOS 1.12.6: neon drones carry the three cockpits out of the open box](docs/media/release-1.12.6-en.jpg)

1.12.6 is the new normal version for the **VRX Pro** and the air units **Ascent Lite+** and **Ascent Lite**. You don’t need the beta switch for it. The air unit stays on Air 1.14.

Packages for the P1 HD VRX, P1 VRX Nano, Ascent VRX (not the Pro), SteadyDigital, Draco VRX, VR04 HD and VR04 HD Pro are in the release too. With 1.12.6 these devices were still beta, since 1.12.7 the P1 HD VRX and P1 VRX Nano no longer are, and since 2.0 the VR04 HD (not the Pro) no longer is either. The patcher only shows the others after you turn on the beta switch under “More options”. There is no package for the Ascent Goggles, they only have “Check only”.

**What has been checked:** I tested 1.12.6 on the VRX Pro with the Ascent Lite+ on the bench and on a short flight (31 s, up to 15 m away), both went well. It also ran well on a tester’s P1 VRX Nano on the bench. Everything else has only been checked on a PC so far, in simulated devices.

**INAV:** every version from 1.8.1 up to 1.12.5 Beta 3 can block arming when the OSD is off in the VRX. The normal 1.12.5 and 1.12.6 Beta 1 onwards no longer do that. What you have to do is in the [note under 1.12.5](#new-1125).

### New since 1.12.6 Beta 1

- **Three cockpits as HUD styles** (HUD › HUD Style): the picture looks as if you were sitting in the cockpit. The colours are fixed. Without GPS they show current and temperature instead of speed and altitude.
  - **CHOPPER SLIM**: instruments along the bottom. Works on every VRX.
  - **CHOPPER**: the whole instrument panel with window struts. Covers about a third of the picture. VRX Pro only.
  - **FIGHTER JET**: covers a little more than a quarter of the picture. VRX Pro only.

![CHOPPER SLIM, CHOPPER and FIGHTER JET one after the other in a flight over a neon landscape](docs/media/cockpits-en.gif)

- **Recording with the HUD at 720p100 and 864p120**: it should now have 60 pictures a second. Before, pictures were missing, most of them at 864p120. If the recording hangs, only the recording stops and the HUD says REC ERROR.
- **Messages about the SD card**: if the card is full or faulty or no log is running, every HUD style now says so: CARD FULL, CARD ERROR or NO LOG.
- **Putting the card in later** (all but the VRX Pro): if you put the SD card in after switching on, log and recording start anyway. As long as it is missing, the HUD says NO CARD. The VRX Pro starts PandoraOS from the card, so there it has to be in before.

![CARD FULL, CARD ERROR, NO LOG and NO CARD in the HUD](docs/media/card-messages.jpg)

- **HUD**: it is only drawn again when something changes. That saves processor time.
- **Flicker under lamps**: if the VRX is on a screen with a fixed 120 Hz, the menu points you to 864p120. In countries with 60 Hz mains the picture can flicker at 720p100.
- **P1 HD VRX, P1 VRX Nano and Ascent VRX (not the Pro)**
  - Connecting after power-on: in the model the VRX sometimes got stuck while searching for the air unit. That is now fixed here too.
  - The RANGE profile uses the radio setting of BALANCED. The radio of these devices refused its own one.
  - Only the colour effects the processor surely keeps up with are left. The others are greyed out in the menu.
- **Patcher**
  - It starts in the language of Windows.
  - If the connection to the device goes away, it says so and lets you start again.
  - If the latest finished release has no package for your device, it says so. It doesn’t take a pre-release on its own then.
  - The Ascent Lite is now in the list without the beta switch, together with the Lite+. It takes the same package, 100 mW at most.
  - Ascent Goggles: installing is still locked. PandoraOS starts on the first real goggles. With a test version they have had live video too since 27 December: pairing worked, and so did a short flight indoors. It is barely tested. The menu stutters, and after the air unit was switched off it didn’t open. “Check only” looks whether it would work and changes nothing. If you already have Beta 1 on them, you can still go back to the Caddx firmware. That way back has never run on real goggles.
  - Nexus X5 / X5S: it only installs on the versions V1.3-1.0 and V1.3-1.1 and refuses all others.
  - A damaged PandoraOS file ends in an error message, it no longer crashes the patcher.
- **Phone app**: it starts in the language of the phone and can upload highscores. Since app 1.12.7.1 it has also run on a real phone.

### Already in 1.12.6 Beta 1, new compared with 1.12.5

**On all VRX**

- **Radio profiles** (BALANCED, QUALITY, RANGE, LATENCY) checked and corrected. After the update, restart the air unit once, the menu tells you so.
  - **QUALITY** no longer loses pictures with a good signal. Before, it lost about 1.6 % of them.
  - **BALANCED** and **QUALITY** ask for lost radio packets more often: 6 times instead of 3 (BALANCED) or 2 (QUALITY).
  - **RANGE** on the VRX Pro now really runs narrower, at 20 MHz. Its radio refused the 10 MHz set until now, so it ran without a limit. The menu shows the width that is really in use.
  - **LATENCY** no longer shows OFF for the retransmissions but 3. OFF never was off, the air unit took it as 4.
  - Values you have set yourself (CUSTOM) stay as they are.
  - All of this was only measured in simulated devices, not in flight. Please tell me if BALANCED feels delayed at the edge of the range.

**On the P1 HD VRX, P1 VRX Nano and Ascent VRX (not the Pro)**

The VRX Pro already has the first four since 1.12.5.

- **OSD of INAV**: the VRX now knows INAV’s own symbols and all four grid sizes. In INAV set `osd_video_system = AVATAR`, in the VRX turn on HUD › Flight Controller OSD. HDZERO, DJIWTF, BF43COMPAT and BFHDCOMPAT work too. The VRX finds the grid by itself. If characters are in the wrong place, choose it under HUD › INAV Grid. INAV’s flight modes and its open menu have the right names.
- **Betaflight OSD is now called Flight Controller OSD**, because it’s for INAV too. Your setting stays.
- **Double Values** (HUD): HIDE leaves out values in the flight controller’s OSD that your HUD style already shows, such as voltage, current, flight mode and flight time. The default is SHOW, so nothing changes by itself.
- **OSD file beside the recording** (when the recording is the FPV picture without the HUD): the flight controller’s OSD is saved next to the video as an `.osd` file. A PC program can lay it over the video. You can turn it off under Recording › OSD File, the default is ON. This is how you use it:
  1. Copy the `.mp4`, the `.osd` and the `.srt` with the same name into one folder.
  2. Open them in the free [Walksnail OSD Tool](https://github.com/avsaase/walksnail-osd-tool) (Windows, macOS).
  3. Choose a font file as well, a Betaflight one or an INAV one to match your flight controller. The program’s page says where to get them. With BFHDCOMPAT and BF43COMPAT in INAV it is the Betaflight one.
  - INAV’s `DJIWTF` grid (60x22) doesn’t fit into this format. That file is written for [hd_fpv_video_tool](https://github.com/shellixyz/hd_fpv_video_tool) (command line). `AVATAR` is easier.
  - If your OSD shows coordinates, they are in the file. Keep that in mind before you pass it on.
  - I wrote the file from the source code of these programs and read it back with my own test on a PC. I haven’t opened one in the programs themselves yet.
- **Recordings over USB** (P1 HD VRX, P1 VRX Nano, Ascent VRX not the Pro): connect the VRX to a computer and open `http://192.168.3.1` in the browser. You can download your recordings there. It pauses while you’re armed or recording, and next to live video it is limited to about 1 MB/s.
- **Air update over the link** (P1 HD VRX, P1 VRX Nano, Ascent VRX not the Pro): these VRX now carry Air 1.14 and offer it to an Ascent Lite or Lite+ with Air 1.12 or newer. P1 Air, P1 AIO and Nexus X5 / X5S don’t get it, they still need the patcher.
- **Tricks and highscores on the P1 and the Ascent VRX (not the Pro)**: up to 1.12.5 Beta 3 these VRX did not save them, so highscores were gone after a restart and there were no flight files for the online highscores. They are now in the `PandoraOS` folder in the root of the card, as on the VRX Pro. The earlier ones can’t be brought back.
- **Your own race tracks there**: the VRX looked in another folder than the one the patcher writes to (`PandoraOS/Tracks`). It now uses the same one. Tracks and best times from the old folder are moved over by themselves.
- **Buttons on the P1**: if the VRX loses its buttons it looks for them again. A stuck LINK button no longer blocks the others.
- **HDMI on the P1 and the Ascent VRX (not the Pro)**: after a short gap in the video the picture rate changes more slowly, so the screen shouldn’t go black for a moment.
- **Picture after connecting** (all but the VRX Pro), fixed: the picture could come up to 2 seconds late after connecting, because the first video data had no header. In simulated devices this happened in 12 of 14 runs before and in none of 11 now. It hasn’t been checked on real devices yet.
- **Ascent VRX (not the Pro) back to Caddx**, fixed: with some versions from Caddx the VRX would have refused the package the patcher builds for the way back. The patcher now builds it correctly. Version 18.21.10 worked before too.

**Back to 1.12.5:** if you use one of the new cockpits, first pick a HUD style that 1.12.5 has. Then turn on the beta switch under “More options” in the patcher, pick 1.12.5 on the left and patch the card again. The air unit stays as it is. 1.12.5 only exists for the VRX Pro.

**Known:** OFF for the retransmissions under CUSTOM is still treated as 4 by the air unit. For one tester the P1 VRX Nano didn’t respond for several minutes after the air unit was disconnected. That was with an earlier test version, and the cause is unknown. If you get it too, please send me the log. In the flight report “MCS min” is 2 too high, that will be fixed later. The maximum height in the flight report can be too high, that will be fixed later too.

<a id="new-1125"></a>
## New in 1.12.5

This was new in 1.12.5 for the VRX Pro and the Ascent Lite+. All of it is in 1.12.6 too.

> **⚠ INAV: arming blocked in all versions from 1.8.1 on, 1.12.3 included.** With the OSD turned off in the VRX (HUD › Betaflight OSD = OFF, the default), the VRX tells the flight controller to keep one mode switched on. On INAV that is **PREARM**, and the quad won’t arm (“NO PREARM”) unless you have set up a prearm switch yourself. This comes from reading the source code of INAV 9.1, it hasn’t been tried on a real quad. 1.12.5 no longer does this on INAV. After the update, unplug the quad’s battery once. If you saved settings on the flight controller while the air unit was running, check the Modes tab for a PREARM range on CH5 from 900 to 2100, and delete it if you didn’t set it.

- **Stutter**: after short radio disturbances the air unit stopped the picture too early, and it stood still for 70 to 250 ms. That is fixed in the air unit, so you need Air 1.14 for it. There can be other causes.
- **Connecting after power-on**: in the model the VRX sometimes got stuck while searching for the air unit. That’s fixed. The air unit could also change the channel right after connecting and lose the link again. For that fix you have to flash Air 1.14 by USB.
- **Air 1.14 for the Ascent Lite+**: it also goes onto units with Caddx 18.21.17 or 18.21.18, which refuse Air 1.12. It leaves the bootloader alone when you flash it. In the model the air unit starts again after a power failure while flashing.
- **OSD of INAV**: the VRX knows INAV’s own symbols and all four grid sizes. In INAV set `osd_video_system = AVATAR`, in the VRX turn on HUD › Flight Controller OSD. That is the new name of Betaflight OSD, your setting stays.
- **Double Values** (HUD): HIDE leaves out values in the flight controller’s OSD that your HUD style already shows. The default is SHOW.
- **OSD file beside the recording**: if you record the FPV picture without the HUD (RECORDING › Source = FPV), the flight controller’s OSD is saved next to the video as an `.osd` file. The free [Walksnail OSD Tool](https://github.com/avsaase/walksnail-osd-tool) for the PC lays it over the video. It needs the `.mp4`, the `.osd`, the `.srt` and a font file for Betaflight or INAV. INAV’s 60x22 grid (`DJIWTF`) is written for [hd_fpv_video_tool](https://github.com/shellixyz/hd_fpv_video_tool) instead. If your OSD shows coordinates, they are in the file. I haven’t opened such a file in these programs yet, only read it back with my own test.
- **HUD style TORONTOFPV** in a comic look, with hearts for the battery, and the colour scheme **EXPLODING HEART**. The idea and the colours came from TorontoFPV.
- **Temperature in every HUD style**.
- **Seven languages**: French is new. The subtitles next to recordings (.srt) follow your language too.
- **Smoothing STEADY** (LINK › Smoothing, profile CUSTOM), experimental: fewer jumps in the picture for about 7 ms more latency.
- **One game at a time**: the trick counter and races no longer run together.
- **Fixed**: moving over a menu row no longer changes it, and a damaged recording no longer crashes the VRX.
- **Patcher**: in seven languages. Our package is only 30 MB. The first time, the patcher also downloads about 66 MB from fpvOS and about 350 MB from Caddx. For the air unit it’s about 16 MB.
- **Patcher for Android phones**, attached to the release. So far it has run on two real phones. [What you need and what it can do](#phone-app).

**What has been tested:** on 26 December I updated my Ascent Lite+ from Air 1.12 to 1.14 over the link with my VRX Pro and then flew twice, 18 and 36 seconds, up to 19 m away. According to the log no picture was lost and the link never dropped. While the update is being sent the picture stutters, that’s normal. The release differs from that build only in one line of the log. Not tested on real hardware yet: long range, long flights and flashing Air 1.14 by USB with this patcher. Losing and regaining the link, Air 1.12 and 1.13 were checked in simulated devices on a PC. Test with the props off first, with a fan on the air unit, then fly close and low.

**Back to 1.12.3:** this no longer works through the list in the patcher. For the VRX Pro it goes back as far as 1.12.5, for the air unit it only offers Air 1.14.

**New in 1.12.3:** Your phone or PC can now see the VRX as a webcam, the race gates are easier to spot, and the voltage of full HV LiPos is right. Re-patch the SD card with Patcher 1.12.3, the air unit stays on Air 1.12.
- **USB camera**: The VRX shows up as a webcam on its USB-C port and sends the picture with the HUD, for example to the app USB Camera on Android or to OBS on a PC. 720p at up to 60 or 1080p at up to 30 frames a second, no sound. You need a USB-C data cable, a charging-only cable won't do. Switch it on under RECORDING › USB Camera, it's off by default. While a recording of another size is running, USB only gets about 5 frames a second.
- **Race gates**: The next gate now stands out clearly: dark rim, light strip, arrows into the opening and real legs. Arrows instead of a bar show the way to it.
- **HV LiPos**: Full HV packs with 1 or 2 cells now show the right voltage per cell, and the VRX no longer warns too early. From 3 cells on this can't be told for sure, so enter `set vbat_max_cell_voltage = 440` in the Betaflight CLI, then `save`.
- **Crash replay**: Shows the whole picture, also with Screen Size below 100 %.
- **Trick counter**: Now says when the flight controller sends no gyro data, instead of silently staying at 0.
- **Air update**: The note about an air unit update only comes up for the Ascent Lite+ now.

**New in 1.12.2:** after a crash you see the last 10 seconds again, small in the picture. Plus an arming animation, voice prompts on your phone and many bugs fixed.
- **Crash replay**: After a crash the last 10 seconds before it loop in a small picture until you arm again. Every HUD has its own frame for it. You can move or hide it in the HUD editor.
- **Arming animation**: Every HUD now has its own. It comes once per pack, on the first arm.
- **Voice prompts on your phone**: The VRX's prompts and warning tones now play on the phone page too. That's for goggles without HDMI sound. Tap the sound button on the page once.
- **Turtle and new flight modes**: The HUD shows when turtle mode is on and knows the flight modes from Betaflight 2025.12 on.
- **Auto Record OFF no longer records**: Until now the VRX still recorded every flight for the crash assistant. That now has its own switch under SYSTEM › EXTRAS › Crash Recording, off by default.
- **Trick counter**: Now also counts with flight controllers whose sensor goes up to 32 g (e.g. IIM-42653). It used to stay at 0 there. Tested on the PC. With the counter off, the HUD no longer shows anything of it.
- **Recordings**: Cope better with a power cut. Pull the power in the middle of a recording and the file still plays.
- **Races**: Go on for up to 10 seconds when the link drops.
- **Texts**: About 130 missing texts added in Spanish, Italian, Chinese and Japanese. Long help texts and reasons for not arming are no longer cut off.
- **Patcher 1.12.2**: Cancels Windows' question whether to format the card, and the Explorer window for the card stays closed.

| Crash replay | Arming animation |
|---|---|
| ![Crash replay](docs/media/crash-replay-en.gif) | ![Arming animation](docs/media/arming-animations.gif) |

The HUD is PandoraOS's, the flight behind it is simulated on a PC. All 17 styles as a video are on the [website](https://pandorasbuechse.github.io/PandoraOS/en/#hud-styles).

<a id="new-112"></a>
## 🏁 Race tracks in your view *(early stage)*

Virtual gates, lap times and a line to the next gate, right in your FPV view. No GPS: the track starts where your quad sits when you arm.

![A virtual gate in the FPV view over a lawn, the lap time at the top](docs/media/rennstrecke.jpg)

- **Five tracks built in**: ERSTE RUNDE, ACHT, SLALOM + DIVE, SPRINT and WHOOP-KREIS, each in six sizes from 100 down to 15 %. To start with: WHOOP-KREIS (6 × 4 m).
- **Your own tracks from Uncrashed**: the patcher puts Uncrashed races on the card, community maps from the Steam Workshop as well as maps you build yourself in the Uncrashed editor.
- **Lap and split times**, the gap to your best lap and each track's best times on the card. Race times on the online highscore page come with a later update.
- **Still early**: the position comes from the gyro, the accelerometer and the picture and drifts a few metres over time. Wind throws it off, and the dive gate on SLALOM + DIVE isn't counted reliably yet. The track doesn't know where your trees and walls are: pick open space.

**How:** patch the SD card to 1.12 and the air unit once by USB to Air 1.12. On the VRX open **GAMES//RACES//TRICKS › Race Tracks**, pick a track, put the quad on the start pad and arm. Race mode has to be switched on by hand each time.

**Also new in 1.12:**
- **JET HUD fixed**: the horizon comes straight from Betaflight's attitude, no Betaflight OSD elements needed. It's the right way up, moves smoothly, is already there on the bench and matches the real lens. Heading, speed and height work without GPS.
- **Height and speed from the picture**: from how the ground moves in the picture and the accelerometer, without GPS. The VRX asks for the camera tilt the first time; AUTO measures it in flight (**HUD//ALERTS › Camera Tilt**).
- **Smoother object detection**: up to 40 instead of 20 frames a second, the boxes glide instead of jumping.
- **Air updates over the radio**: flash Air 1.12 once by USB, after that the VRX brings new air versions to the air unit itself, no cable. If the air unit is older, the VRX asks after connecting.
- **Holiday greetings on the start screen** and a menu section of its own, **GAMES//RACES//TRICKS**, for the trick counter, highlight clips, highscores and race tracks.

Everything in the [changelog](CHANGELOG.md).

<a id="new-111"></a>
## 🏆 New in 1.11: online highscores

**[Open the highscores](https://pandorasbuechse.github.io/PandoraOS/en/highscores/)**: Compare your tricks with other pilots. Every flight is scored again online, with exactly the code that runs on the VRX.

[![The online highscores with one flight open](docs/media/highscores-online.jpg)](https://pandorasbuechse.github.io/PandoraOS/en/highscores/)

- **Your best minute counts**: the score is the strongest 60 seconds of a flight. A bigger battery gives no edge.
- **Repeats count less**: the same trick within a minute gives 100, 75, 50, then 25 %. Tricks in a row still count more. The VRX counts the same way since 1.11, so the flight report and the website show the same points.
- **Only real flights**: every flight file is signed with your VRX's own key (`PandoraOS/pilot.key`). The server checks the signature and the gyro data and scores everything again. A flight in the top 10 also needs its highlight clip, which a program compares with the gyro data.
- **Click a flight** to see every trick with its time, points, combo and deduction. There are also lists for the best trick, the longest combo and the most different tricks, for all time and for this week.

**How:** patch the SD card to 1.11 or newer, turn on **GAMES//RACES//TRICKS › Trick Counter** on the VRX and set your name under **INFO//WI-FI › Pilot Name**, then fly. Afterwards put the card in your PC and upload the folder `PandoraOS/Flights` on the [highscores page](https://pandorasbuechse.github.io/PandoraOS/en/highscores/). The file `pilot.key` is your ID: don't delete it and don't give it to anyone. On a new card, just copy it over.

> ⚠️ Built and tested for the **Caddx Ascent VRX Pro + Ascent Lite+**. Other combinations are tested less or not at all. Use at your own risk, hobby project without warranty.

![Start screen](docs/media/start-newyear-2027.gif)

<a id="overview"></a>
## What changes compared to the Caddx firmware?

1. [**Race tracks in your view**](#new-112): Gates, lap and split times without GPS, your own tracks from Uncrashed. Still an early stage. *(new in 1.12)*
2. [**Online highscores**](#new-111): Upload your flights and compare your best trick minute with other pilots. Every flight is scored again with the VRX's own code. *(new in 1.11)*
3. [**SQUADDING QUADS and games**](#new-1101): A comic HUD with "SEND IT!" and its own voice callouts, plus DOOM, arcade games and your own NES and Game Boy games on the VRX. *(new in 1.10.1)*
4. [**Voice prompts and highlight clips**](#voice): The VRX tells you battery, signal, recording and tricks over the HDMI audio, and after the flight you get a short clip of just the tricks. *(new in 1.10)*
5. [**Trick counter**](#tricks): The VRX spots flips, rolls, power loops and more, gives points and keeps a highscore list. How it looks depends on the HUD style. *(new in 1.9)*
6. [**Signal Compass and crash assistant**](#assistants): An arrow back to good signal, and after the picture goes, the VRX shows what the quad did after it. *(new in 1.9)*
7. [**HUD styles and colour effects**](#hud-styles): 14 new HUD styles, from a fighter jet HUD to pixel type, plus 20 moving colours like rainbow, pulse or fire. *(new in 1.8)*
8. [**Camera sync**](#camera-sync): The air unit's camera runs in step with the screen: about 4 ms less latency, without touching the HDMI signal. *(new in 1.7.2)*
9. [**Your radio as a remote**](#radio): Night mode and recording on a switch, the VRX menu with the sticks. No backpack. *(new in 1.7)*
10. [**Night mode with a noise filter**](#night): The camera filters the noise before the picture is compressed. B/W is much calmer. *(new in 1.7)*
11. [**Object warning**](#object-warning): The AI chip in the VRX, which Caddx doesn't use, puts a frame around people and vehicles. *(new in 1.5)*
12. [**Current at the edge**](#edge): 6 retries instead of up to 100: the picture stays in real time instead of lagging half a second behind.
13. [**Healing**](#healing): Lost picture strips are filled in from the picture before.
14. [**Profiles**](#profiles): Five profiles instead of three modes, each sets radio, encoder and picture repair together. *(new in 1.5)*
15. [**Smoothing**](#smoothing): When two pictures arrive close together, the VRX shows both instead of only the newer one. *(new in 1.5)*
16. [**Flight report, drone finder with GPS QR code, antenna check**](#tools): Right on the VRX. After disarming, the air unit keeps full power for 15 s. *(new in 1.5.1)*
17. [**Recording with sound**](#recording): Sound from the air unit's microphone, in sync with the picture. Plus a GPS track (.gpx) and the HUD in the video. *(sound new in 1.6)*
18. [**7 languages instead of 2**](#interface): Arrange the HUD freely, now with the temperatures of VRX, air unit and flight controller. *(temperatures new in 1.7, French new in 1.12.5)*
19. [**Runs from the SD card**](#patcher): Without the card the VRX boots the original firmware. The patcher does card and air unit in one program and can also take both back to Caddx.

---

<a id="new-1101"></a>
### SQUADDING QUADS and games

**HUD style SQUADDING QUADS** (HUD › HUD Style, also in the patcher): a comic look made for the YouTube channel [Squadding Quads](https://www.youtube.com/@squaddingquads). "SEND IT!" jumps in when you arm, tricks pop up as comic bursts with points, and the battery gets "HEAD HOME?!" and "LAND NOW!". With INFO//WI-FI › Voice on, the style has its own English callouts: "Send it!" when you arm, "That's a wrap!" when you disarm, each trick, "Combo!" and more.

**Games** (HUD//ALERTS › Games): DOOM with Freedoom, the PandoraOS Arcade (BLOCKS, SNAKE, BRICKS, PADDLE, DRONE RUN) and your own NES and Game Boy games. Put the files of games you own (`.nes`, `.gb`, `.gbc` or `.zip`) in `PandoraOS/Games` on the card. Sound over HDMI. Only while disarmed: arming ends a game.

Also new in 1.10.1: TELEMETRY shows the VRX, VTX and FC temperatures and the VRX battery per cell, [camera sync](#camera-sync) works in hundredths of a line (with Air 1.10.1), and **RECORDING › Screen Size** lets you record at 720p instead of screen size.

[↑ Back to overview](#overview)

<a id="voice"></a>
### Voice prompts and highlight clips

**Voice prompts** (INFO//WI-FI › Voice, default OFF): the VRX tells you things over the goggle's HDMI audio, in English or German like your menu. **IMPORTANT** says battery low and critical, weak signal, picture lost and back, recording on and off, no data from the flight controller and arming blocked. **EXTENDED** also says armed and disarmed, each trick (a plain roll only the first time), crash, a new high score and every minute of flight. This only works if your goggle plays HDMI audio.

**Highlight clips** (GAMES//RACES//TRICKS › Highlight Clips, default ON): after a recording with tricks, you get a short clip of just the tricks next to it (`…_highlights.mp4`, in the gallery too): a few seconds before each trick to just after it, at most a minute. The picture is only copied, not re-encoded. The bottom of the screen shows how far along it is. If you switch the VRX off first, it finishes the clip at the next start. Needs the trick counter.

**Why won't it arm?**: when Betaflight blocks arming and you flip the arm switch, a card shows up to three reasons in plain words and what to do, for example "Throttle not all the way down" or "Prearm missing".

Also new in 1.10: TELEMETRY is the default HUD style for a new install, and a VRX button that reads as held for 10 s on end (a stuck button, say) is ignored until it lets go.

[↑ Back to the overview](#overview)

<a id="tricks"></a>
### Trick counter

The VRX spots your tricks from the flight controller's gyro and gives points. Each trick shows up for a moment. When you land a trick for the first time, it says **NEU!** (new). A trick within 2.5 s of the last one is a combo: each one after it gives 25 % more points, up to double. A crash is no trick. Since 1.11 a flight's score is its **best minute**, and the same trick within a minute gives less: 100, 75, 50, then 25 %. The [online highscores](#new-111) count the same way.

It knows front and back flips, double and triple flips, rolls, double and triple rolls, power loops, split-S, matty flips, juicy flips, corkscrews, the Rubik's cube, yaw spins, double yaw spins and the tornado.

After landing, the flight report shows the points, the best trick and every trick with how often you did it. The ten best flights by their best minute go on the highscore list on the SD card, and every flight with tricks is kept as a flight file in `PandoraOS/Flights`. The list from before 1.11 is renamed `highscores-bis-1.10.txt`. Patching again keeps all of it. The patcher only clears it when you tick **Reset highscores** on its settings page.

Menu: **GAMES//RACES//TRICKS › Trick Counter** (default OFF) and **Highscores**. Nothing to set in Betaflight. Works best with PandoraOS Air 1.12, which reads the gyro 43 times a second in flight. Air 1.9 is the minimum.

![Trick counter in a real flight](docs/media/trick-counter.gif)

This is a real DVR recording with PandoraOS 1.9 (HUD style GLASS, German menu language). A longer one with the TELEMETRY style too, and the trick look of all 17 styles: [website](https://pandorasbuechse.github.io/PandoraOS/en/#tricks).

[↑ Back to the overview](#overview)

<a id="assistants"></a>
### Signal Compass and crash assistant

**Signal Compass** (default ON): when the picture gets weak in flight, an arrow points back to where the signal was last good, and tells you how far to turn. With GPS it points at that exact place, without GPS back along the way you came.

**Crash assistant** (default ON): when the picture goes in flight, you see after the link is back what the quad did after it: how long it kept flying, when it hit, how it lies, what the sticks did, how far it turned and the last GPS position. This comes from the air unit's black box, which always keeps the last 30 s (needs Air 1.9). OK replays the last seconds in slow motion, RIGHT opens the drone finder. With Auto Record off, the VRX records each flight for this and deletes the recording when nothing happened.

Menu: **HUD//ALERTS › Signal Compass**, **Crash Assistant** and **Crash Report**.

![Signal Compass, crash assistant and highscores](docs/media/assistants.jpg)

Shown on a PC with sample figures.

[↑ Back to the overview](#overview)

<a id="hud-styles"></a>
### HUD styles and colour effects

Since 1.8 there are 14 more HUD styles next to GLASS, from a fighter jet HUD to pixel type, since 1.10.1 SQUADDING QUADS, since 1.12.5 TORONTOFPV and since 1.12.6 three cockpits. All of them show battery, link, flight time, flight mode, temperatures and recording. Warnings, flight report and drone finder look the same in every style. The colours come from **SCREEN//LOOK › Accent**, so every colour scheme works with every style. Only the three cockpits have fixed colours. Menu: **HUD//ALERTS › HUD Style**, also on the patcher's settings page.

| Style | What it looks like |
|---|---|
| **JET** | Fighter jet HUD: horizon, ladders for speed and altitude, compass at the top |
| **MINIMAL** | only battery and link at the bottom, flight time at the top |
| **RACE** | big flight time, battery as a bar at the bottom, link as a column on the right |
| **CINEMA** | black bars at the top and bottom like in a cinema, the values sit inside them |
| **EDGE** | battery and link as glowing strips along the left and right edge |
| **COCKPIT** | three round gauges for battery, link and temperature |
| **ANALOG** | like a classic analog OSD |
| **ARCADE** | pixel type, battery as hearts, link as a power bar |
| **MECHA** | arcs around the centre, temperatures in hexagons |
| **DASHBOARD** | one bar at the bottom with battery, link, time and temperature |
| **TICKER** | everything in one line at the very bottom |
| **STICKER** | bright, tilted stickers |
| **TACTICAL** | crosshair, compass and values in square brackets |
| **TELEMETRY** | four cards with the last 30 s as a graph: latency, temperatures, battery, link |
| **SQUADDING QUADS** | comic look with "SEND IT!", tricks as comic bursts, its own English voice callouts *(new in 1.10.1)* |
| **TORONTOFPV** | comic look in white, grey, black and pink, the battery as a pill with small bolts *(new in 2.1)* |
| **CHOPPER SLIM** | helicopter cockpit, instruments along the bottom *(new in 1.12.6)* |
| **CHOPPER** | the whole instrument panel with window struts, covers about a third of the picture, VRX Pro only *(new in 1.12.6)* |
| **FIGHTER JET** | cockpit of a fighter jet, covers a little more than a quarter of the picture, VRX Pro only *(new in 1.12.6)* |

JET, ANALOG and TACTICAL show speed and height without GPS too. In the other styles speed and heading stay empty without GPS. JET's horizon comes straight from the flight controller, nothing to switch on in Betaflight's OSD. The HUD editor only moves GLASS's blocks.

**Colour effects** *(new in 1.8)*: 20 moving colours, in every style. They only change the accent and the second neon colour. White figures, greys and the warnings' amber and red stay as they are.

- PULSE, NEON BREATH, HEARTBEAT, RAINBOW, RAINBOW WAVE, GRADIENT, SHINE, SCANLINE, NEON TUBE, GLITCH, CHASER, FIRE, AURORA, SYNTHWAVE and DISCO simply run.
- **BATTERY LIGHT**: green, yellow or red depending on the battery. The emptier the battery, the faster it pulses.
- **SIGNAL PULSE**: pulses faster the weaker the link.
- **THROTTLE GLOW**: gets brighter the more current the drone draws.
- **TIME COLOUR**: moves from turquoise to orange over 5 minutes of flight time.
- **ARM WAVE**: a colour wave runs through the HUD once when you arm and disarm.

Menu: **SCREEN//LOOK › Color Effect**, plus **Effect Speed** (SLOW / MEDIUM / FAST) and **Effect in Flight** (RUNS, or CALM: the effect fades out when you arm and comes back when you disarm). While an effect runs, the VRX redraws the HUD 30 times a second. In our test, latency and lost pictures were still on the level of 1.7.3.

| HUD styles | Colour effects |
|---|---|
| ![HUD styles](docs/media/hud-styles.gif) | ![Colour effects](docs/media/colour-effects.gif) |

| CHOPPER SLIM | CHOPPER | FIGHTER JET |
|---|---|---|
| ![CHOPPER SLIM](docs/media/chopper-slim.gif) | ![CHOPPER](docs/media/chopper.gif) | ![FIGHTER JET](docs/media/fighter-jet.gif) |

The animations show PandoraOS's real HUD, laid over old recordings on a PC with example values. All 20 effects as a video are on the [website](https://pandorasbuechse.github.io/PandoraOS/en/#hud-styles).

[↑ Back to overview](#overview)

<a id="radio"></a>
### Your radio as a remote

Your radio now controls the VRX too. The air unit reads the radio's channels from the flight controller and sends them to the VRX. No backpack, and nothing to set in Betaflight. The air unit only needs PandoraOS Air 1.7.

- **Night switch:** a switch on an AUX channel turns night mode on and off. Up B/W, down OFF.
- **Record switch:** a switch starts and stops the recording, in flight too.
- **Stick menu** (on by default): disarmed, throttle in the middle, hold yaw right and pitch up for a second. The menu opens, and the sticks are the VRX's buttons: right stick up, down, left, right, yaw right OK, yaw left BACK.

Next to the AUX channel you pick, the menu shows its current value. Flip the switch and you see at once whether it is the right one. To open the menu the throttle has to be in the middle, so none of Betaflight's stick commands fire. Menu: **INFO//WI-FI › RADIO CONTROL**.

**Betaflight menu** *(new in 1.9)*: yaw left and pitch up also opens Betaflight's own OSD menu, and while it is open the quad will not arm. When it opens now, the VRX menu closes, Betaflight's menu is shown, and a note tells you how to close it. With **HUD//ALERTS › Flight Controller OSD** (called Betaflight OSD up to 1.12.3) off, the air unit (Air 1.9) turns off Betaflight's stick commands. This only lives in the flight controller's RAM, nothing is saved. The arm switch still works. If you arm with the sticks, nothing changes for you.

[↑ Back to overview](#overview)

<a id="night"></a>
### Night mode with a noise filter

With PandoraOS Air 1.7 the camera filters the noise itself, before the picture is compressed. Calm areas like sky, grass or walls are smoothed over several pictures. Edges that move are not, so nothing smears. The camera also lifts the shadows and turns down sharpening and colour. B/W drops the colour completely.

In a test with B/W and the same scene, the picture had about 60 % less grain than with 1.6 and about 45 % less flicker. Frame rate and bitrate stay the same. In the dark the exposure may get longer: up to 6 ms at NORMAL, up to 8 ms at STRONG and B/W. Menu: **SCREEN//LOOK › Night Mode** (OFF / NORMAL / STRONG / B/W), or the night switch on your radio.

[↑ Back to overview](#overview)

<a id="object-warning"></a>
### Object warning

The VRX Pro has an AI chip (NPU) that the Caddx firmware never uses. PandoraOS runs a detection model on it. It looks at up to 40 pictures a second and draws a frame around people (orange) and vehicles (yellow). At the top it says PERSON or VEHICLE.

The video does not get slower. Detection runs alongside it, and the frame shows up about 25 ms after the picture. A frame only appears once the object has been found three times, then it glides along with it. Menu: **HUD//ALERTS › Object Warning** (OFF / PERSONS / ALL).

![Object warning](docs/media/objektwarnung.gif)

The patcher downloads Rockchip's runtime library straight from Rockchip while patching. Without internet PandoraOS is still written, just without the object warning.

[↑ Back to overview](#overview)

<a id="edge"></a>
### Current at the edge, not delayed

From the factory the air unit resends every lost video packet up to 100 times. At the edge the picture then arrives more than half a second late. PandoraOS does it like analog or HDZero: what is lost stays lost, healing patches the gap, and the picture stays in real time.

![Delay at the edge](docs/media/chart-edge-en.svg)

[↑ Back to overview](#overview)

<a id="healing"></a>
### Healing

The Caddx firmware has a lost picture strip resent up to 100 times. Then little goes missing, but at the edge the picture lags behind. PandoraOS retries 6 times in the BALANCED profile (2, 3, 6, 12 and 100 to choose from). If a strip is still missing, PandoraOS takes the strip from the previous picture and shifts it by the measured motion. Every 500 pictures the VRX tests itself and uses the method that works best right now. A strip of 90 rows takes 0.6 to 2 ms, never more than 4 ms per picture. NOISE, GREY and PICTURE are still there.

![Healing with a weak signal](docs/media/heilung.gif)

[↑ Back to overview](#overview)

<a id="profiles"></a>
### Profiles

Instead of lots of single switches you pick a profile under **SIGNAL › Profile**, and radio, encoder, healing and retries fit together. CUSTOM gives you all single values back.

| Profile | For |
|---|---|
| LATENCY | As little delay as possible. 3 radio retries, no smoothing. |
| **BALANCED** | The default. 40 MHz, good bitrate (up to 25 Mbit since Air 1.7.3), 6 radio retries, smoothing on. |
| QUALITY | The best picture close in. |
| RANGE | Furthest, with less bitrate. |
| CADDX ORIGINAL | Like the stock firmware. |
| CUSTOM | Every value by hand. |

![Bitrate per profile](docs/media/chart-bitrate-en.svg)

Since PandoraOS Air 1.7.3 the video may use up to 25 instead of 20 Mbit. That is the maximum Caddx itself states for the Lite+; we had capped it at 20 to be on the safe side. Above 20 Mbit only happens at 40 MHz with a good signal. The values above are still from the flight tests with 20 Mbit.

[↑ Back to overview](#overview)

<a id="smoothing"></a>
### Smoothing

Pictures never arrive at an even pace over the radio. When two pictures land on the same screen refresh, the VRX without smoothing shows only the newer one. The older one is lost and you see a small stutter, even with a good signal. With smoothing the VRX shows both, one after the other. That costs about 3 ms on average. In the LATENCY profile it is off. With camera sync (since 1.7.2) the pictures arrive evenly, and smoothing catches up after 30 ms instead of 250 ms. Since 1.12.5 there is also **STEADY** in the CUSTOM profile, still experimental: fewer jumps in the picture for about 7 ms more latency.

![Smoothing](docs/media/chart-smoothing-en.svg)

[↑ Back to overview](#overview)

<a id="latency"></a>
### Lower latency

PandoraOS decodes every strip as soon as it is there instead of waiting for the whole picture. After the last strip the picture is done in under 1 ms. Camera to screen: about 26 ms median at 720p100 with camera sync (without: 29–31 ms).

[↑ Back to overview](#overview)

<a id="camera-sync"></a>
### Camera sync

Camera and screen both run at 100 Hz, but never at exactly the same speed: the Lite+'s camera makes 100.13 pictures a second, the screen 100.00. So each picture arrived somewhere between two refreshes and waited half a refresh on average before you could see it.

Since 1.7.2 the VRX measures when the pictures arrive and has the air unit make its frames a few sensor lines longer, a few microseconds each. That way every picture arrives just before the refresh. The HDMI signal to your goggles stays as it is.

In our test (VRX Pro on a BoxPro+, drone swung by hand): about 26 ms instead of 30 ms from camera to goggles, with no visible stutter. Menu **SCREEN//LOOK › Refresh Sync**: CAMERA (default) or OFF. Needs PandoraOS Air 1.7.2.

Since 1.10.1 the VRX steers the camera in hundredths of a line instead of whole lines and can make frames shorter too. That needs Air 1.10.1, which runs 100 fps from the sensor's 120 fps mode (97 % of the field of view) and reads each picture about 0.5 ms faster.

[↑ Back to overview](#overview)

<a id="tools"></a>
### Flight report, drone finder, antenna check

- **Flight report** after every flight: lost packets and pictures, signal, distance, battery, signal grade. Saved on the card and viewable on your phone.
- **Phone page over the VRX's WiFi** *(new in 1.7.1)*: live picture, recordings, flight reports with a link to the matching video. Plus battery, temperatures and free space on the card, and recording, night mode and profile to switch. In the VRX's menu language and colour theme.
- **Drone finder:** distance, warmer/colder, and with GPS the last position as a QR code.
- **Antenna check:** both receive antennas live.
- **15 s full power after disarming** *(new in 1.5.1)*: the air unit only goes to standby after that, also when the flight controller goes silent after a crash. So you can still see where the quad is.

| Flight report | Drone finder | Antenna check |
|---|---|---|
| ![Flight report](docs/media/flight-report.gif) | ![Drone finder](docs/media/drone-finder.gif) | ![Antenna check](docs/media/antenna-check.gif) |

[↑ Back to overview](#overview)

<a id="recording"></a>
### Recording

If you want, it starts on arm. It records what you see, with the HUD, up to 1080p. Next to it: subtitles (.srt) with flight data and a GPS track (.gpx). Since 1.5 the recording stays in real time even when the screen changes its refresh rate on the way.

**Sound** *(new in 1.6)*: The Lite+ has a microphone. From PandoraOS Air 1.6 on, the air unit sends the sound along with the picture, and the VRX puts it into the video as a sound track. Picture and sound line up to about 20 ms. For comparison: with the Caddx firmware the sound came about 0.4 s late in our test. If the link drops for a moment, the VRX fills the gap with silence so the sound doesn't slip afterwards. The sound is kept simple (8 kHz, mono), enough for motors, wind and voices. The microphone is set quieter than stock, otherwise the propellers clip. Menu: **RECORDING › Sound** (ON / OFF, default ON).

[↑ Back to overview](#overview)

<a id="interface"></a>
### Menu and HUD

New menu with animations (in flight only warnings move), HUD editor to show, hide and move blocks, your pilot name on the start screen, 7 languages (English, Deutsch, Français, Español, Italiano, 中文, 日本語).

**Start screen in 3D** *(new in 1.9)*: the camera swings round the box, quads fly out of it and through a bando behind it, with flips, rolls, a Rubik's cube, a power loop and a chimney dive. Starting up takes no longer than before.

**Temperatures and VRX battery** *(new in 1.7)*: top right, the HUD shows the temperatures of VRX, air unit and flight controller. The flight controller's temperature comes by itself from Betaflight 4.5 on; with older versions it comes from the OSD element "Core Temperature". Above the battery, small, the VRX battery's voltage per cell, with warnings at 3.6 and 3.5 V. Both can be hidden and moved in the HUD editor.

| Pilot name | Language pick |
|---|---|
| ![Pilot name](docs/media/pilot-name.gif) | ![Language pick](docs/media/sprachauswahl.gif) |

[↑ Back to overview](#overview)

<a id="patcher"></a>
### Patcher

One Windows program writes the SD card and flashes the Ascent Lite+. Before that you pick the profile and settings. The Caddx firmware isn't in the download: the patcher fetches the original Caddx firmware, for the VRX Pro also fpvOS’s public image, and Rockchip's AI runtime and builds the image on your PC, checked bit for bit. If you want, it backs up the old card, verifies the new one and has brick protection for the air unit. Since 1.6 it can format a card for the original firmware, and for "Back to Caddx firmware" it fetches the air unit's original firmware from Caddx itself. Since 1.7 it checks at start whether there is a new version and updates itself with one click.

**Race tracks from Uncrashed** *(new in 1.12)*: the patcher finds Uncrashed maps on your PC (Steam Workshop and your own), shows them with a preview and copies the ones you pick to the card as tracks. Since 1.12 it also sets up the recordings area right away, so the card works on the PC at once.

**Air update over the radio** (**INFO//WI-FI › Air Update**, quad disarmed): Air 1.12 or newer has to go on once by USB with the patcher. After that the VRX brings new air versions to the air unit itself, no cable. Only the air program comes over the radio, Air 1.14’s radio firmware and updater need USB. The new program is checked and only kept once the VRX gets a picture from it; otherwise the air unit starts the old one again. Up to Air 1.10.1 the update over the radio refused every real program, hence the cable this one time.

<a id="phone-app"></a>
#### Patcher for Android phones

It is attached to the release: [PandoraOS-Patcher-Android-2.0.apk](https://github.com/PandorasBuechse/PandoraOS/releases/download/v2.1/PandoraOS-Patcher-Android-2.0.apk) (about 5.2 MB). For one tester it wrote an SD card for the VRX Pro on a real phone and checked it without errors (Pixel 10a, card reader with NS1081). App 1.12.8.1 also runs on a second phone. Whether it wrote a card there has not been reported. App 2.0 has only been checked on a PC so far. Nothing else has been tried so far.

You need Android 8.0 or newer with 64 bit, a USB data cable or an OTG adapter, and at least 25% battery or the charger. For the VRX Pro’s card you also need a USB card reader, the phone’s own card slot won’t work, plus about 2 GB of free storage and about 450 MB of download the first time. The app tells you about new versions, you install them yourself.

| Device | What works |
|---|---|
| **Caddx Ascent VRX Pro** | Build, write and check the card, choose settings up front. Back up files, logs or the whole card. Save and restore settings. Race tracks. |
| **Caddx Ascent Lite+ and Lite** | Install, update, back to Caddx. **PC only:** rescue files for an air unit that no longer starts. |
| **Caddx Ascent VRX (not the Pro)** | With an Ascent Lite (Air 1.14) about 7 minutes in 1080p60, 1 picture lost, 68 °C. | It stays on 1.12.6, because we have no tests of 2.x on a real device. If you have one and want to test, get in touch on Discord. Whether recordings play on the device hasn’t been reported yet. If the power fails during the first installation, the update from Beta 1 or the way back, it may not start again. |
| **Caddx Nexus X5/X5S** | Install, update, back to Caddx. Only the X5S has been checked in the model. |
| **BETAFPV P1 HD VRX and P1 Air Unit** | Update if PandoraOS or fpvOS is already running, and back to BETAFPV. The USB part has only been checked on the model of the P1 AIO. **PC only:** first installation and switching from OpenIPC. |
| **BETAFPV P1 AIO** | Back to BETAFPV, rescue from the loader mode. Installing and updating are locked since 1.12.8. |

The SteadyDigital, Draco VRX, VR04 HD, VR04 HD Pro and Ascent Goggles only work with the patcher on a PC. In the table the P1 Air Unit, the P1 AIO, the Ascent VRX (not the Pro) and the Nexus are a [beta](#beta), the Ascent Lite, P1 HD VRX and P1 VRX Nano are not.

#### What has been tested?

**2.0:** The firmware for the VRX Pro is the test version I flew last, just without the guided test. With that test version I made two short flights with an Ascent Lite+ (Air 1.14), according to the log 0 of 4180 pictures were lost. An AR game and home WiFi ran too. On the P1 VRX Nano a tester tried analog reception on the bench, with the test version 2.0 was made from there. For digital, 2.0 uses the radio firmware of 1.12.6. The two together have not run on a real P1 yet. Analog first ran on the VRX Pro for Zedsispeho and on the P1 HD VRX for NYTROPUKE. The finished 2.0 itself has only been checked on a PC, in simulated devices.

I tested 1.12.6 on the VRX Pro with the Ascent Lite+ on the bench and on a short flight (31 s, up to 15 m away), both went well. It also ran well on a tester’s P1 VRX Nano on the bench, and on a VR04 HD for about 10 minutes without a crash. Everything else has only been checked on a PC so far, in simulated devices. I tested version 1.12.5 on the **Caddx Ascent VRX Pro** with the **Ascent Lite+**: updating the air unit over the radio from Air 1.12 to 1.14, then two short flights of 18 and 36 seconds, up to 19 m away. According to the log no picture was lost. Not tested on real hardware yet: long range, long flights and flashing Air 1.14 by USB with patcher 1.12.5. With 1.12.3 I tested the USB camera, the race gates and the cell voltage with 2S HV LiPos. A tester has run an Ascent Lite without the plus with earlier test versions. What worked there and what is still open is in the [beta section](#beta). All other devices are only available as a beta.

![PandoraOS Patcher](docs/media/patcher-en.jpg)

[↑ Back to overview](#overview)

---

## Install

<a href="https://youtu.be/uHxIB4u8Ilo"><img src="docs/media/install-video-play.jpg" alt="Video: how to install PandoraOS" width="560"></a>

🎬 As a video (5:33): [How to install PandoraOS with Windows and Android](https://youtu.be/uHxIB4u8Ilo)

Download and run [PandoraOS-Patcher.exe](https://github.com/PandorasBuechse/PandoraOS/releases/latest/download/PandoraOS-Patcher.exe). Patch the SD card on the left, the air unit by USB on the right (for sound, radio control, the night mode noise filter and camera sync it needs PandoraOS Air 1.7.2, for up to 25 instead of 20 Mbit Air 1.7.3, for the black box, the Betaflight menu lock and the trick counter Air 1.9, for the finer camera sync Air 1.10.1, for the race tracks Air 1.12, against the stutter after radio disturbances Air 1.14. From Air 1.12 on, new updates also go over the radio: **INFO//WI-FI › Air Update**). The patcher is not signed: on first start click "More info › Run anyway". Details: [website](https://pandorasbuechse.github.io/PandoraOS/en/#install) · Air unit emergency recovery: [docs/RETTUNG-AIRUNIT.md](docs/RETTUNG-AIRUNIT.md) · Versions: [CHANGELOG.md](CHANGELOG.md)

## FAQ

**The picture flickers indoors, what can I do?**

That can happen at 720p100 in countries with 60 Hz mains, for example the USA. Many lamps there get brighter and darker 120 times a second, and that doesn’t fit 100 pictures a second.

In the menu, go to **Video › Video Mode** and pick **864p120**. This was measured on videos from a VRX Pro with an Ascent Lite: at 720p100 the picture flickered 20 times a second, at 864p120 in the same room that flicker was gone.

In countries with 50 Hz mains, which includes most of Europe, 100 pictures a second fit the light. You can stay on 720p100 there.

**Windows reports a virus, what now?**

For one tester Windows Defender reported the patcher as `Trojan:Win32/Wacatac.B!ml` and blocked it. The `!ml` stands for a guess made by machine learning, not for a known virus. The patcher isn’t signed, which makes such reports more likely. The source code is attached to the release.

1. Leave your antivirus on.
2. Only download the patcher from the [release page](https://github.com/PandorasBuechse/PandoraOS/releases/latest).
3. Compare the checksum: in PowerShell, in your download folder, enter `Get-FileHash .\PandoraOS-Patcher.exe`. The value has to match the one in `SHA256SUMS.txt` on the release page, upper or lower case doesn’t matter. If it doesn’t match, don’t start the file and delete it. If Defender has already moved the file away, you can only do this after restoring it.
4. If it matches, you have exactly the file I uploaded. Whether you trust it is up to you. You can allow it under Windows Security › Virus & threat protection › Protection history.
5. If you aren’t sure, don’t start it and ask on [Discord](https://discord.gg/VGj9Cy5uRA), ideally with the name of the report.

## Technical details

What exactly changed on which chip (radio, encoder, decoder, healing, NPU, radio control, night mode, patcher recipe): **[docs/TECHNICAL.md](docs/TECHNICAL.md)**

## License and source

GNU GPL v3 like fpvOS ([LICENSE](LICENSE)). All changes, the patcher and the build scripts are in [`source/`](source/) (as of 2.0.1), rebuild steps in [source/README.md](source/README.md). The source is attached to the [release](https://github.com/PandorasBuechse/PandoraOS/releases/tag/v2.1). Detection model: YOLOv8n by Ultralytics (AGPL-3.0). The NPU runtime `librknnrt.so` is Rockchip's and is only downloaded by the patcher. Fonts: Chakra Petch, Share Tech Mono, Noto Sans SC/JP, VT323, Press Start 2P, Bangers, Black Ops One (SIL OFL).

**Code from others that PandoraOS uses:** [fpvOS](https://github.com/gehee/fpvOS) by gehee (kestrel-gnd, kestrel-air, Open8030, fpvOS_flasher; GPL v3). On the VRX: [nlohmann/json](https://github.com/nlohmann/json) (MIT) for track files, [Monocypher](https://monocypher.org/) (CC0 / BSD-2) to sign the flight files, [AnalogAscention](https://github.com/abdukir/AnalogAscention) by abdukir (GPL v3), which the USB camera is modelled on, [tinyalsa](https://github.com/tinyalsa/tinyalsa) (BSD-3) for warning tones and voice prompts over HDMI, [minimp4](https://github.com/lieff/minimp4) (CC0) and [stb_image](https://github.com/nothings/stb) (public domain / MIT) for recordings and pictures, Project Nayuki's [QR code generator](https://www.nayuki.io/page/qr-code-generator-library) (MIT), the Khronos Group's EGL and OpenGL ES headers (Apache-2.0 / MIT), and the Hershey fonts (A. V. Hershey, public domain) via [HersheyFonts](https://github.com/apshu/HersheyFonts) (MIT) for the holiday greeting. Figures and letters in the pictures of the cockpits: [B612](https://github.com/polarsys/b612), [Barlow Condensed](https://github.com/jpt/barlow) and [DSEG7 Classic](https://www.keshikan.net/fonts-e.html) (all SIL OFL 1.1). Games: [doomgeneric](https://github.com/ozkl/doomgeneric), the OPL music of [Chocolate Doom](https://github.com/chocolate-doom/chocolate-doom) with Nuked OPL3, [Freedoom](https://freedoom.github.io/), the libretro cores [QuickNES](https://github.com/libretro/QuickNES_Core) and [Gambatte](https://github.com/libretro/gambatte-libretro), [miniz](https://github.com/richgel999/miniz). Voice prompts made with [Piper](https://github.com/rhasspy/piper), voices: Thorsten (CC0), LJ Speech and John (public domain). In the patcher: [Go](https://go.dev/) with [klauspost/compress](https://github.com/klauspost/compress), [ulikunitz/xz](https://github.com/ulikunitz/xz), [go-lzo](https://github.com/rasky/go-lzo) (GPL-2.0 or later), [modernc.org/libc and libz](https://gitlab.com/cznic), golang.org/x/sys and their small helper packages (BSD / MIT). Highscores: [OpenCV](https://opencv.org/) and [NumPy](https://numpy.org/) for the video check, the server runs on Cloudflare Workers. In the packages for the P1 and the Ascent VRX also: ar_libre (GPL v2 or later) and libraries from Ubuntu 24.04 (glibc, cairo, FreeType and others), list and licences inside the packages.

**Special thanks** to MarioFPV, the outstanding tester of this project: tireless testing on real hardware, clear feedback and the logs to go with it. Thanks to Zedsispeho, NYTROPUKE, Wandwuff, Skippy31, ShadowM3 and Arrrghmage for their tests. Thanks also to Phosporite for good ideas and to TorontoFPV for the HUD style TORONTOFPV. Thanks also to Henk Wiedig and MarioFPV for their OpenIPC test reports on the BETAFPV P1 AIO. Mario also helped with setting up the board with the patcher. In [his live video](https://www.youtube.com/watch?v=HZk5GKLxZ5A) he flashes it with OpenIPC for the first time.

**Radio:** You set transmit power, region and channels yourself. Follow your country’s rules for transmitting. In Germany 25 mW EIRP is allowed on 5.8 GHz without an amateur radio licence.

PandoraOS is a private hobby project and not an official product of Uncrashed, Caddx, BETAFPV, Skyzone, HGLRC, Walksnail, Artosyn, HiSilicon, Rockchip, Ultralytics or the fpvOS project. All trademarks belong to their owners and are only named to describe which devices PandoraOS is meant for. [Privacy](https://pandorasbuechse.github.io/PandoraOS/datenschutz.html)
