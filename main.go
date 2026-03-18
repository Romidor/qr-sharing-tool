package main

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"share-file/handler"
	"share-file/ipaddr"
	"share-file/qr"
	"syscall"
	"time"
)

func main() {
	args := os.Args
	if len(args) < 2 {
		fmt.Println("no file argument")
		return
	}
	fileToShare := args[1]
	fmt.Println("fileToShare:", fileToShare)

	shortPath := handler.GenerateShortPath()
	ipAddr, err := ipaddr.GetMachineIPAddress()
	if err != nil {
		fmt.Println("failed to get host machine's ip address:", err)
		return
	}

	listenAddr := net.JoinHostPort(ipAddr.String(), "18008")
	srv := http.Server{
		Addr:         listenAddr,
		Handler:      handler.CreateHandler(fileToShare, shortPath),
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 180 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, os.Kill, syscall.SIGTERM)

	timer := time.NewTimer(5 * time.Minute)
	go func() {
		select {
		case <-timer.C:
		case <-ctx.Done():
		}
		fmt.Println("shutting down...")
		err := srv.Shutdown(context.Background())
		if err != nil && !errors.Is(http.ErrServerClosed, err) {
			fmt.Println("server shutdown error:", err)
		}
		stop()
	}()

	downloadUrl, err := url.JoinPath("http://"+listenAddr, shortPath)
	if err != nil {
		fmt.Println("failed to join download url:", err)
		return
	}
	fmt.Printf("download link: %s\n", downloadUrl)
	qr.PrintAsQRCode(downloadUrl)
	err = srv.ListenAndServe()
	if err != nil && !errors.Is(err, http.ErrServerClosed) {
		fmt.Printf("failed to start server: %v\n", err)
	}
}
