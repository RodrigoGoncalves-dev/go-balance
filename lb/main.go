package main

import (
	"fmt"
	"go-balancer/lb/healthcheck"
	loadbalancer "go-balancer/lb/load_balancer"
	serverpool "go-balancer/lb/server-pool"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

func main() {
	godotenv.Load()
	serverPool := &serverpool.ServerPool{}

	port, _ := strconv.Atoi(os.Getenv("PORT"))
	serverList := os.Getenv("SERVER_LIST")

	urls := strings.Split(serverList, ",")

	lb := loadbalancer.LoadBalancer{SP: serverPool}

	lb.AddBackends(urls)

	server := http.Server{
		Addr:    fmt.Sprintf(":%d", port),
		Handler: http.HandlerFunc(lb.Proxy),
	}

	go healthcheck.LaunchHealthCheck(serverPool)

	log.Printf("Load balancer started at :%d\n", port)
	if err := server.ListenAndServe(); err != nil {
		log.Fatal(err)
	}
}
