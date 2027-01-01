// Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
// GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).

package main

import (
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

// ------------------------------------------------ Windows' network card --

const aioEnum = `SYSTEM\CurrentControlSet\Enum\`

// aioCard: the index of the network card Windows made for the unit's USB network.
func aioCard() (*net.Interface, error) {
	devs, err := p1USB()
	if err != nil {
		return nil, err
	}
	for _, d := range devs {
		if !strings.HasPrefix(d.ID, usbP1Stock+`&MI_`) {
			continue
		}
		k, err := registry.OpenKey(registry.LOCAL_MACHINE, aioEnum+d.ID, registry.QUERY_VALUE)
		if err != nil {
			continue
		}
		drv, _, err := k.GetStringValue("Driver")
		k.Close()
		if err != nil {
			continue
		}
		if k, err = registry.OpenKey(registry.LOCAL_MACHINE, `SYSTEM\CurrentControlSet\Control\Class\`+drv, registry.QUERY_VALUE); err != nil {
			continue
		}
		id, _, err := k.GetStringValue("NetCfgInstanceId")
		k.Close()
		if err != nil {
			continue
		}
		guid, err := windows.GUIDFromString(id)
		if err != nil {
			continue
		}
		var luid uint64
		var index uint32
		if r, _, _ := procGuidToLuid.Call(uintptr(unsafe.Pointer(&guid)), uintptr(unsafe.Pointer(&luid))); r != 0 {
			continue
		}
		if r, _, _ := procLuidToIndex.Call(uintptr(unsafe.Pointer(&luid)), uintptr(unsafe.Pointer(&index))); r != 0 {
			continue
		}
		if i, err := net.InterfaceByIndex(int(index)); err == nil {
			return i, nil
		}
	}
	return nil, errors.New("no network card")
}

var (
	iphlp           = windows.NewLazySystemDLL("iphlpapi.dll")
	procGuidToLuid  = iphlp.NewProc("ConvertInterfaceGuidToLuid")
	procLuidToIndex = iphlp.NewProc("ConvertInterfaceLuidToIndex")
)

func aioHasAddr(i *net.Interface) bool {
	l, _ := i.Addrs()
	for _, a := range l {
		if n, ok := a.(*net.IPNet); ok && n.IP.String() == aioPC {
			return true
		}
	}
	return false
}

// network: the PC's address on the unit's network card. BETAFPV's firmware hands
// out none. It is kept until the unit is unplugged or the PC restarts (store=active).
func (aioReal) network(say sayFunc) error {
	var card *net.Interface
	var err error
	for end := time.Now().Add(openipcWait); ; time.Sleep(time.Second) {
		if card, err = aioCard(); err == nil {
			break
		}
		if time.Now().After(end) {
			p1Log("aio: " + err.Error())
			return errors.New("Windows hat für das Gerät keine Netzwerkverbindung eingerichtet. Ein anderes USB-Kabel oder einen anderen Anschluss probieren und nochmal versuchen." + aioNoFlash)
		}
	}
	p1Log(fmt.Sprintf("aio: network card %d %s", card.Index, card.Name))
	if aioHasAddr(card) {
		return nil
	}
	say("Windows fragt nach der Erlaubnis für die USB-Verbindung: mit <b>Ja</b> bestätigen (blinkt vielleicht nur unten in der Taskleiste)", 0, 0)
	sys, err := windows.GetSystemDirectory()
	if err != nil {
		return err
	}
	code, err := aioElevated(filepath.Join(sys, "netsh.exe"), fmt.Sprintf("interface ipv4 add address name=%d address=%s mask=255.255.255.0 store=active", card.Index, aioPC))
	if err != nil {
		return err
	}
	for end := time.Now().Add(15 * time.Second); time.Now().Before(end); time.Sleep(500 * time.Millisecond) { // Windows checks a new address first
		if c, err := aioCard(); err == nil && aioHasAddr(c) {
			time.Sleep(4 * time.Second)
			return nil
		}
	}
	p1Log(fmt.Sprintf("aio: netsh: %d", code))
	return errors.New("Windows hat die Adresse " + aioPC + " für die USB-Verbindung nicht angenommen. Vielleicht benutzt sie schon ein anderes Netz am PC: WLAN und Netzwerkkabel kurz trennen und nochmal versuchen." + aioNoFlash)
}

type shellExecuteInfo struct {
	size     uint32
	mask     uint32
	hwnd     windows.Handle
	verb     *uint16
	file     *uint16
	params   *uint16
	dir      *uint16
	show     int32
	instApp  windows.Handle
	idList   uintptr
	class    *uint16
	keyClass windows.Handle
	hotKey   uint32
	icon     windows.Handle
	process  windows.Handle
}

var procShellExecuteEx = windows.NewLazySystemDLL("shell32.dll").NewProc("ShellExecuteExW")

// aioElevated: a program with admin rights (one question by Windows), its exit code.
func aioElevated(exe, args string) (uint32, error) {
	verb, _ := windows.UTF16PtrFromString("runas")
	file, err := windows.UTF16PtrFromString(exe)
	if err != nil {
		return 0, err
	}
	params, err := windows.UTF16PtrFromString(args)
	if err != nil {
		return 0, err
	}
	i := shellExecuteInfo{mask: 0x40 | 0x100, verb: verb, file: file, params: params} // NOCLOSEPROCESS, NOASYNC
	i.size = uint32(unsafe.Sizeof(i))
	if r, _, err := procShellExecuteEx.Call(uintptr(unsafe.Pointer(&i))); r == 0 {
		if err == windows.ERROR_CANCELLED {
			return 0, errors.New("Ohne die Erlaubnis von Windows geht es nicht weiter. Nochmal versuchen und die Windows-Frage mit „Ja“ beantworten." + aioNoFlash)
		}
		return 0, err
	}
	if i.process == 0 {
		return 0, errors.New("no process")
	}
	defer windows.CloseHandle(i.process)
	if r, err := windows.WaitForSingleObject(i.process, 5*60*1000); err != nil || r != 0 {
		return 0, errors.New("Windows ist mit dem Treiber nicht fertig geworden. Den PC neu starten und nochmal versuchen." + aioNoFlash)
	}
	var code uint32
	err = windows.GetExitCodeProcess(i.process, &code)
	return code, err
}

// ------------------------------------------------------- the USB loader --

// aioDriver: fpvOS's small WinUSB installer (libwdi). It is part of the Flasher
// Companion, which the patcher has anyway: a fixed piece of a file whose checksum is fixed.
func aioDriver(say sayFunc) (string, error) {
	what := "Hole das Hilfsprogramm von fpvOS"
	say(what, 0, p1HelperSize)
	exe, err := p1HelperPath(func(d, t int64) { say(what, d, t) })
	if err != nil {
		return "", err
	}
	b, err := aioDriverFrom(exe)
	if err != nil {
		return "", err
	}
	p := filepath.Join(cacheDir(), "fpvos-winusb-0.1.3.exe")
	if sha256File(p) == aioDriverSHA {
		return p, nil
	}
	return p, os.WriteFile(p, b, 0o755)
}

func aioLoaderDev() (string, string) {
	devs, _ := p1USB()
	for _, d := range devs {
		if strings.HasPrefix(d.ID, usbLoader+`\`) {
			k, err := registry.OpenKey(registry.LOCAL_MACHINE, aioEnum+d.ID, registry.QUERY_VALUE)
			if err != nil {
				return d.ID, ""
			}
			s, _, _ := k.GetStringValue("Service")
			k.Close()
			return d.ID, strings.ToUpper(s)
		}
	}
	return "", ""
}

var (
	winusb       = windows.NewLazySystemDLL("winusb.dll")
	wuInitialize = winusb.NewProc("WinUsb_Initialize")
	wuFree       = winusb.NewProc("WinUsb_Free")
	wuInterface  = winusb.NewProc("WinUsb_QueryInterfaceSettings")
	wuPipe       = winusb.NewProc("WinUsb_QueryPipe")
	wuAssociated = winusb.NewProc("WinUsb_GetAssociatedInterface")
	wuRead       = winusb.NewProc("WinUsb_ReadPipe")
	wuWrite      = winusb.NewProc("WinUsb_WritePipe")
	wuOverlapped = winusb.NewProc("WinUsb_GetOverlappedResult")
	wuAbort      = winusb.NewProc("WinUsb_AbortPipe")
)

type aioUSB struct {
	file        windows.Handle
	dev, iface  uintptr // the same unless the HID interface is not the first
	in, outPipe uint8
	q           chan []byte
	quit        chan struct{}
	once        sync.Once
	ended       sync.WaitGroup
}

func (aioReal) loader(say sayFunc, wait time.Duration) (aioPort, error) {
	id, service := aioLoaderDev()
	for end := time.Now().Add(wait); id == ""; id, service = aioLoaderDev() {
		if time.Now().After(end) {
			return nil, errors.New("Das Gerät ist nicht im Lademodus aufgetaucht." + aioUnplug)
		}
		time.Sleep(500 * time.Millisecond)
	}
	if service != "WINUSB" {
		exe, err := aioDriver(say)
		if err != nil {
			return nil, err
		}
		say("Windows fragt nach dem USB-Treiber: mit <b>Ja</b> bestätigen (blinkt vielleicht nur unten in der Taskleiste)", 0, 0)
		code, err := aioElevated(exe, fmt.Sprintf(`--vid 0x1D6B --pid 0x0100 --type 0 --name "P1 AIO USB loader" --manufacturer fpvOS --silent --dest "%s"`, filepath.Join(cacheDir(), "winusb")))
		if err != nil {
			return nil, err
		}
		p1Log(fmt.Sprintf("aio: driver: %d", code))
		for end := time.Now().Add(20 * time.Second); ; time.Sleep(500 * time.Millisecond) {
			if id, service = aioLoaderDev(); service == "WINUSB" {
				break
			}
			if time.Now().After(end) {
				return nil, errors.New("Windows hat den USB-Treiber für den Lademodus nicht bekommen. Gerät stromlos machen, wieder anstecken, nochmal versuchen und die Windows-Frage mit „Ja“ beantworten.")
			}
		}
	}
	var last error
	for i := 0; i < 20; i++ { // its interface comes up shortly after the driver
		p, err := aioOpenUSB(id)
		if err == nil {
			return p, nil
		}
		last = err
		time.Sleep(500 * time.Millisecond)
	}
	p1Log("aio: winusb: " + last.Error())
	return nil, errAioLoader
}

func aioOpenUSB(id string) (*aioUSB, error) {
	k, err := registry.OpenKey(registry.LOCAL_MACHINE, aioEnum+id+`\Device Parameters`, registry.QUERY_VALUE)
	if err != nil {
		return nil, err
	}
	l, _, err := k.GetStringsValue("DeviceInterfaceGUIDs")
	k.Close()
	if err != nil || len(l) == 0 {
		return nil, fmt.Errorf("no interface: %v", err)
	}
	guid, err := windows.GUIDFromString(l[0])
	if err != nil {
		return nil, err
	}
	paths, err := windows.CM_Get_Device_Interface_List(id, &guid, windows.CM_GET_DEVICE_INTERFACE_LIST_PRESENT)
	if err != nil || len(paths) == 0 || paths[0] == "" {
		return nil, fmt.Errorf("no path: %v", err)
	}
	name, err := windows.UTF16PtrFromString(paths[0])
	if err != nil {
		return nil, err
	}
	u := &aioUSB{q: make(chan []byte, 64), quit: make(chan struct{})}
	if u.file, err = windows.CreateFile(name, windows.GENERIC_READ|windows.GENERIC_WRITE, windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE, nil, windows.OPEN_EXISTING, windows.FILE_FLAG_OVERLAPPED, 0); err != nil {
		return nil, err
	}
	if r, _, err := wuInitialize.Call(uintptr(u.file), uintptr(unsafe.Pointer(&u.dev))); r == 0 {
		windows.CloseHandle(u.file)
		return nil, err
	}
	u.iface = u.dev
	for n := uintptr(0); ; n++ { // the HID one, with its two interrupt pipes
		var d [9]byte // USB_INTERFACE_DESCRIPTOR
		if r, _, _ := wuInterface.Call(u.iface, 0, uintptr(unsafe.Pointer(&d[0]))); r != 0 && d[5] == 3 {
			for i := uintptr(0); i < uintptr(d[4]); i++ {
				var p struct { // WINUSB_PIPE_INFORMATION
					kind     uint32
					id       uint8
					max      uint16
					interval uint8
				}
				if r, _, _ := wuPipe.Call(u.iface, 0, i, uintptr(unsafe.Pointer(&p))); r != 0 && p.kind == 3 {
					if p.id&0x80 != 0 {
						u.in = p.id
					} else {
						u.outPipe = p.id
					}
				}
			}
			if u.in != 0 && u.outPipe != 0 {
				break
			}
		}
		var next uintptr
		if r, _, _ := wuAssociated.Call(u.dev, n, uintptr(unsafe.Pointer(&next))); r == 0 {
			u.free()
			return nil, errors.New("no HID interface")
		}
		if u.iface != u.dev {
			wuFree.Call(u.iface)
		}
		u.iface = next
	}
	u.ended.Add(1)
	go u.read()
	return u, nil
}

func (u *aioUSB) free() {
	if u.iface != u.dev {
		wuFree.Call(u.iface)
	}
	wuFree.Call(u.dev)
	windows.CloseHandle(u.file)
}

// read: every packet the unit sends, until the pipe ends.
func (u *aioUSB) read() {
	defer u.ended.Done()
	defer close(u.q)
	ev, err := windows.CreateEvent(nil, 1, 0, nil)
	if err != nil {
		return
	}
	defer windows.CloseHandle(ev)
	b := new([64]byte)
	o := new(windows.Overlapped)
	for {
		*o = windows.Overlapped{HEvent: ev}
		var n uint32
		r, _, err := wuRead.Call(u.iface, uintptr(u.in), uintptr(unsafe.Pointer(b)), uintptr(len(b)), 0, uintptr(unsafe.Pointer(o)))
		if r == 0 && err != windows.ERROR_IO_PENDING {
			return
		}
		if r, _, _ := wuOverlapped.Call(u.iface, uintptr(unsafe.Pointer(o)), uintptr(unsafe.Pointer(&n)), 1); r == 0 {
			return
		}
		select {
		case u.q <- append([]byte(nil), b[:n]...):
		case <-u.quit:
			return
		}
	}
}

func (u *aioUSB) next(limit time.Duration) ([]byte, error) {
	select {
	case p, ok := <-u.q:
		if !ok {
			return nil, errors.New("the loader left USB")
		}
		return p, nil
	case <-time.After(limit):
		return nil, errors.New("no reply")
	}
}

func (u *aioUSB) drain() {
	for {
		select {
		case _, ok := <-u.q:
			if !ok {
				return
			}
		default:
			return
		}
	}
}

const aioFlight = 32 // writes under way at a time; one after the other the kernel would take many minutes

type aioWriteSlot struct {
	o windows.Overlapped
	b []byte
}

// out: the frames in their order; an error if one did not go out whole within 10 s.
func (u *aioUSB) out(frames [][]byte) error {
	var slots []*aioWriteSlot
	finish := func(s *aioWriteSlot) error {
		defer windows.CloseHandle(s.o.HEvent)
		var n uint32
		w, err := windows.WaitForSingleObject(s.o.HEvent, 10000)
		if err != nil || w != windows.WAIT_OBJECT_0 {
			wuAbort.Call(u.iface, uintptr(u.outPipe))
		}
		r, _, e := wuOverlapped.Call(u.iface, uintptr(unsafe.Pointer(&s.o)), uintptr(unsafe.Pointer(&n)), 1)
		if r == 0 {
			return fmt.Errorf("usb write: %w", e)
		}
		if int(n) != len(s.b) {
			return errors.New("usb write: cut short")
		}
		return nil
	}
	var bad error
	for _, f := range frames {
		if len(slots) == aioFlight {
			bad = finish(slots[0])
			slots = slots[1:]
		}
		if bad != nil {
			break
		}
		ev, err := windows.CreateEvent(nil, 1, 0, nil)
		if err != nil {
			bad = err
			break
		}
		s := &aioWriteSlot{b: f}
		s.o.HEvent = ev
		r, _, e := wuWrite.Call(u.iface, uintptr(u.outPipe), uintptr(unsafe.Pointer(&f[0])), uintptr(len(f)), 0, uintptr(unsafe.Pointer(&s.o)))
		if r == 0 && e != windows.ERROR_IO_PENDING {
			windows.CloseHandle(ev)
			bad = fmt.Errorf("usb write: %w", e)
			break
		}
		slots = append(slots, s)
	}
	for _, s := range slots {
		if err := finish(s); bad == nil {
			bad = err
		}
	}
	return bad
}

func (u *aioUSB) Close() error {
	u.once.Do(func() {
		close(u.quit)
		wuAbort.Call(u.iface, uintptr(u.in))
		u.ended.Wait()
		u.free()
	})
	return nil
}

// ----------------------------------------- the maker's serial port (skyloader.go) --

// comPort: the serial port Windows gave to the device whose USB id begins with id ("" without one).
func comPort(devs []usbDev, id string) string {
	port := ""
	for _, d := range devs {
		if !strings.HasPrefix(d.ID, id+`&MI_`) && !strings.HasPrefix(d.ID, id+`\`) {
			continue
		}
		k, err := registry.OpenKey(registry.LOCAL_MACHINE, aioEnum+d.ID+`\Device Parameters`, registry.QUERY_VALUE)
		if err != nil {
			continue
		}
		s, _, err := k.GetStringValue("PortName")
		k.Close()
		if err == nil && strings.HasPrefix(s, "COM") {
			port = s
		}
	}
	return port
}

// comLine: 115200 8N1 without a handshake, and the PC says it is there (DTR, RTS), as Linux and
// macOS do when they open a port. The Companion leaves these two as the driver has them.
func comLine(c *windows.DCB) {
	c.DCBlength = uint32(unsafe.Sizeof(*c))
	c.BaudRate, c.ByteSize, c.Parity, c.StopBits = 115200, 8, 0, 0
	c.Flags = 1 | windows.DTR_CONTROL_ENABLE | windows.RTS_CONTROL_ENABLE // fBinary
}

// restart writes the packet to the one serial port of the unit's own firmware (1d6b:0210).
func (aioReal) restart(packet []byte) error {
	devs, err := p1USB()
	if err != nil {
		return err
	}
	port := comPort(devs, usbSDStock)
	if port == "" {
		p1Log("sky: no serial port")
		return errSkyDeaf
	}
	return comWrite(port, packet)
}

func comWrite(port string, packet []byte) error {
	name, err := windows.UTF16PtrFromString(`\\.\` + port)
	if err != nil {
		return err
	}
	h, err := windows.CreateFile(name, windows.GENERIC_READ|windows.GENERIC_WRITE, 0, nil, windows.OPEN_EXISTING, 0, 0)
	if err != nil {
		p1Log("sky: " + port + ": " + err.Error())
		return errSkyPort
	}
	defer windows.CloseHandle(h)
	var c windows.DCB
	c.DCBlength = uint32(unsafe.Sizeof(c))
	err = windows.GetCommState(h, &c)
	comLine(&c)
	if err == nil {
		err = windows.SetCommState(h, &c)
	}
	if err != nil {
		p1Log("sky: " + port + ": " + err.Error())
		return errSkyPort
	}
	// at most 3 s: a unit whose firmware does not read this port would hold the bytes for ever
	windows.SetCommTimeouts(h, &windows.CommTimeouts{WriteTotalTimeoutConstant: 3000})
	var n uint32
	if err := windows.WriteFile(h, packet, &n, nil); err != nil || int(n) != len(packet) {
		p1Log(fmt.Sprintf("sky: %s: %d bytes, %v", port, n, err))
		return errSkyDeaf
	}
	windows.FlushFileBuffers(h)
	time.Sleep(150 * time.Millisecond)
	return nil
}
