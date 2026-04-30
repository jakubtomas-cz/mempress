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

// MemoryPressureService provides methods to measure system memory pressure
type MemoryPressureService struct{}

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
