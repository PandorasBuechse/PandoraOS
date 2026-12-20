# PandoraOS Doom: doomgeneric + chocolate-doom's OPL music, for the VRX Pro.
CC      := aarch64-linux-gnu-gcc
BUILD   ?= build
DG      := ../doomgeneric/doomgeneric
TA      := ../../kg/third_party/tinyalsa
CFLAGS  := -O2 -g -std=gnu99 -DFEATURE_SOUND -DNORMALUNIX -DLINUX -D_DEFAULT_SOURCE \
           -DDOOMGENERIC_RESX=320 -DDOOMGENERIC_RESY=200 -include pandora_compat.h \
           -I. -I$(DG) -I$(TA)/include -w -ffunction-sections -fdata-sections
LDFLAGS := -static -Wl,--gc-sections -s
DOOM    := dummy am_map doomdef doomstat dstrings d_event d_items d_iwad d_loop d_main d_mode d_net \
           f_finale f_wipe g_game hu_lib hu_stuff info i_cdmus i_endoom i_joystick i_scale i_sound \
           i_system i_timer memio m_argv m_bbox m_cheat m_config m_controls m_fixed m_menu m_misc \
           m_random p_ceilng p_doors p_enemy p_floor p_inter p_lights p_map p_maputl p_mobj p_plats \
           p_pspr p_saveg p_setup p_sight p_spec p_switch p_telept p_tick p_user r_bsp r_data r_draw \
           r_main r_plane r_segs r_sky r_things sha1 sounds statdump st_lib st_stuff s_sound tables \
           v_video wi_stuff w_checksum w_file w_main w_wad z_zone w_file_stdc i_input i_video \
           doomgeneric mus2mid
OBJS    := $(addprefix $(BUILD)/dg_,$(addsuffix .o,$(DOOM))) \
           $(BUILD)/doomgeneric_pandora.o $(BUILD)/opl_pandora.o $(BUILD)/opl.o $(BUILD)/opl3.o $(BUILD)/opl_queue.o \
           $(BUILD)/i_oplmusic.o $(BUILD)/midifile.o \
           $(BUILD)/ta_pcm.o $(BUILD)/ta_pcm_hw.o $(BUILD)/ta_limits.o $(BUILD)/ta_no_plugins.o

pandora-doom: $(OBJS)
	$(CC) $(LDFLAGS) -o $@ $(OBJS) -lm -lpthread
$(BUILD)/dg_%.o: $(DG)/%.c | $(BUILD)
	$(CC) $(CFLAGS) -c -o $@ $<
$(BUILD)/ta_%.o: $(TA)/%.c | $(BUILD)
	$(CC) $(CFLAGS) -c -o $@ $<
$(BUILD)/%.o: %.c | $(BUILD)
	$(CC) $(CFLAGS) -c -o $@ $<
$(BUILD):
	mkdir -p $(BUILD)
clean:
	rm -rf build build-host pandora-doom pandora-doom-host
