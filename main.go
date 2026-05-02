package main

import (
	"context"
	"embed"
	"fmt"
	"log"
	"os/exec"
	"regexp"
	"strconv"
	"strings"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
)

//go:embed frontend/dist/*
var assets embed.FS

// MemoryInfo holds memory pressure and usage data
type MemoryInfo struct {
	Pressure int     `json:"pressure"`
	UsedGB   float64 `json:"usedGB"`
	TotalGB  float64 `json:"totalGB"`
}

// MemoryPressureService provides methods to measure system memory pressure
type MemoryPressureService struct {
	memoryTotal float64
}

// MeasurePressure executes the memory_pressure CLI command,
// parses the last line output, and returns the current memory pressure (0-100).
// A result of 0 means no pressure (all memory free), 100 means fully used.
func (m *MemoryPressureService) MeasurePressure() (int, error) {
	cmd := exec.Command("memory_pressure")
	output, err := cmd.Output()
	if err != nil {
		return 0, fmt.Errorf("executing memory_pressure: %w", err)
	}

	lines := strings.Split(strings.TrimSpace(string(output)), "\n")
	if len(lines) == 0 {
		return 0, fmt.Errorf("empty output from memory_pressure")
	}

	lastLine := strings.TrimSpace(lines[len(lines)-1])

	re := regexp.MustCompile(`(\d+)%`)
	matches := re.FindStringSubmatch(lastLine)
	if len(matches) < 2 {
		return 0, fmt.Errorf("unable to parse last line: %s", lastLine)
	}

	freeMem, err := strconv.Atoi(matches[1])
	if err != nil {
		return 0, fmt.Errorf("parsing free memory percentage: %w", err)
	}

	// Pressure = 100 - free percentage
	return 100 - freeMem, nil
}

// initMemoryTotal reads the total system memory in GB once at startup
func (m *MemoryPressureService) initMemoryTotal() error {
	cmd := exec.Command("sh", "-c", "sysctl -n hw.memsize | awk '{print $1 / 1024^3}'")
	output, err := cmd.Output()
	if err != nil {
		return fmt.Errorf("reading total memory: %w", err)
	}

	total, err := strconv.ParseFloat(strings.TrimSpace(string(output)), 64)
	if err != nil {
		return fmt.Errorf("parsing total memory: %w", err)
	}

	m.memoryTotal = total
	return nil
}

// GetMemoryInfo returns current memory pressure and usage
func (m *MemoryPressureService) GetMemoryInfo() *MemoryInfo {
	pressure, err := m.MeasurePressure()
	if err != nil {
		log.Printf("[mempress] pressure measurement failed: %v", err)
		pressure = 0
	}

	usedGB := m.memoryUsageGB()

	return &MemoryInfo{
		Pressure: pressure,
		UsedGB:   usedGB,
		TotalGB:  m.memoryTotal,
	}
}

// memoryUsageGB reads current memory usage in GB from memory_pressure
func (m *MemoryPressureService) memoryUsageGB() float64 {
	cmd := exec.Command("sh", "-c",
		`vm_stat | python3 -c "import sys, re; out = sys.stdin.read(); ps = 16384; d = {m.group(1).strip(): int(m.group(2)) for m in re.finditer(r'([^:]+):\s+(\d+)\.', out)}; used = (d.get('Anonymous pages',0) + d.get('Pages wired down',0) + d.get('Pages occupied by compressor',0) - d.get('Pages purgeable',0)) * ps / 1024**3; print(f'{used:.2f}')"`)
	output, err := cmd.Output()
	if err != nil {
		log.Printf("[mempress] memory usage measurement failed: %v", err)
		return 0
	}

	usage, err := strconv.ParseFloat(strings.TrimSpace(string(output)), 64)
	if err != nil {
		log.Printf("[mempress] parsing memory usage failed: %v", err)
		return 0
	}

	return usage
}

func main() {
	// Create service instance
	service := &MemoryPressureService{}

	// Create an instance of the app
	err := wails.Run(&options.App{
		Title:             "mempress",
		Width:             270,
		Height:            64,
		MinWidth:          270,
		MinHeight:         64,
		DisableResize:     true,
		AlwaysOnTop:       true,
		BackgroundColour:  options.NewRGBA(0, 0, 0, 0),
		HideWindowOnClose: false,
		OnStartup: func(ctx context.Context) {
			log.Println("[mempress] started - monitoring memory pressure")
			if err := service.initMemoryTotal(); err != nil {
				log.Printf("[mempress] failed to read total memory: %v", err)
			}
		},
		Bind: []interface{}{service},
		AssetServer: &assetserver.Options{
			Assets: assets,
		},
	})
	if err != nil {
		log.Fatal(err)
	}
}
