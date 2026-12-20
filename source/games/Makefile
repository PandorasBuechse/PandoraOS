# PandoraOS games for the VRX Pro (aarch64, static). The cores first: build_cores.sh arm
# (QuickNES and Gambatte from libretro as static archives in cores-arm/).
CC   = aarch64-linux-gnu-gcc
CXX  = aarch64-linux-gnu-g++
TA   ?= ../kestrel-gnd/third_party/tinyalsa
CORES ?= cores-arm
CFLAGS := -O2 -std=gnu99 -D_DEFAULT_SOURCE -I. -Iminiz -I$(TA)/include -ffunction-sections -fdata-sections
LDFLAGS := -static -Wl,--gc-sections -s
TAO := ta_pcm.o ta_pcm_hw.o ta_limits.o ta_no_plugins.o
MZO := mz_miniz.o mz_miniz_tdef.o mz_miniz_tinfl.o mz_miniz_zip.o
all: pandora-arcade pandora-nes pandora-gb
ta_%.o: $(TA)/%.c
	$(CC) $(CFLAGS) -w -c -o $@ $<
mz_%.o: miniz/%.c
	$(CC) $(CFLAGS) -w -c -o $@ $<
pio.o: pandora_io.c pandora_io.h
	$(CC) $(CFLAGS) -c -o $@ $<
rf.o: retro_frontend.c libretro.h pandora_io.h
	$(CC) $(CFLAGS) -c -o $@ $<
pandora-arcade: arcade.c pio.o $(TAO)
	$(CC) $(CFLAGS) $(LDFLAGS) -o $@ arcade.c pio.o $(TAO) -lm -lpthread
pandora-nes: rf.o pio.o $(MZO) $(TAO)
	$(CXX) $(LDFLAGS) -o $@ rf.o pio.o $(MZO) $(TAO) $(CORES)/libquicknes.a -lm -lpthread
pandora-gb: rf.o pio.o $(MZO) $(TAO)
	$(CXX) $(LDFLAGS) -o $@ rf.o pio.o $(MZO) $(TAO) $(CORES)/libgambatte.a -lm -lpthread
clean:
	rm -f *.o pandora-arcade pandora-nes pandora-gb
