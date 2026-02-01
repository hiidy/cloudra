package main

import (
	"flag"

	"github.com/hiidy/cloudra/internal/cloudra"
	"github.com/hiidy/cloudra/internal/pkg/log"
)

func main() {
	configPath := flag.String("config", "", "path to config file")
	flag.Parse()

	// Load configuration
	cfg, err := cloudra.LoadConfig(*configPath)
	if err != nil {
		log.Fatal("load config", log.Err(err))
	}

	// Initialize logger
	log.Init(&log.Options{
		Level:       cfg.Log.Level,
		Development: cfg.Log.Development,
		OutputPaths: cfg.Log.OutputPaths,
	})
	defer log.Flush()

	// Create and run server
	server, err := cloudra.NewServer(cfg)
	if err != nil {
		log.Fatal("create server", log.Err(err))
	}

	if err := server.Run(); err != nil {
		log.Fatal("run server", log.Err(err))
	}
}
