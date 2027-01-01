// Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
// GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).

//go:build !windows

package main

import (
	"bytes"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/binary"
	"hash/crc32"
	"io"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"golang.org/x/crypto/ssh"
)

// A P1 under OpenIPC, for the scripts to run on: files for /proc, /sys and the
// partitions, stand-ins for the UBI tools, and OpenIPC's real openipc-bsel on
// two GPT images. PANDORA_OPENIPC_SIM names the folder with bsel and bsel-air
// (openipc-bsel of either unit's source, built for this PC), chk (fpvOS's own
// reading of the two tables, layout.h) and mk.py (makes the tables).
type fakeP1 struct {
	t        *testing.T
	dir, sim string
	run, oth string
	num      map[string]string
	env      []string
	unit     *openipcUnit
}

func write(t *testing.T, p, s string) {
	t.Helper()
	os.MkdirAll(filepath.Dir(p), 0o755)
	if err := os.WriteFile(p, []byte(s), 0o755); err != nil {
		t.Fatal(err)
	}
}

func stockKernel() []byte {
	data := bytes.Repeat([]byte("kernel"), 5000)
	h := make([]byte, 64)
	binary.BigEndian.PutUint32(h, 0x27051956)
	binary.BigEndian.PutUint32(h[12:], uint32(len(data)))
	binary.BigEndian.PutUint32(h[24:], crc32.ChecksumIEEE(data))
	binary.BigEndian.PutUint32(h[4:], crc32.ChecksumIEEE(h))
	o := make([]byte, 64)
	copy(o, "OTRA")
	return append(append(append(o, h...), data...), bytes.Repeat([]byte{0xff}, 4096)...)
}

func stockTree() []byte {
	d := make([]byte, 512)
	binary.BigEndian.PutUint32(d, 0xd00dfeed)
	binary.BigEndian.PutUint32(d[4:], 256)
	copy(d[64:], "Artosyn, Proxima Development Board")
	return d
}

func sdkJSON(version, product string) string {
	return "{\n\t\"hardware_version\":     \"v2.0\",\n\t\"software_version\":     \"" + version + "\",\n\t\"product_version\":      \"" + product + "\"\n}\n"
}

const sdkFile = "stock/usr/usrdata/sdk_version.json"

