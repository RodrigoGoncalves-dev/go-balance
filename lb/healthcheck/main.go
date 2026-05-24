package healthcheck

import (
	serverpool "go-balancer/lb/server-pool"
	"log"
	"net"
	"net/url"
	"time"
)

func LaunchHealthCheck(serverPool *serverpool.ServerPool) {
	t := time.NewTicker(time.Minute * 5)
	for range t.C {
		log.Printf("Sarting healthcheck...")
		healthCheck(serverPool)
		log.Printf("Healthcheck completed")
	}
}

func healthCheck(serverPool *serverpool.ServerPool) {
	for _, back := range serverPool.BackendsAlive {
		status := "up"
		alive := isBackendAlive(back.URL)
		if !alive {
			status = "down"
			serverPool.AddBackendDontAlive(back)
		}
		log.Printf("%s [%s]\n", back.URL, status)
	}
	for _, back := range serverPool.BackendDontAlive {
		status := "down"
		alive := isBackendAlive(back.URL)
		if alive {
			status = "up"
			serverPool.AddBackendAlive(back)
		}
		log.Printf("%s [%s]\n", back.URL, status)
	}
}

func isBackendAlive(u *url.URL) bool {
	timeout := 2 * time.Second
	conn, err := net.DialTimeout("tcp", u.Host, timeout)
	if err != nil {
		log.Print("Site unreachable, error: ", err)
		return false
	}
	defer conn.Close()
	return true
}
