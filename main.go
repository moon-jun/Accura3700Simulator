package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"accura3700-simulator/config"
	"accura3700-simulator/device"
	"accura3700-simulator/scenario"
	"accura3700-simulator/server"
)

func main() {
	// CLI flags override config file
	configPath := flag.String("config", "config.yaml", "Path to config file")
	maxConnections := flag.Int("max-connections", 0, "Maximum concurrent connections (overrides config)")
	port := flag.Int("port", 0, "Listen port (overrides config)")
	noScenario := flag.Bool("no-scenario", false, "Disable auto event generation")
	flag.Parse()

	// Load config
	cfg, err := config.Load(*configPath)
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// Apply CLI overrides
	if *maxConnections > 0 {
		cfg.Devices.MaxConnections = *maxConnections
	}
	if *port > 0 {
		cfg.Devices.ListenPort = *port
	}
	if *noScenario {
		cfg.Scenario.Enabled = false
	}

	log.Printf("Accura3700 Simulator starting...")
	log.Printf("  Listen:     :%d", cfg.Devices.ListenPort)
	log.Printf("  MaxConns:   %d", cfg.Devices.MaxConnections)
	log.Printf("  MaxRecords: %d per connection", cfg.Devices.MaxRecords)
	log.Printf("  Scenario:   enabled=%v, interval=%dms, initial=%d, group=%d", cfg.Scenario.Enabled, cfg.Scenario.IntervalMs, cfg.Scenario.InitialCount, cfg.Scenario.SameTimestampGroup)

	// Context for graceful shutdown
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	devInfo1, devInfo2 := cfg.Scenario.DeviceInfo()
	log.Printf("  DeviceIP:   %s (Device Info %d/%d)", cfg.Scenario.DeviceIP, devInfo1, devInfo2)
	log.Printf("  SharedQueue:%v  Slots: %d", cfg.Devices.SharedQueue, len(cfg.Scenario.Slots))

	// The real Accura3700 has ONE event queue per IP, shared by every TCP
	// connection. Reading and ACKing removes the event for everyone.
	// Reproducing that is the whole point of this simulator.
	var shared *device.Device
	if cfg.Devices.SharedQueue {
		shared = device.NewDevice(cfg.Devices.MaxRecords)
		gen := scenario.NewGenerator(shared, cfg.Scenario.IntervalMs, devInfo1, devInfo2,
			cfg.Scenario.Slots, cfg.Scenario.SameTimestampGroup)
		gen.Seed(cfg.Scenario.InitialCount)
		if cfg.Scenario.Enabled {
			go gen.Run(ctx)
		}
	}

	newDevice := func(sessionCtx context.Context, sessionID int) *device.Device {
		if shared != nil {
			return shared
		}

		// Legacy mode: one independent queue per connection.
		dev := device.NewDevice(cfg.Devices.MaxRecords)
		gen := scenario.NewGenerator(dev, cfg.Scenario.IntervalMs, devInfo1, devInfo2,
			cfg.Scenario.Slots, cfg.Scenario.SameTimestampGroup)
		gen.Seed(cfg.Scenario.InitialCount)
		if cfg.Scenario.Enabled {
			go gen.Run(sessionCtx)
		}
		return dev
	}

	// Start one TCP listener for all independent connection sessions.
	ln := server.NewListener(cfg.Devices.ListenPort, cfg.Devices.MaxConnections, newDevice)
	if err := ln.Start(ctx); err != nil {
		log.Fatalf("Failed to start listeners: %v", err)
	}

	// Wait for shutdown signal
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	sig := <-sigCh

	fmt.Println()
	log.Printf("Received %v, shutting down...", sig)
	cancel()
	ln.Shutdown()
	log.Println("Shutdown complete")
}
