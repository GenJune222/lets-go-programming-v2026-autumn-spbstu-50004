package main

import (
	"flag"
	"fmt"

	"github.com/AlbertoFernando10/lets-go-programming-v2026-autumn-spbstu-50004/alberto.fernando/task-3/internal/config"
	"github.com/AlbertoFernando10/lets-go-programming-v2026-autumn-spbstu-50004/alberto.fernando/task-3/internal/rates"
)

func main() {
	configPath := flag.String("config", "config.yaml", "path to YAML configuration file")
	flag.Parse()

	settings, err := config.Parse(*configPath)
	if err != nil {
		panic(fmt.Errorf("config: %w", err))
	}

	sorted, err := rates.Load(settings.InputPath)
	if err != nil {
		panic(fmt.Errorf("load rates: %w", err))
	}

	if err := rates.Save(settings.OutputPath, sorted); err != nil {
		panic(fmt.Errorf("save rates: %w", err))
	}
}
