// Command homelab-status checks that the services on a homelab are answering.
//
// It serves a small HTML dashboard at / and the same data as JSON at
// /status.json. Every check is a plain HTTP GET with a timeout, so a hung
// service shows up as down instead of hanging the dashboard.
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"homelab-status/internal/checker"
	"homelab-status/internal/web"
)

func main() {
	addr := flag.String("addr", ":8080", "address to listen on")
	configPath := flag.String("config", "config.json", "path to the target list")
	timeout := flag.Duration("timeout", 5*time.Second, "per request timeout")
	once := flag.Bool("once", false, "check once, print the result and exit")
	flag.Parse()

	targets, err := loadTargets(*configPath)
	if err != nil {
		log.Fatalf("loading targets: %v", err)
	}
	if len(targets) == 0 {
		log.Fatalf("no targets in %s", *configPath)
	}

	c := checker.New(*timeout)

	if *once {
		ctx, cancel := context.WithTimeout(context.Background(), *timeout)
		defer cancel()
		results := c.CheckAll(ctx, targets)
		up, down := checker.Summary(results)
		for _, r := range results {
			fmt.Println(r)
		}
		fmt.Printf("%d up, %d down\n", up, down)
		if down > 0 {
			os.Exit(1)
		}
		return
	}

	srv := &http.Server{
		Addr:              *addr,
		Handler:           web.Handler(c, targets, int(timeout.Seconds())),
		ReadHeaderTimeout: 5 * time.Second,
	}

	go func() {
		log.Printf("homelab-status listening on %s, %d targets", *addr, len(targets))
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("listen: %v", err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	<-stop

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	srv.Shutdown(ctx)
}

func loadTargets(path string) ([]checker.Target, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var targets []checker.Target
	if err := json.Unmarshal(data, &targets); err != nil {
		return nil, err
	}
	return targets, nil
}
