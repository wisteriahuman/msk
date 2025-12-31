package grpc

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"time"

	pb "github.com/wisteriahuman/msk/internal/adapter/grpc/pb"
	"github.com/wisteriahuman/msk/internal/config"
	"github.com/wisteriahuman/msk/internal/domain/entity"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type WorkerClient struct {
	conn   *grpc.ClientConn
	client pb.WorkerClient
	host   string
}

func NewWorkerClient(address string) (*WorkerClient, error) {
	conn, err := grpc.NewClient(address,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		return nil, err
	}

	return &WorkerClient{
		conn:   conn,
		client: pb.NewWorkerClient(conn),
		host:   address,
	}, nil
}

func (c *WorkerClient) Close() error {
	return c.conn.Close()
}

func (c *WorkerClient) Ping(ctx context.Context) (*pb.PingResponse, error) {
	return c.client.Ping(ctx, &pb.PingRequest{})
}

func (c *WorkerClient) Execute(ctx context.Context, task entity.Task) (*entity.TaskResult, error) {
	resp, err := c.client.Execute(ctx, &pb.ExecuteRequest{
		Command:    task.Command,
		WorkingDir: task.WorkingDir,
	})
	if err != nil {
		return nil, err
	}

	return &entity.TaskResult{
		ExitCode:   int(resp.ExitCode),
		Stdout:     resp.Stdout,
		Stderr:     resp.Stderr,
		Duration:   time.Duration(resp.DurationMs) * time.Millisecond,
		WorkerHost: c.host,
	}, nil
}
func (c *WorkerClient) TransferFile(ctx context.Context, localPath, remotePath string) error {
	file, err := os.Open(localPath)
	if err != nil {
		return err
	}
	defer file.Close()

	stream, err := c.client.TransferFile(ctx)
	if err != nil {
		return err
	}

	buf := make([]byte, config.DefaultChunkSize)
	for {
		n, err := file.Read(buf)
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}

		chunk := &pb.FileChunk{
			Filename: remotePath,
			Content:  buf[:n],
			IsLast:   false,
		}

		if err := stream.Send(chunk); err != nil {
			return err
		}
	}

	if err := stream.Send(&pb.FileChunk{
		Filename: remotePath,
		IsLast:   true,
	}); err != nil {
		return err
	}

	resp, err := stream.CloseAndRecv()
	if err != nil {
		return err
	}

	if !resp.Success {
		return fmt.Errorf("transfer failed: %s", resp.Error)
	}

	return nil
}

func (c *WorkerClient) CheckFileHash(ctx context.Context, remotePath, hash string) (bool, error) {
	resp, err := c.client.CheckFileHash(ctx, &pb.CheckHashRequest{
		Filename: remotePath,
		Hash:     hash,
	})
	if err != nil {
		return false, err
	}
	return resp.Exists, nil
}

func CalcFileHash(path string) (string, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	hash := sha256.Sum256(content)
	return hex.EncodeToString(hash[:]), nil
}