func newP1(t *testing.T, board, bank, slot, last string) *fakeP1 {
	t.Helper()
	sim := os.Getenv("PANDORA_OPENIPC_SIM")
	if sim == "" {
		t.Skip("PANDORA_OPENIPC_SIM is not set")
	}
	d := t.TempDir()
	u := *openipcUnits[board]
	v := &fakeP1{t: t, dir: d, sim: sim, run: bank, oth: string("10"[bank[0]-'0']), num: map[string]string{}, unit: &u}
	size := map[string]string{"gpt": "00040000", "kernel": "00600000", "dtb": "00060000", "userapp": "02d00000", "usr_data": "00600000"}
	mtd := "dev:    size   erasesize  name\n"
	for i, n := range strings.Fields("nand spl0 spl1 spl2 spl3 gpt0 gpt1 vendor factory env0 env1 uboot0 uboot1 kernel0 kernel1 dtb0 dtb1 userapp0 userapp1 usr_data usr_log") {
		s := size[strings.TrimRight(n, "01")]
		if s == "" {
			s = "00080000"
		}
		v.num[n] = "mtd" + strconv.Itoa(i)
		mtd += v.num[n] + ": " + s + " 00020000 \"" + n + "\"\n"
	}
	v.set("proc/mtd", mtd)
	v.set("proc/device-tree/model", u.model+"\x00")
	v.set("proc/mounts", "/dev/root /rom squashfs ro 0 0\n")
	v.set("proc/self/mountinfo", "20 1 254:0 / /rom ro,relatime - squashfs /dev/root ro\n")
	v.set("sys/class/block/ubiblock0_0/dev", "254:0\n")
	bsel, ebs, product, version := "bsel", "232", "P1_GND_COMMON", "2.1.4.rel"
	if board == "p1-air" {
		bsel, ebs, product, version = "bsel-air", "199", "P1_SKY", "2.1.2.rel"
		v.set("proc/mounts", "ubi0:rootfs /rom ubifs ro,relatime 0 0\n")
		os.RemoveAll(d + "/sys/class/block")
		v.set("sys/bus/i2c/drivers/sc231ai/0-001a/name", "")
	}
	os.MkdirAll(d+"/tmp", 0o755)
	v.set("sys/class/ubi/ubi0/mtd_num", strings.TrimPrefix(v.num["userapp"+bank], "mtd")+"\n")
	for k, s := range map[string]string{"name": "rootfs", "type": "dynamic", "reserved_ebs": ebs, "usable_eb_size": "126976"} {
		v.set("sys/class/ubi/ubi0_0/"+k, s+"\n")
	}
	v.set("sys/class/ubi/ubi0_1/name", "rootfs_data\n")
	v.set("other", "userapp\n")
	v.set(sdkFile, sdkJSON(version, product))
	v.set(v.num["kernel"+v.oth], string(stockKernel()))
	v.set(v.num["dtb"+v.oth], string(stockTree()))
	c := exec.Command("python3", sim+"/mk.py", last, bank, slot)
	c.Dir = d
	if out, err := c.CombinedOutput(); err != nil {
		t.Fatal(string(out))
	}
	// Each change is logged; "cut" holding n pulls the power (kills every script)
	// right before the n-th one, n+ right after it.
	pre := "#!/bin/sh\nR=" + d + "\nU=$R/sys/class/ubi\nB=" + sim + "/" + bsel + "\n"
	change := `n=$(($(cat $R/n 2>/dev/null || echo 0) + 1)); echo $n > $R/n
echo "$(basename $0) $*" >> $R/log
cut=$(cat $R/cut 2>/dev/null)
[ "$cut" = "$n" ] && { kill -9 0; }
after() { [ "$cut" = "$n+" ] && kill -9 0; }
`
	v.set("bin/openipc-bsel", pre+`case "$1" in
check_cmdline) echo "check_cmdline: bank=`+bank+`"; exit `+bank+` ;;
set) ;;
*) exec $B -f $R/g0 -g $R/g1 "$@" ;;
esac
`+change+`[ -e $R/nobsel ] && exit 1
if [ -e $R/halfbsel ]; then # the new table written, the old one not erased yet
	cp $R/g0 $R/s0; cp $R/g1 $R/s1
	$B -f $R/s0 -g $R/s1 "$@" >/dev/null
	if [ "$(tail -c +513 $R/g0 | head -c 3 | tr -d '\0\377')" = EFI ]; then cp $R/s1 $R/g1; else cp $R/s0 $R/g0; fi
	after; exit 1
fi
$B -f $R/g0 -g $R/g1 "$@"; r=$?
after; exit $r
`)
	v.set("bin/ubirename", pre+change+`[ -e $R/norename ] && exit 1
[ "$1 $2 $3" = "/dev/ubi0 rootfs userapp" ] || exit 1
echo userapp > $U/ubi0_0/name
after; exit 0
`)
	v.set("bin/ubiattach", pre+`[ "$1 $3 $4" = "-m -d 7" ] || exit 1
mkdir -p $U/ubi7 $U/ubi7_0 $R/dev; echo $2 > $U/ubi7/mtd_num; cp $R/other $U/ubi7_0/name; : > $R/dev/ubi7_0
`)
	v.set("bin/ubidetach", pre+`[ "$*" = "-d 7" ] && [ ! -e $R/dev/ubiblock7_0 ] || exit 1
rm -rf $U/ubi7 $U/ubi7_0 $R/dev/ubi7_0
`)
	v.set("bin/ubiblock", pre+`[ "$2" = /dev/ubi7_0 ] || exit 1
if [ "$1" = --create ]; then : > $R/dev/ubiblock7_0; else [ ! -e $R/mounted ] && rm $R/dev/ubiblock7_0; fi
`)
	v.set("bin/mount", pre+`[ "$1 $2 $3 $4 $5" = "-t squashfs -o ro /dev/ubiblock7_0" ] || exit 1
cp -a $R/stock/. $6/ && : > $R/mounted
`)
	v.set("bin/umount", pre+"[ -e $R/mounted ] && rm -rf $1 $R/mounted\n")
	v.set("bin/nanddump", pre+"for a; do f=$a; done; cat $R/${f#/dev/}\n")
	v.set("bin/flash_erase", pre+change+`tr '\0' '\377' < /dev/zero | head -c 9000 > $R/${2#/dev/}
after; exit 0
`)
	v.set("bin/nandwrite", pre+change+`cp "$4" $R/${3#/dev/}
after; exit 0
`)
	// what the image's own userapp says of itself, taken out of it beforehand
	v.set("bin/ubiformat", pre+`[ "$2 $3 $4 $5 $6" = "-y -q -f - -S" ] || exit 1
`+change+`cat > $R/${1#/dev/}
[ "$(sha256sum < $R/${1#/dev/})" = "$(sha256sum < $R/image/userapp0)" ] || exit 1
echo userapp > $R/other; rm -rf $R/stock; mkdir -p $R/stock/usr/usrdata; cp $R/image/sdk_version.json $R/stock/usr/usrdata/
after; exit 0
`)
	v.set("bin/reboot", pre+change)
	v.set("bin/sync", "#!/bin/sh\n") // the PC's disks have no part in this
	v.set("proc/meminfo", "MemTotal: 121000 kB\nMemAvailable:   81000 kB\n")
	v.env = append(os.Environ(), "PANDORA_TEST_ROOT="+d, "PANDORA_TEST_BIN="+d+"/bin")
	v.listen("127.0.0.1:0")
	return v
}

