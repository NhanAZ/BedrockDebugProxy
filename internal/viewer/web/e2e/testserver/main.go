package main

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/NhanAZ/BedrockEngineeringSuite/internal/capture"
	"github.com/NhanAZ/BedrockEngineeringSuite/internal/viewer"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() (runErr error) {
	root, err := os.MkdirTemp("", "bedrock-engineering-suite-viewer-playwright-")
	if err != nil {
		return err
	}
	defer func() {
		if err := os.RemoveAll(root); err != nil {
			runErr = errors.Join(runErr, err)
		}
	}()

	recorder, err := capture.New(root, capture.Options{CaptureID: "playwright-synthetic"})
	if err != nil {
		return err
	}
	if _, err := recorder.Record(context.Background(), capture.Record{
		Event: capture.Event{
			Kind:      "packet.decoded",
			Direction: capture.DirectionServerToClient,
			Channel:   "bridge",
			Packet: &capture.PacketInfo{
				ID:           58,
				Name:         "LevelChunk",
				DecodeStatus: "decoded",
			},
			Data: json.RawMessage(`{"dimension":0,"position":{"x":8,"z":-2},"label":"synthetic level chunk"}`),
		},
		Raw:            []byte{0, 1, 2, 3, 4, 5},
		MediaType:      "application/octet-stream",
		Representation: "packet_payload",
	}); err != nil {
		return err
	}
	if _, err := recorder.Record(context.Background(), capture.Record{Event: capture.Event{
		Kind:      "packet.decode_error",
		Severity:  capture.SeverityError,
		Direction: capture.DirectionClientToServer,
		Packet:    &capture.PacketInfo{ID: 9, Name: "Text", DecodeStatus: "decode_error"},
		Error:     &capture.ErrorInfo{Operation: "decode", Message: "synthetic decode failure"},
	}}); err != nil {
		return err
	}
	if err := recorder.Close("closed", nil); err != nil {
		return err
	}

	view, err := viewer.Open(root, viewer.Options{BlobPreviewBytes: 64})
	if err != nil {
		return err
	}
	listener, err := (&net.ListenConfig{}).Listen(context.Background(), "tcp", "127.0.0.1:4178")
	if err != nil {
		return err
	}
	defer func() {
		if err := listener.Close(); err != nil {
			log.Printf("close viewer test listener: %v", err)
		}
	}()

	server := &http.Server{
		Handler:           view.Handler("playwright-test"),
		ReadHeaderTimeout: 5 * time.Second,
	}
	serveErr := make(chan error, 1)
	go func() {
		serveErr <- server.Serve(listener)
	}()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	select {
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := server.Shutdown(shutdownCtx); err != nil {
			return err
		}
		if err := <-serveErr; !errors.Is(err, http.ErrServerClosed) {
			return err
		}
		return nil
	case err := <-serveErr:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	}
}
