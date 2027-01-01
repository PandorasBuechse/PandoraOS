// Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
// GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).
// The fpvOS Flasher's own flashFirmware. On the phone its battery is looked at first:
// the unit lives on it as well, and nothing has been sent yet.
import { flashFirmware as flash } from './fpvos/flasher.js';

export async function flashFirmware(...a) {
  await window.HANDY?.power();
  return flash(...a);
}