// listen: an SSH server with OpenIPC's login that runs what it is sent.
func (v *fakeP1) listen(at string) {
	_, key, _ := ed25519.GenerateKey(rand.Reader)
	sg, _ := ssh.NewSignerFromKey(key)
	cfg := &ssh.ServerConfig{PasswordCallback: func(c ssh.ConnMetadata, p []byte) (*ssh.Permissions, error) {
		want := v.read("password")
		if want == "" {
			want = "12345"
		}
		if c.User() == "root" && string(p) == want {
			return nil, nil
		}
		return nil, os.ErrPermission
	}}
	cfg.AddHostKey(sg)
	l, err := net.Listen("tcp", at)
	if err != nil {
		v.t.Fatal(err)
	}
	v.t.Cleanup(func() { l.Close() })
	v.unit.addr = l.Addr().String()
	go func() {
		for {
			c, err := l.Accept()
			if err != nil {
				return
			}
			go v.serve(c, cfg)
		}
	}()
}

func (v *fakeP1) serve(c net.Conn, cfg *ssh.ServerConfig) {
	defer c.Close()
	_, chans, reqs, err := ssh.NewServerConn(c, cfg)
	if err != nil {
		return
	}
	go ssh.DiscardRequests(reqs)
	for nc := range chans {
		ch, rq, _ := nc.Accept()
		go func() {
			for r := range rq {
				if r.Type != "exec" {
					r.Reply(false, nil)
					continue
				}
				r.Reply(true, nil)
				x := exec.Command("/bin/sh", "-c", string(r.Payload[4:]))
				x.Env, x.Stdout, x.Stderr = v.env, ch, ch.Stderr()
				x.SysProcAttr = &syscall.SysProcAttr{Setpgid: true} // so that "kill 0" ends there
				in, _ := x.StdinPipe()
				go func() { io.Copy(in, ch); in.Close() }()
				if x.Run() != nil {
					c.Close() // the power went: the connection goes with it
					return
				}
				ch.SendRequest("exit-status", false, []byte{0, 0, 0, 0})
				ch.Close()
			}
		}()
	}
}

func (v *fakeP1) set(name, s string) { write(v.t, v.dir+"/"+name, s) }
func (v *fakeP1) read(name string) string {
	b, _ := os.ReadFile(v.dir + "/" + name)
	return strings.TrimSpace(string(b))
}

const ownName = "sys/class/ubi/ubi0_0/name"

// starts: what the unit would start after a power cut now, by fpvOS's reading
// of the two tables; "" if nothing.
func (v *fakeP1) starts() string {
	out, _ := exec.Command(v.sim+"/chk", v.dir+"/g0", v.dir+"/g1").Output()
	f := strings.Fields(string(out))
	switch {
	case len(f) != 5 || f[0] != "accepted":
		return ""
	case f[4] == v.oth:
		return "stock"
	case v.read(ownName) == "rootfs":
		return "openipc"
	}
	return ""
}

func (v *fakeP1) untouched(what string) {
	v.t.Helper()
	if l := v.read("log"); l != "" {
		v.t.Errorf("%s: changed: %s", what, l)
	}
	for _, p := range []string{"sys/class/ubi/ubi7", "mounted", "dev/ubiblock7_0", "tmp/sysupgrade/pandora"} {
		if _, err := os.Stat(v.dir + "/" + p); err == nil {
			v.t.Errorf("%s: left behind: %s", what, p)
		}
	}
}

func quiet(string, int64, int64) {}

var bothP1 = []string{"p1-gnd", "p1-air"}

