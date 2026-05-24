package loadbalancer

import (
	"go-balancer/lb/backend"
	serverpool "go-balancer/lb/server-pool"
	"log"
	"net/http"
	"net/http/httputil"
	"net/url"
)

type LoadBalancer struct {
	SP *serverpool.ServerPool
}

func (lb LoadBalancer) Proxy(w http.ResponseWriter, r *http.Request) {
	peer := lb.SP.GetNextPeer()
	if peer != nil {
		peer.ReverseProxy.ServeHTTP(w, r)
		return
	}
	http.Error(w, "Service not available", http.StatusServiceUnavailable)
}

func (lb LoadBalancer) AddBackends(urls []string) {
	for _, u := range urls {
		serverUrl, err := url.Parse(u)
		if err != nil {
			log.Fatal(err)
		}

		proxy := httputil.NewSingleHostReverseProxy(serverUrl)
		proxy.ErrorHandler = func(w http.ResponseWriter, r *http.Request, err error) {
			log.Printf("[%s] %s\n", serverUrl.Host, err.Error())

			lb.dontAlive(serverUrl)
		}

		lb.SP.AddBackend(&backend.Backend{
			URL:          serverUrl,
			ReverseProxy: proxy,
		})
		log.Printf("Configured Server: %s\n", serverUrl)
	}
}

func (lb LoadBalancer) dontAlive(backendURL *url.URL) {
	for _, b := range lb.SP.BackendsAlive {
		if b.URL.String() == backendURL.String() {
			lb.SP.AddBackendDontAlive(b)
			break
		}
	}
}
