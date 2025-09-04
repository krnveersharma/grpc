package main

import (
	"context"
	"net"
	"os"
	"os/signal"
	"syscall"

	"github.com/google/uuid"
	"github.com/krnveersharma/grpc/client"
	pb "github.com/krnveersharma/grpc/generateReport"
	"github.com/krnveersharma/grpc/logger"
	sc "github.com/krnveersharma/grpc/statusCheck"
	"github.com/krnveersharma/grpc/storage"
	"google.golang.org/grpc"
)

type Server struct {
	pb.UnimplementedReporterServer
	sc.UnimplementedCheckHealthServer
	store  *storage.ReportStore
	logger *logger.Logger
}

func (s *Server) Report(ctx context.Context, in *pb.Reportrequest) (*pb.Reportresponse, error) {
	reportId := uuid.New().String()
	go s.store.Save(in.UserId, reportId)
	return &pb.Reportresponse{ReportId: reportId}, nil
}

func (s *Server) HealthCheck(ctx context.Context, in *sc.Empty) (*sc.Statusresponse, error) {
	return &sc.Statusresponse{Health: "service running"}, nil
}

func main() {
	lis, err := net.Listen("tcp", ":50051")
	logger := logger.InitializeLogger()
	store := storage.NewReportStore(logger)

	if err != nil {
		logger.ErrorLog(err.Error())
		return
	}
	logger.WriteLog("tcp server started\n")

	grpcServer := grpc.NewServer()

	server := &Server{
		store:  store,
		logger: logger,
	}
	pb.RegisterReporterServer(grpcServer, server)
	sc.RegisterCheckHealthServer(grpcServer, server)

	ctx, cancel := context.WithCancel(context.Background())
	go client.StartClient(ctx)

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	go func() {
		<-stop
		logger.WriteLog("Shutdown signal received, stopping server...")

		cancel()
		grpcServer.GracefulStop()
	}()
	if err := grpcServer.Serve(lis); err != nil {
		logger.WriteLog("failed to serve: \n" + err.Error())
	}

}