func TestOpenipcSwitch(t *testing.T) {
	for _, board := range bothP1 {
		for _, last := range []string{"3ffff", "3f7ff"} {
			for _, bank := range []string{"0", "1"} {
				for _, slot := range []string{"0", "1"} {
					v := newP1(t, board, bank, slot, last)
					st, err := v.unit.do(false, quiet)
					if err != nil || v.unit.versions[st.Stock+".rel"] == "" || st.Switched || (st.Camera == "sc231ai") != (board == "p1-air") {
						t.Fatal(board, st, err)
					}
					v.untouched("check")
					if v.starts() != "openipc" {
						t.Fatal("starts", v.starts())
					}
					if st, err = v.unit.do(true, quiet); err != nil || !st.Switched {
						t.Fatal(st, err)
					}
					if v.starts() != "stock" || v.read(ownName) != "userapp" ||
						v.read("log") != "openipc-bsel set "+v.oth+"\nubirename /dev/ubi0 rootfs userapp" {
						t.Fatal(v.starts(), v.read("log"))
					}
					if st, err = v.unit.do(true, quiet); err != nil || !st.Switched || strings.Count(v.read("log"), "\n") != 1 {
						t.Fatal("a second time", st, err, v.read("log"))
					}
				}
			}
		}
	}
}

// The power goes before or after each change: something must start, and a cut
// that only took the connection must go on from there.
func TestOpenipcCut(t *testing.T) {
	for _, board := range bothP1 {
		for cut, want := range map[string]string{"1": "openipc", "1+": "stock", "2": "stock", "2+": "stock"} {
			v := newP1(t, board, "1", "0", "3ffff")
			v.set("cut", cut)
			if _, err := v.unit.do(true, quiet); err == nil || !strings.Contains(err.Error(), "abgerissen") {
				t.Fatal(cut, err)
			}
			if v.starts() != want {
				t.Fatalf("%s, cut %s: starts %q", board, cut, v.starts())
			}
			os.Remove(v.dir + "/cut")
			if st, err := v.unit.do(true, quiet); err != nil || !st.Switched || v.starts() != "stock" || v.read(ownName) != "userapp" {
				t.Fatalf("%s, cut %s, again: %v %v", board, cut, st, err)
			}
		}
	}
}

func TestOpenipcStepFails(t *testing.T) {
	for file, want := range map[string]string{"nobsel": "bleibt aktiv", "norename": "bleibt aktiv", "halfbsel": "halb"} {
		v := newP1(t, "p1-gnd", "0", "1", "3ffff")
		v.set(file, "")
		_, err := v.unit.do(true, quiet)
		if err == nil || !strings.Contains(err.Error(), want) {
			t.Fatal(file, err)
		}
		// halfbsel: either table may count, so OpenIPC's bank must still start
		if v.read(ownName) != "rootfs" || file != "halfbsel" && v.starts() != "openipc" {
			t.Fatal(file, v.starts(), v.read("log"))
		}
	}
}

