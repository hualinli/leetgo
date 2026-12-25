// healthcheck 由容器按需调用，检查服务监听端点，不启动常驻进程。
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net/http"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	health "google.golang.org/grpc/health/grpc_health_v1"
)

func main() {
	addr := flag.String("grpc", "", "gRPC health address")
	url := flag.String("http", "", "HTTP health URL")
	flag.Parse()
	if *addr == "" && *url == "" {
		log.Fatal("-grpc or -http is required")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if *addr != "" {
		conn, err := grpc.NewClient(*addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
		if err != nil {
			log.Fatal(err)
		}
		defer conn.Close()
		if err := checkGRPC(ctx, conn); err != nil {
			log.Fatal(err)
		}
	}
	if *url != "" {
		if err := checkHTTP(ctx, http.DefaultClient, *url); err != nil {
			log.Fatal(err)
		}
	}
}

func checkHTTP(ctx context.Context, client *http.Client, url string) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("HTTP status: %s", resp.Status)
	}
	return nil
}

func checkGRPC(ctx context.Context, conn grpc.ClientConnInterface) error {
	resp, err := health.NewHealthClient(conn).Check(ctx, &health.HealthCheckRequest{})
	if err != nil {
		return err
	}
	if resp.Status != health.HealthCheckResponse_SERVING {
		return fmt.Errorf("gRPC status: %s", resp.Status)
	}
	return nil
}
