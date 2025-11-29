package system

import (
	"bufio"
	"os"
	"strconv"
	"strings"

	"github.com/zcalusic/sysinfo"
)

const Version = "1.0.0"

type SystemInfo struct {
	Version           string `json:"version"`
	Hostname          string `json:"hostname"`
	Timezone          string `json:"timezone"`
	OsName            string `json:"os_name"`
	OsArchitecture    string `json:"os_architecture"`
	CpuModel          string `json:"cpu_model"`
	CpuThreads        string `json:"cpu_threads"`
	CpuUsedLoad1      string `json:"cpu_used_load1"`
	CpuUsedLoad5      string `json:"cpu_used_load5"`
	CpuUsedLoad15     string `json:"cpu_used_load15"`
	MemoryTotal       string `json:"memory_total"`
	MemoryUsed        string `json:"memory_used"`
	MemoryFree        string `json:"memory_free"`
	SwapTotal         string `json:"swap_total"`
	SwapFree          string `json:"swap_free"`
	SwapUsed          string `json:"swap_used"`
	SwapUsedPercent   string `json:"swap_used_percent"`
	MemoryUsedPercent string `json:"memory_used_percent"`
	Uptime            string `json:"uptime"`
}

func (si *SystemInfo) GetInfo() {
	var Si sysinfo.SysInfo
	Si.GetSysInfo()

	si.Version = Version
	si.Hostname = Si.Node.Hostname
	si.Timezone = Si.Node.Timezone
	si.OsName = Si.OS.Name
	si.OsArchitecture = Si.OS.Architecture
	si.CpuModel = Si.CPU.Model
	si.CpuThreads = strconv.FormatUint(uint64(Si.CPU.Threads), 10)

	si.memory()

	si.cpu()

	si.uptime()
}

func (si *SystemInfo) memory() {
	file, err := os.Open("/proc/meminfo")
	if err != nil {
		return
	}
	defer file.Close()

	var memTotal, memFree, swapTotal, swapFree int64

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}

		key := fields[0]
		value, _ := strconv.ParseInt(fields[1], 10, 64) // в kB

		switch key {
		case "MemTotal:":
			memTotal = value
		case "MemFree:":
			memFree = value
		case "SwapTotal:":
			swapTotal = value
		case "SwapFree:":
			swapFree = value
		}
	}

	// Memory
	si.MemoryTotal = strconv.FormatInt(memTotal/1024, 10)
	si.MemoryFree = strconv.FormatInt(memFree/1024, 10)
	si.MemoryUsed = strconv.FormatInt((memTotal-memFree)/1024, 10)
	if memTotal > 0 {
		si.MemoryUsedPercent = strconv.FormatInt((memTotal-memFree)*100/memTotal, 10)
	} else {
		si.MemoryUsedPercent = "0"
	}

	// Swap
	if swapTotal > 0 {
		si.SwapTotal = strconv.FormatInt(swapTotal/1024, 10)
		si.SwapFree = strconv.FormatInt(swapFree/1024, 10)
		si.SwapUsed = strconv.FormatInt((swapTotal-swapFree)/1024, 10)
		si.SwapUsedPercent = strconv.FormatInt((swapTotal-swapFree)*100/swapTotal, 10)
	} else {
		si.SwapTotal = "0"
		si.SwapFree = "0"
		si.SwapUsed = "0"
		si.SwapUsedPercent = "0"
	}
}

func (si *SystemInfo) cpu() {
	line, err := os.ReadFile("/proc/loadavg")
	if err != nil {
		return
	}

	values := strings.Fields(string(line))

	si.CpuUsedLoad1 = values[0]
	si.CpuUsedLoad5 = values[1]
	si.CpuUsedLoad15 = values[2]
}

func (si *SystemInfo) uptime() {
	data, err := os.ReadFile("/proc/uptime")
	if err != nil {
		return
	}

	parts := strings.Fields(string(data))
	if len(parts) < 1 {
		return
	}

	seconds, err := strconv.ParseFloat(parts[0], 64)
	if err != nil {
		return
	}

	si.Uptime = strconv.FormatInt(int64(seconds), 10)
}