func TestOpenipcRefuses(t *testing.T) {
	type tc struct {
		board string
		f     func(v *fakeP1)
		want  string
	}
	g, a := "p1-gnd", "p1-air"
	for name, c := range map[string]tc{
		"other unit":    {g, func(v *fakeP1) { v.set("proc/device-tree/model", "Artosyn Proxima-9311 (BetaFPV VR04)\x00") }, "nicht als P1 HD VRX"},
		"openipc twice": {g, func(v *fakeP1) { v.set("other", "rootfs\n") }, "Auf beiden Speichern"},
		"air twice":     {a, func(v *fakeP1) { v.set("other", "rootfs\n") }, "Auf beiden Speichern"},
		"old stock":     {g, func(v *fakeP1) { v.set(sdkFile, sdkJSON("1.0.44.rel", "P1_GND_COMMON")) }, "Version 1.0.44"},
		"air stock":     {g, func(v *fakeP1) { v.set(sdkFile, sdkJSON("2.1.4.rel", "P1_SKY")) }, "keine lesbare"},
		"aio stock":     {a, func(v *fakeP1) { v.set(sdkFile, sdkJSON("2.1.2.rel", "P1_SKY_AIO")) }, "keine lesbare"},
		"aio":           {a, func(v *fakeP1) { v.set("proc/mtd", "mtd0: 00010000 00010000 \"gpt\"\n") }, "AIO"},
		"camera": {a, func(v *fakeP1) {
			os.RemoveAll(v.dir + "/sys/bus/i2c/drivers/sc231ai")
			v.set("sys/bus/i2c/drivers/nt99235/0-001a/name", "")
			v.set("sys/module/nt99235/parameters/bringup", "3\n")
		}, "NT99235"},
		"no version":     {g, func(v *fakeP1) { os.Remove(v.dir + "/" + sdkFile) }, "keine lesbare"},
		"root damaged":   {g, func(v *fakeP1) { v.set("bin/find", "#!/bin/sh\necho 'read error' >&2; exit 1\n") }, "keine lesbare"},
		"kernel damaged": {g, func(v *fakeP1) { k := stockKernel(); k[9000] ^= 1; v.set(v.num["kernel"+v.oth], string(k)) }, "beschädigt"},
		"kernel erased":  {a, func(v *fakeP1) { v.set(v.num["kernel"+v.oth], strings.Repeat("\xff", 9000)) }, "beschädigt"},
		"tree erased":    {g, func(v *fakeP1) { v.set(v.num["dtb"+v.oth], strings.Repeat("\xff", 9000)) }, "beschädigt"},
		"no root":        {g, func(v *fakeP1) { v.set("proc/self/mountinfo", "20 1 0:3 / / rw - tmpfs tmpfs rw\n") }, "root mount"},
		"air no root":    {a, func(v *fakeP1) { v.set("proc/mounts", "tmpfs / tmpfs rw 0 0\n") }, "root mount"},
		"layout":         {g, func(v *fakeP1) { v.set("proc/mtd", strings.Replace(v.read("proc/mtd"), "02d00000", "02c00000", 1)) }, "layout userapp0"},
		"small volume":   {g, func(v *fakeP1) { v.set("sys/class/ubi/ubi0_0/reserved_ebs", "150\n") }, "rootfs 150"},
		"no tables": {g, func(v *fakeP1) {
			v.set("g0", strings.Repeat("\xff", 1<<18))
			v.set("g1", strings.Repeat("\xff", 1<<18))
		}, "nicht eindeutig"},
		"update running": {g, func(v *fakeP1) { v.set("tmp/sysupgrade/part", "") }, "gerade ein Update"},
		"password":       {g, func(v *fakeP1) { v.set("password", "secret") }, "Passwort"},
	} {
		v := newP1(t, c.board, "0", "0", "3ffff")
		c.f(v)
		st, err := v.unit.do(false, quiet)
		if err == nil && st.File != "" { // no stock there: it would be fetched
			err = errNoStock{st.Why}
		} else if err != nil {
			_, err = v.unit.do(true, quiet)
		}
		if err == nil || !strings.Contains(err.Error(), c.want) || !strings.Contains(err.Error(), "nichts verändert") {
			t.Errorf("%s: %v", name, err)
		}
		v.untouched(name)
	}
	v := newP1(t, a, "0", "0", "3ffff") // an older build: bound without looking
	os.RemoveAll(v.dir + "/sys/bus/i2c/drivers/sc231ai")
	v.set("sys/bus/i2c/drivers/nt99235/0-001a/name", "")
	v.set("sys/module/nt99235/parameters/bringup", "0\n")
	if st, err := v.unit.do(false, quiet); err != nil || st.Camera != "" {
		t.Error("unknown camera", st, err)
	}
	v.set("sys/module/nt99235/parameters/bringup", "3\n")
	v.unit.cams = []string{"sc231ai"}
	if _, err := v.unit.do(true, quiet); err == nil || !strings.Contains(err.Error(), "kann nur die SC231AI") {
		t.Error("NT99235, package without it:", err)
	}
	v.untouched("NT99235")
	v.unit.cams = []string{"sc231ai", "nt99235"}
	if st, err := v.unit.do(false, quiet); err != nil || st.Camera != "nt99235" {
		t.Error("NT99235, package with both:", st, err)
	}
}

func TestOpenipcUSB(t *testing.T) {
	d := func(ids ...string) (l []usbDev) {
		for _, i := range ids {
			l = append(l, usbDev{ID: i + `\X`})
		}
		return
	}
	for _, c := range []struct {
		devs []usbDev
		want string
	}{{d(usbFpvos), ""}, {d(), "Kein Gerät"}, {d(usbP1Stock), "Original-Firmware"}, {d(usbFpvos, usbP1Stock), "mehrere"}, {d(usbFpvos, usbFpvos), "mehrere"}, {d(usbLoader), "Lademodus"}} {
		err := openipcUSB(c.devs)
		if (err == nil) != (c.want == "") || err != nil && !strings.Contains(err.Error(), c.want) {
			t.Error(c.devs, err)
		}
	}
}

// Not a test: the stand-in for the browser tests, until it is stopped.
func TestOpenipcServe(t *testing.T) {
	at := os.Getenv("OPENIPC_SERVE")
	if at == "" {
		t.Skip()
	}
	v := newP1(t, os.Getenv("OPENIPC_BOARD"), "1", "1", "3ffff")
	if os.Getenv("OPENIPC_NOSTOCK") != "" {
		v.noStock()
	}
	v.listen(at)
	os.WriteFile(os.Getenv("OPENIPC_SERVE_DIR"), []byte(v.dir), 0o644)
	time.Sleep(4 * time.Minute)
}
