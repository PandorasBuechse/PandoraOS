// Copyright (C) 2026 PandorasBuechse (PandoraOS) - https://github.com/PandorasBuechse/PandoraOS
// GPL v3, with the attribution term in NOTICE-PandoraOS.txt (section 7(b)).

package main

import (
	"os/exec"
	"strings"
	"unsafe"

	"golang.org/x/sys/windows"
)

func usbDevices() ([]usbDev, error) {
	set, err := windows.SetupDiGetClassDevsEx(nil, "USB", 0, windows.DIGCF_PRESENT|windows.DIGCF_ALLCLASSES, 0, "")
	if err != nil {
		return nil, err
	}
	defer set.Close()
	var out []usbDev
	for i := 0; ; i++ {
		d, err := set.EnumDeviceInfo(i)
		if err == windows.ERROR_NO_MORE_ITEMS {
			return out, nil
		}
		if err != nil {
			return nil, err
		}
		id, err := set.DeviceInstanceID(d)
		if err != nil {
			continue
		}
		u := usbDev{ID: strings.ToUpper(id)}
		if v, err := set.DeviceRegistryProperty(d, windows.SPDRP_COMPATIBLEIDS); err == nil {
			u.Compat, _ = v.([]string)
		}
		out = append(out, u)
	}
}

// tieToUs: the helper ends with the patcher, however that is closed. Its own
// children (the driver setup) stay out of it.
func tieToUs(c *exec.Cmd) func() {
	job, err := windows.CreateJobObject(nil, nil)
	if err != nil {
		return func() {}
	}
	var i windows.JOBOBJECT_EXTENDED_LIMIT_INFORMATION
	i.BasicLimitInformation.LimitFlags = windows.JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE | windows.JOB_OBJECT_LIMIT_SILENT_BREAKAWAY_OK
	windows.SetInformationJobObject(job, windows.JobObjectExtendedLimitInformation, uintptr(unsafe.Pointer(&i)), uint32(unsafe.Sizeof(i)))
	if h, err := windows.OpenProcess(windows.PROCESS_SET_QUOTA|windows.PROCESS_TERMINATE, false, uint32(c.Process.Pid)); err == nil {
		windows.AssignProcessToJobObject(job, h)
		windows.CloseHandle(h)
	}
	return func() { windows.CloseHandle(job) }
}
