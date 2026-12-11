// laneshift-proxy: route-map reverse proxy with shadow requests.
package main

import (
	"context"
	"crypto/sha256"
	"flag"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

// watchConfig reloads path when its content changes (polling) or on SIGHUP.
// An invalid new config is logged and the previous one is kept.
func watchConfig(ctx context.Context, p *Proxy, path, php string, every time.Duration, hup <-chan os.Signal) {
	last := p.cfg.Load().hash
	reload := func() {
		data, err := os.ReadFile(path)
		if err != nil {
			return // transient (e.g. mid-rename); retry next tick
		}
		if sha256.Sum256(data) == last {
			return
		}
		c, err := ParseConfig(data, php)
		last = sha256.Sum256(data)
		if err != nil {
			p.logf("config reload rejected, keeping previous: %v", err)
			return
		}
		p.SetConfig(c)
		p.logf("config reloaded: %d routes", len(c.Routes))
	}
	t := time.NewTicker(every)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			reload()
		case <-hup:
			reload()
		}
	}
}

func main() {
	listen := flag.String("listen", "127.0.0.1:8080", "address to listen on")
	cfgPath := flag.String("config", "storage/laneshift/config.json", "path to exported route map")
	php := flag.String("php", "http://127.0.0.1:8000", "PHP lane URL (used if config has no lanes.php)")
	every := flag.Duration("reload-interval", time.Second, "config change poll interval")
	flag.Parse()

	cfg, err := LoadConfig(*cfgPath, *php)
	if err != nil {
		log.Fatalf("load config: %v", err)
	}
	p := NewProxy(cfg)
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	hup := make(chan os.Signal, 1)
	signal.Notify(hup, syscall.SIGHUP)
	go watchConfig(ctx, p, *cfgPath, *php, *every, hup)

	srv := &http.Server{Addr: *listen, Handler: p, ReadHeaderTimeout: 10 * time.Second}
	go func() {
		<-ctx.Done()
		sh, c := context.WithTimeout(context.Background(), 10*time.Second)
		defer c()
		_ = srv.Shutdown(sh)
		p.wg.Wait()
	}()
	log.Printf("laneshift-proxy listening on %s (%d routes)", *listen, len(cfg.Routes))
	if err := srv.ListenAndServe(); err != http.ErrServerClosed {
		log.Fatal(err)
	}
}
