package client

import (
	"context"
	"log"
	"time"

	pb "github.com/krnveersharma/grpc/generateReport"
	sc "github.com/krnveersharma/grpc/statusCheck"
	"google.golang.org/grpc"
)

func StartClient(ctx context.Context) {
	time.Sleep(2)
	conn, err := grpc.Dial("localhost:50051", grpc.WithInsecure())
	if err != nil {
		log.Fatalf("did not connect: %v", err)
	}

	client := pb.NewReporterClient(conn)
	client2 := sc.NewCheckHealthClient(conn)
	userIds := []string{"u1", "u2", "u2"}

	{
		context, cancel := context.WithTimeout(ctx, 2*time.Second)
		resp, err := client2.HealthCheck(context, &sc.Empty{})
		cancel()
		if err != nil {
			log.Printf("Error in HealthCheck: %v", err)
			return
		}
		log.Printf("HealthCheck response: %s\n", resp.Health)
	}

	go func() {
		for {
			for _, uid := range userIds {
				ctx, cancel := context.WithTimeout(context.Background(), time.Second)
				resp, err := client.Report(ctx, &pb.Reportrequest{UserId: uid})
				cancel()

				if err != nil {
					log.Printf("Error in GenerateReport for %s: %v", uid, err)
					continue
				}
				log.Printf("Generated report for %s: %s\n", uid, resp.ReportId)
			}
			time.Sleep(10 * time.Second)
		}
	}()
}
