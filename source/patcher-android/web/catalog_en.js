// Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
// GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).
// 1.11 (English): the settings page in English. The catalogue comes from the
// .pandora file (written in German); this gives each group, setting and
// option its English text by key and value. A key not here keeps the German
// text through T(). FIX holds corrections.

export const GROUPS_EN = {
  'Profil': 'Profile',
  'Bild': 'Picture',
  'Bildschirm (HDMI, BoxPro+)': 'Screen (HDMI, BoxPro+)',
  'Funk und Link': 'Radio and link',
  'Aufnahme, Töne, System': 'Recording, sound, system',
  'Funke': 'Radio controller',
  'Extras': 'Extras',
};

const ON = { label: 'ON' }, OFF = { label: 'OFF' };

export const ITEMS_EN = {
  link_preset: {
    label: 'Profile',
    description: 'Sets everything for the picture at once: link profile, bandwidth, radio frame, encoder, heal speed, radio retries, smoothing and missing slices. The single values below are only free with CUSTOM. Later on the VRX: SIGNAL > Profile.',
    options: {
      0: { label: 'LATENCY', note: 'The least delay: no radio retries, no smoothing. More strips when the signal is weak.' },
      1: { label: 'BALANCED', note: 'For every day: full bandwidth, 3 radio retries, smoothing on.' },
      2: { label: 'QUALITY', note: 'The best picture up close: encoder DETAIL, the link keeps its rate up.' },
      3: { label: 'RANGE', note: 'The farthest: a narrow, slow link (10 MHz), clearly less bitrate. Only for long-range flights.' },
      4: { label: 'CADDX ORIGINAL', note: 'Like the stock firmware: no repair of missing strips, stock retries, no smoothing.' },
      5: { label: 'CUSTOM', note: 'Every single value below can be set.' },
    },
  },
  bf_osd: {
    label: "Flight Controller OSD",
    description: "Whether the flight controller's OSD (Betaflight or INAV, over MSP) is drawn over the picture. PandoraOS has its own HUD (battery, link, flight time, warnings) that already shows most values and can be rearranged in the HUD editor. With the Flight Controller OSD you also get every element set in Betaflight or INAV: useful for GPS data, home direction or timers, but it makes the picture busier and overlaps the HUD blocks. Up to 1.12.5 Beta 3 the row was called Betaflight OSD. In the menu: HUD//ALERTS > Flight Controller OSD.",
    options: {
      0: { label: 'OFF', note: 'The PandoraOS HUD covers battery, link and flight time.' },
      1: { label: 'ON', note: "If you need GPS, home direction or your own elements from Betaflight or INAV." },
    },
  },
  hide_doubles: {
    label: "Double values",
    description: "Values like voltage, current, flight mode, flight time and speed are there twice when the HUD and the flight controller's OSD both show them. HIDE leaves them out of the flight controller's OSD, but only those your HUD style shows itself. From PandoraOS 1.12.5. In the menu: HUD//ALERTS > Double Values.",
    options: {
      "0": { label: "SHOW", note: "The flight controller's OSD stays complete." },
      "1": { label: "HIDE", note: "Every value is in the picture only once." },
    },
  },
  inav_grid: {
    label: "INAV grid",
    description: "Only for INAV: how many columns and rows the OSD has. AUTO tells it from the picture. Only if characters are in the wrong place, choose the grid that goes with osd_video_system in INAV. From PandoraOS 1.12.5. In the menu: HUD//ALERTS > INAV Grid.",
    options: {
      "0": { note: "Right in almost all cases." },
      "1": { note: "AVATAR and BFHDCOMPAT." },
    },
  },
  hud_overlay: {
    label: 'HUD style',
    description: 'Which HUD lies over the picture. The default is TELEMETRY (four cards with the last 30 s: latency, SNR, battery, link). GLASS is the PandoraOS HUD (chips at the top, battery and link blocks at the bottom, movable in the HUD editor). Since 1.8 there are 14 more styles: JET, MINIMAL, RACE, CINEMA, EDGE, COCKPIT, ANALOG, ARCADE, MECHA, DASHBOARD, TICKER, STICKER, TACTICAL and TELEMETRY. Since 1.10.1 SQUADDING QUADS: a comic style with "SEND IT!" when you arm and its own English voice callouts. Since 1.12.5 TORONTOFPV: a comic style in white, grey, black and pink, with a heart that bursts when you arm. It sets the accent to EXPLODING HEART. Since 1.12.6 three cockpits with fixed colours: CHOPPER SLIM (instruments along the bottom edge), CHOPPER (the whole panel with the window posts) and FIGHTER JET. Since 2.0 REALISTIC CHOPPER (the cabin from the pilot\'s seat) and REALISTIC CHOPPER WIDE (from further back). Without GPS the cockpits show current and temperature instead of speed and height. All other styles take their colours from SCREEN//LOOK > Accent. ARENA is the fpvOS original, ARENA FULL with every detail. OFF shows only the picture and the warnings. In the menu: HUD//ALERTS > HUD Style.',
    options: { 7: { label: 'CINEMA' }, 8: { label: 'EDGE' }, 16: { label: 'TACTICAL' }, 17: { label: 'TELEMETRY' }, 20: { label: 'CHOPPER SLIM' }, 21: { label: 'CHOPPER', note: 'Covers about a third of the picture.' }, 23: { label: 'REALISTIC CHOPPER', note: 'Covers about two fifths of the picture.' }, 24: { label: 'REALISTIC CHOPPER WIDE', note: 'Covers almost half of the picture.' }, 22: { label: 'FIGHTER JET', note: 'Covers a bit more than a quarter of the picture.' }, 0: { label: 'OFF', note: 'Only the picture and the warnings.' } },
  },
  signal_border: {
    label: 'Signal border',
    description: 'A coloured border around the picture that shows the link quality without looking at numbers: invisible with a good signal, yellow and then red when the link gets thin. THICK reaches about 15 % into the picture and is visible from the corner of your eye, NORMAL 8.5 %, THIN a narrow strip. In the menu: HUD//ALERTS > Signal Border.',
    options: { 0: OFF },
  },
  missing_slices: {
    label: 'Missing slices',
    description: 'What a strip of the picture looks like that the radio lost. REPAIR (default since 1.4, "healing"): the lost strip is rebuilt in the decoded picture from the picture before, moved by the motion the VRX measures from the two pictures before it. Nothing is covered up, the picture stays whole. The VRX checks itself every 500 pictures (against the real picture) and picks the best method; it needs PandoraOS Air 1.4 for the base layer as a third method. Flight tests on 9 and 10 Dec 2026 (Lite+, BoxPro+ 720p100): repaired strips averaged 32 dB against 31 dB for just keeping the old picture, never worse, one strip in 3–9 ms depending on its height (no more than 4 ms per picture is spent), median latency 21–27 ms. NOISE (default in 1.3): the strip is filled with fine noise, recognisable as a gap. GREY: covered in flat grey, the hole is clearly visible. PICTURE: the decoder shows what it has there, usually an old piece of picture that can fool you. In the menu: VIDEO > Missing Slices.',
    options: { 3: { label: 'REPAIR' }, 1: { label: 'PICTURE', note: 'Old pieces of picture can look like a real picture.' } },
  },
  night_mode: {
    label: 'Night mode',
    description: 'For flying in the dark. With a PandoraOS air unit the camera does it before the encoder: brighter shadows, less noise, less sharpening and less colour. The exposure may get longer (up to 6 ms with NORMAL, 8 ms with STRONG and S/W). Frame rate and bitrate stay the same. S/W is like STRONG but without any colour. In daylight night mode makes the picture look dull, so OFF is the default. In the menu: SCREEN//LOOK > Night Mode (OK applies it).',
    options: { 0: OFF },
  },
  detect_warn: {
    label: 'Object warning',
    description: "Frames around people (orange) and vehicles (yellow) that the VRX's AI chip (NPU) finds in the picture, and a line at the top saying what is there. Needs the npu folder on the card's recording partition (Rockchip's runtime library and the model; the patcher fetches them). The picture's latency stays the same, the frame shows about 20 ms after the picture. In the menu: HUD//ALERTS > Object Warning.",
    options: { 0: OFF, 1: { label: 'PERSONS' }, 2: { label: 'ALL' } },
  },
  cam_sharp_apply: {
    label: 'Camera sharpness',
    description: 'The sharpness the air unit gets the first time it links after patching. AUTO is the camera\'s own sharpness tuning: visibly sharper than 2 in the picture test and it costs hardly any data. Higher values look sharper standing still but need much more data, so in flight you get blocks sooner. Afterwards in the menu: VIDEO > Sharpness.',
    options: {
      0: { label: 'AUTO', note: "The camera's own sharpness tuning." },
      '-1': { label: "don't change", note: 'The air unit keeps its setting.' },
      2: { label: '2', note: 'Softer.' },
      5: { label: '5', note: 'Sharper standing still, more blocks in flight.' },
    },
  },
  screen_mode: {
    label: 'HDMI mode',
    description: "Which mode the VRX Pro sends to the goggles. AUTO picks the fastest mode the goggles offer in their EDID and follows the camera mode: on the HDZero BoxPro+ that is 720p100 (the BoxPro+ offers 720p60, 720p100, 1080p50 and 1080p60; its display is 720p, it scales 1080p down, and its HDMI receiver can't take 1080p100). A fixed mode only makes sense if AUTO is off on other goggles. The camera mode (720p100 recommended) is not set here but in the VIDEO menu; the air unit remembers it itself. Note: a fixed mode set here applies to goggles without an EDID ID like the BoxPro+. In the menu: SCREEN//LOOK > Screen Mode.",
    options: {
      '': { label: 'AUTO', note: 'On the BoxPro+ that gives 720p100.' },
      '1280x720@100': { label: '720p100 fixed' },
      '1920x1080@60': { label: '1080p60 fixed', note: 'Only 60 pictures per second; the BoxPro+ scales to 720p anyway.' },
      '1280x720@60': { label: '720p60 fixed', note: "Only for goggles that can't do 100 Hz." },
    },
  },
  display_lock: {
    label: 'Refresh sync',
    description: "How the VRX lines up the camera's pictures with the goggles' refresh. CAMERA (since 1.7.2): the VRX measures when the pictures arrive and has the air unit make its pictures longer by single sensor lines until each picture arrives just before the refresh. In the test about 26 instead of 30 ms from the camera into the goggles. The HDMI signal stays unchanged. Needs PandoraOS Air 1.7.2 or newer; with an older air unit it behaves like OFF. NUDGE and FOLLOW adjust the screen's timing instead; FOLLOW left the BoxPro+ black. In the menu: SCREEN//LOOK > Refresh Sync.",
    options: {
      3: { label: 'CAMERA', note: 'Less latency, HDMI stays unchanged.' },
      0: { label: 'OFF', note: 'Like up to 1.7.1.' },
      2: { label: 'FOLLOW', note: 'The BoxPro+ stays black with it.' },
    },
  },
  tx_power_mw: {
    label: 'TX power',
    description: "The transmit power of the air unit and the VRX. The Lite+ can do 500 mW (24 dBm) at most; there is nothing above that, and above about 26 dBm its amplifier would distort anyway. Fixed = the power is held; AUTO = the radio turns down with a good signal (stock behaviour), which saves heat but briefly costs headroom when you turn away. Disarmed, the air unit always sends about 25 mW (heat protection), armed it uses the value set here. At 95 °C the air unit caps itself at 100 mW, which the HUD shows as \"HOT 100 mW\" since 1.4. 25 mW is for the bench and indoors; antennas always belong on, even at 25 mW. In the menu: SIGNAL > TX Power.",
    options: {
      500: { label: '500 mW fixed' }, 501: { label: '500 mW AUTO', note: 'Like stock: turns down with a good signal.' },
      400: { label: '400 mW fixed' }, 316: { label: '316 mW fixed' }, 200: { label: '200 mW fixed' },
      150: { label: '150 mW fixed' }, 100: { label: '100 mW fixed' },
      25: { label: '25 mW fixed', note: 'Bench, indoors, close range. Antennas on anyway.' },
    },
  },
  ar8030_max_bw_mhz: {
    label: 'Max bandwidth',
    description: 'The widest channel the radio may use. With 40 MHz it chooses between 20 and 40 MHz itself, depending on the signal. More bandwidth means more bitrate and a sharper picture, but also less range, because the transmit power is spread over more spectrum. 10 MHz concentrates the power (about +6 dB link budget against 40 MHz) and is the range setting, with a clearly softer picture. In the menu: SIGNAL > Max Bandwidth; the RANGE profile sets 10 MHz too.',
    options: { 10: { label: '10 MHz', note: 'Soft picture, clearly more range.' } },
  },
  ar8030_link_profile: {
    label: 'Link profile',
    description: 'How the radio follows its data rate (MCS). LOW LATENCY: drops the rate at the first errors, few retries; the steadiest latency, the picture gets soft sooner. BALANCED: the middle way (stock). QUALITY: keeps high rates longer, more retries; sharper, breakups come more suddenly. RANGE (new in 1.4): drops only after many errors and keeps a narrow, slow link the longest (MCS 6 at most); the picture stays up further out, with less bitrate. Switchable live, no restart. In the menu: SIGNAL > Link Profile. Flight test on 9 Dec 2026 (PandoraOS 1.4 test 2, Lite+, BoxPro+ 720p100): with a good signal RANGE kept running at MCS 8 / 40 MHz, median latency 24–26 ms, 0 damaged pictures; the pilot felt more range and better picture quality. That is why it is the suggestion since test 3.',
    options: {
      3: { label: 'RANGE', note: 'In the flight test: more range, latency 24–26 ms (target < 32 ms).' },
      1: { label: 'BALANCED', note: 'fpvOS stock setting; latency 20–22 ms, the picture gets soft sooner further out.' },
    },
  },
  ar8030_frame_mode: {
    label: 'Radio frame',
    description: "How the radio builds its frames. SHORT: short frames, the lowest latency (the PandoraOS latency modes build on it). STANDARD: longer frames with more payload; the uplink to the air unit (control data, settings) gets about 3 dB more, which helps at the edge of range and costs a few milliseconds of latency. A change restarts the radio (about 10 s without a picture).",
    options: { 0: { label: 'STANDARD', note: 'Range: +3 dB uplink, a little more latency.' } },
  },
  enc_profile: {
    label: 'Encoder profile (Air 1.4)',
    description: "How the air unit's encoder spends its bits. Needs PandoraOS Air 1.4. STANDARD: like stock. DETAIL: finer block decisions and no coarse edge; more detail per bit with a good link, the air unit computes a little more. RANGE: with a thin link the edge of the picture only gets a little coarser instead of flat grey like stock (QP 51); more picture at the edge of range. Only in the air unit's RAM, the VRX sends the value again after every power-up. In the menu: SIGNAL > Encoder Profile. Flight test on 9 Dec 2026 (PandoraOS 1.4 test 2, Lite+, BoxPro+ 720p100): RANGE with a median latency of 21.9 ms, the picture at the edge visibly better than STANDARD; DETAIL 21.8 ms, the air unit stayed cool (thermal=0). That is why it is the suggestion since test 3.",
    options: {
      2: { label: 'RANGE', note: 'In the flight test: more picture at the edge of range, no latency cost.' },
      1: { label: 'DETAIL', note: 'No latency cost in the flight test; a little sharper with a good link.' },
      0: { label: 'STANDARD', note: 'Like stock.' },
    },
  },
  heal_speed: {
    label: 'Heal speed (Air 1.4)',
    description: 'How fast a lost strip of the picture heals. In every picture the encoder refreshes a few columns with intra blocks (intra refresh) instead of sending whole keyframes: NORMAL 4 columns, FAST 6, FASTEST 8. Faster means a breakup disappears sooner, but every picture costs a little more bitrate (about 10 % with FASTEST). Needs PandoraOS Air 1.4. In the menu: SIGNAL > Heal Speed. Flight test on 9 Dec 2026 (PandoraOS 1.4 test 2, Lite+, BoxPro+ 720p100): FASTEST (8) with a median latency of 22.8 ms and 13–14 Mbit/s of video at 40 MHz; the 10 % extra bitrate does not show on this link, breakups heal in about 16 instead of about 32 pictures. That is why it is the suggestion since test 3.',
    options: {
      2: { label: 'FASTEST (8)', note: 'In the flight test: breakups heal twice as fast, no latency cost.' },
      1: { label: 'FAST (6)' },
      0: { label: 'NORMAL (4)', note: 'Like stock; saves about 10 % bitrate on a very thin link.' },
    },
  },
  breakup_style: {
    label: 'Breakup style',
    description: 'What a weak link looks like. SOFT: the bitrate goes down early, the picture gets soft but stays clean. GLITCH: the bitrate stays high longer; when packets are lost you get strips and artefacts, but the picture stays sharp to the last. More for pilots who read the link from the noise. In the menu: VIDEO > Breakup Style.',
    options: {},
  },
  radio_retries: {
    label: 'Radio retries',
    description: 'How often the air unit sends a lost video packet again (PandoraOS Air). More retries close more gaps but cost a few milliseconds when packets get lost. 3, 6 and 12 need PandoraOS Air 1.4.1. Takes effect only once the air unit has been powered off and on. In the menu: SIGNAL > Radio Retries.',
    options: {
      3: { label: '3', note: 'The default (BALANCED): closes most gaps, hardly any delay.' },
      1: { label: 'LOW (2)', note: 'The old default up to 1.5.2.' },
      4: { label: '6', note: 'Even fewer strips, a little more delay when there is interference.' },
      5: { label: '12', note: 'At the edge of range the picture can noticeably lag.' },
      0: { label: 'NORMAL (100, like stock)', note: 'A clean picture that lags at the edge of range.' },
      2: { label: 'OFF (0)', note: 'Like HDZero: no retries, the lowest latency, the most strips.' },
    },
  },
  temporal_layers: {
    label: 'Temporal layers',
    description: 'The encoder splits the pictures into two layers: a base at half the frame rate that the radio gets through first, and a refinement. On a very thin link you tend to keep a 50 fps picture instead of everything stuttering. Costs some compression efficiency; no clear gain in tests so far. Needs PandoraOS Air 1.1.6.',
    options: { 0: OFF, 1: ON },
  },
  video_smooth: {
    label: 'Smoothing',
    description: 'When two pictures arrive within one refresh (one came a little late over the radio), they are shown one after the other instead of only the newer one: no repeating and skipping, against the small stutters. Costs up to one refresh of latency afterwards (10 ms at 100 Hz), which is caught up within a quarter of a second at most. Only works when the screen\'s Hz and the camera\'s fps are the same. In the menu: SIGNAL > Smoothing.',
    options: {
      1: { label: 'ON', note: 'Smoother, a few ms more latency on average.' },
      2: { label: 'STEADY', note: 'The latency is not caught up while Camera Sync holds: the fewest jumps, about 7 ms more.' },
      0: { label: 'OFF', note: 'Always the newest picture, the lowest latency.' },
    },
  },
  dvr_auto: {
    label: 'Auto record',
    description: "ON ARM: the DVR recording on the VRX's SD card starts as soon as the quad arms and stops when it disarms (with a Betaflight MSP connection). PandoraOS also writes a log, an SRT and frames.csv for each flight, exactly the files needed to look into a flight. OFF: recording only by hand (REC button). In the menu: RECORDING > Auto Record.",
    options: { 1: { label: 'ON ARM' }, 0: OFF },
  },
  dvr_audio: {
    label: 'Sound in the recording',
    description: "ON: the air unit's microphone is recorded into the DVR recording, in sync with the picture (AAC audio track). Needs PandoraOS Air 1.5 or newer on the air unit. OFF: recordings without sound. In the menu: RECORDING > Sound.",
    options: { 1: ON, 0: OFF },
  },
  dvr_osd_file: {
    label: "OSD file",
    description: "ON: beside a recording of the FPV stream, the flight controller's OSD is written to a file of the same name ending in .osd. A free program such as Walksnail OSD Tool puts it on the video on a PC. A screen recording has the OSD in the picture and gets no file. If your OSD shows coordinates, they are in the file too. OFF: no file. From PandoraOS 1.12.5. In the menu: RECORDING > OSD File.",
    options: { 1: ON, 0: OFF },
  },
  dvr_screen_size: {
    label: 'Recording size',
    description: 'The size of a screen recording (with the HUD). SCREEN: as big as the screen (1080p on the BoxPro+). 720p: scaled down to 1280 pixels wide; the video is 720p anyway, the HUD a little less sharp, about half the work for the VRX and smaller files. In the menu: RECORDING > Screen Size.',
    options: { 0: { label: 'SCREEN' } },
  },
  warn_tones: {
    label: 'Warning tones',
    description: "Short tones over the HDMI audio for the goggles' headphones: battery 3.6 V and 3.5 V per cell, REC on/off. Only works if the goggles output HDMI audio (the BoxPro+ has a headphone jack). A test tone plays at power-up. In the menu: HUD//ALERTS > Warn Tones.",
    options: { 0: OFF, 1: ON },
  },
  voice: {
    label: 'Voice',
    description: 'Spoken callouts over the goggles\' HDMI audio, in German or English (like the menu language). IMPORTANT: battery low and critical, weak signal, picture lost and back, recording on/off, no data from the FC, arming blocked. EXTENDED: also armed/disarmed, every trick (a simple roll only the first time), crash, new highscore and every minute of flight. Only works if the goggles output HDMI audio. In the menu: HUD//ALERTS > Voice.',
    options: { 0: OFF, 1: { label: 'IMPORTANT' }, 2: { label: 'EXTENDED' } },
  },
  settings_backup: {
    label: 'Settings backup',
    description: 'ON: a copy of every setting lies on the recording card (PandoraOS/settings-backup.yaml) and is updated after every change. After a fresh flash the VRX takes its settings back from this copy at the first start with the card in; the values from the patcher then only apply if there is no copy. If you want to start with the patcher\'s values after flashing: choose OFF or delete the file on the card. In the menu: INFO//WI-FI > Settings Backup.',
    options: { 1: ON, 0: { label: 'OFF', note: "After flashing, exactly the patcher's values apply." } },
  },
  anim_level: {
    label: 'Animations',
    description: 'How much moves in the menu, the cards and the start screen. FULL everything, LIGHT without shine and glitch, OFF nothing. In flight only the animation at a pack\'s first arm and the warnings move. In the menu: SCREEN//LOOK > Animations.',
    options: {},
  },
  season_greet: {
    label: 'Holiday greeting',
    description: "At Christmas, New Year, Easter, Halloween, the 4th of July and Thanksgiving, quads write a greeting into the sky on the start screen, with a matching font and decorations (Santa hat, Easter eggs, pumpkin, fireworks ...). The VRX has no clock of its own: it gets the date from your phone whenever you open the VRX's web page, and from the patcher when it puts something on the card.",
    options: { 1: ON, 0: OFF },
  },
  volt_mode: {
    label: 'Battery display',
    description: "Whether the GLASS HUD shows the battery's voltage per cell or for the whole pack. The warnings (3.6 V / 3.5 V per cell) always count per cell. In the menu: HUD//ALERTS > Canopy Voltage.",
    options: {},
  },
  ui_lang: {
    label: 'Language',
    description: "The language of the VRX's menu, HUD, cards and start screen. Without a choice here the VRX asks at its first start, with English marked. With a language chosen here it doesn't ask. In the menu: INFO//WI-FI > Language.",
    options: { '': { label: 'Ask at first start', note: 'The VRX shows its language page once.' } },
  },
  pilot_name: {
    label: 'Pilot name',
    description: "Your name on the start screen, in the HUD chip at the top and on the online highscores. Letters, digits, spaces, dot, hyphen and underscore; up to 20 characters. In the menu: INFO//WI-FI > Pilot Name (or on your phone on the VRX's web page).",
  },
  web_test_api: {
    label: 'Test interface (WiFi)',
    description: "ON: a PC on the VRX's WiFi can check and control it. http://192.168.4.1/test shows the live picture, the status and the log and has the VRX's buttons. For programs there are the queries under http://192.168.4.1/api/test. Buttons and restart only work while the quad is not armed. You turn the WiFi on in the menu. OFF: only the normal phone page.",
    options: { 1: ON, 0: OFF },
  },
  rc_sticks: {
    label: 'Stick menu',
    description: "Use the VRX's menu with your radio's sticks while the quad is disarmed. Open: throttle in the middle, yaw right and pitch up, hold for a second. After that the sticks are the VRX's buttons; the throttle may then be anywhere except all the way up. Needs PandoraOS Air 1.7 or newer, nothing to set in Betaflight. In the menu: INFO//WI-FI > Stick Menu.",
    options: { 1: ON, 0: OFF },
  },
  trick_counter: {
    label: 'Trick counter',
    description: 'Counts tricks in flight and gives points: flips, rolls, Rubik\'s cube, juicy flip, power loop, split-S and yaw spins. Each trick shows up briefly, in the look of the HUD style; a trick you land for the first time gets a "NEW!". A flight\'s score is its best minute; the same trick again within a minute counts less (100, 75, 50, 25 %), tricks in a row count more. The best flights go on the highscore list on the card, and every flight with tricks is kept in PandoraOS/Flights for the online highscores. Best with PandoraOS Air 1.9 or newer. Tricks or a race, one at a time: ON switches the race off. In the menu: GAMES//RACES//TRICKS > Trick Counter.',
    options: { 0: OFF, 1: ON },
  },
  highlight_clips: {
    label: 'Highlight clips',
    description: 'After a recording with tricks, a short clip with just the tricks appears next to it (…_highlights.mp4, in the gallery too): a few seconds before each trick until just after it, a minute at most. The picture is only copied, not encoded again. Needs the trick counter. In the menu: RECORDING > Highlight Clips.',
    options: { 1: ON, 0: OFF },
  },
  race_scale: {
    label: 'Track size',
    description: 'How big the race tracks are flown: 100 % as in the file, smaller for little room (a garden, indoors). The gates shrink less, never under 0.8 m. In the menu: GAMES//RACES//TRICKS > Track Size.',
    options: {},
  },
  signal_compass: {
    label: 'Signal compass',
    description: 'When the picture gets weak in flight, an arrow points back to where the signal was last good. With GPS to that place, without GPS back along the way you flew. In the menu: HUD//ALERTS > Signal Compass.',
    options: { 1: ON, 0: OFF },
  },
  crash_assist: {
    label: 'Crash assistant',
    description: "When the picture is gone in flight, after the link comes back the VRX shows from the air unit's black box what the quad did after that (impact, how it lies, sticks, GPS) and plays the last seconds in slow motion, if the flight was recorded (auto record, REC or crash recording). Black box: PandoraOS Air 1.9. In the menu: INFO//WI-FI > Crash Assistant.",
    options: { 1: ON, 0: OFF },
  },
  crash_rec: {
    label: 'Crash recording',
    description: "ON: even with auto record OFF every flight is recorded for the crash assistant's replay, and deleted 5 seconds after disarming if nothing happened. A recording you start yourself always stays. OFF: with auto record OFF the VRX records nothing by itself. In the menu: RECORDING > Crash Recording.",
    options: { 1: ON, 0: OFF },
  },
  usb_camera: {
    label: 'USB camera',
    description: "A phone or PC on the VRX's USB-C port sees the screen as a webcam (Android: the app USB Camera, PC: OBS). It needs a USB-C data cable, on the phone allow OTG. 720p up to 60 or 1080p up to 30 pictures a second, no sound. In the menu: RECORDING > USB Camera.",
    options: { 1: ON, 0: OFF },
  },
  trick_hs_reset: {
    label: 'Reset highscores',
    description: 'The highscore list lies on the recording card (PandoraOS/highscores.txt) and stays when you patch, and so does the list of tricks you have landed before (PandoraOS/tricks-done.txt, for the "NEW!" mark). Only with YES chosen here do both start over at the first start with the card in. The old files are not deleted but renamed (with the date in the name).',
    options: {
      0: { label: 'NO, KEEP' },
      1: { label: 'YES, RESET', note: 'Highscores and "NEW!" marks start over. The old files stay on the card with the date in their name.' },
    },
  },
};

// Corrections, by key and value, in German (i18n.js knows them): the catalogue of 1.11
// has the battery display's two values swapped (0 is per cell on the VRX,
// hud_canopy.cpp; 1 the whole pack).
export const FIX = {
  volt_mode: {
    0: 'Je Zelle', 1: 'Gesamt (Pack)',
  },
};
