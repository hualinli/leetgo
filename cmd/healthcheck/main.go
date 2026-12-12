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
	url := flag.String("http", "", "optional HTTP health URL")
	flag.Parse()
	if *addr == "" {
		log.Fatal("-grpc is required")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	conn, err := grpc.NewClient(*addr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close()
	if err := checkGRPC(ctx, conn); err != nil {
		log.Fatal(err)
	}
	if *url != "" {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, *url, nil)
		if err != nil {
			log.Fatal(err)
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			log.Fatal(err)
		}
		resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			log.Fatal(resp.Status)
		}
	}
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
