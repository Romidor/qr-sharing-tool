package main

import (
	"context"
	"errors"
	"fmt"
	"golang.org/x/sys/windows"
	"net"
	"net/http"
	"os"
	"os/signal"
	"share-file/handler"
	"share-file/ipaddr"
	"share-file/ports"
	"share-file/qr"
	"strings"
	"syscall"
	"time"
)

func runMeElevated() {
	verb := "runas"
	exe, _ := os.Executable()
	cwd, _ := os.Getwd()
	args := strings.Join(os.Args[1:], " ")

	verbPtr, _ := syscall.UTF16PtrFromString(verb)
	exePtr, _ := syscall.UTF16PtrFromString(exe)
	cwdPtr, _ := syscall.UTF16PtrFromString(cwd)
	argPtr, _ := syscall.UTF16PtrFromString(args)

	var showCmd int32 = 1 //SW_NORMAL

	err := windows.ShellExecute(0, verbPtr, exePtr, argPtr, cwdPtr, showCmd)
	if err != nil {
		fmt.Println(err)
	}
}

func amAdmin() bool {
	_, err := os.Open("\\\\.\\PHYSICALDRIVE0")
	if err != nil {
		fmt.Println("admin no")
		return false
	}
	fmt.Println("admin yes")
	return true
}

func main() {
	args := os.Args
	if len(args) < 2 {
		fmt.Println("no file argument")
		return
	}
	fileToShare := args[1]
	fmt.Println("fileToShare:", fileToShare)

	if !amAdmin() {
		runMeElevated()
		//time.Sleep(10 * time.Second)
		return
	}

	shortPath := handler.GenerateShortPath()
	ipAddr, err := ipaddr.GetMachineIPAddress()
	if err != nil {
		fmt.Println("failed to get host machine's ip address:", err)
	}

	listenAddr := net.JoinHostPort(ipAddr.String(), "18008")
	srv := http.Server{
		Addr:    listenAddr,
		Handler: handler.CreateHandler(fileToShare, shortPath),
	}

	// configuring firewall
	err = ports.AddWFRule()
	if err != nil {
		fmt.Println("failed to add WF rule:", err)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, os.Kill, syscall.SIGTERM)

	timer := time.NewTimer(5 * time.Minute)
	go func() {
		/*shutdown := false
		for shutdown {
			select {
			case <-timer.C:
				fmt.Println("shutting down by timer...")
				shutdown = true
			case <-ctx.Done():
				fmt.Println("shutting down by ctx...")
				shutdown = true
			}
		}*/
		select {
		case <-timer.C:
			fmt.Println("shutting down by timer...")
		case <-ctx.Done():
			fmt.Println("shutting down by ctx...")
		}
		err := srv.Shutdown(context.Background())
		if err != nil && !errors.Is(http.ErrServerClosed, err) {
			fmt.Println("server shutdown error:", err)
		}
		err = ports.RemoveWFRule()
		if err != nil {
			fmt.Println("failed to remove WF rule:", err)
		}
		stop()
	}()

	downloadLink := srv.Addr + "/" + shortPath
	fmt.Printf("download link: %s\n", downloadLink)
	qr.PrintAsQRCode("http://" + downloadLink)
	err = srv.ListenAndServe()
	if err != nil && !errors.Is(err, http.ErrServerClosed) {
		fmt.Printf("failed to start server: %v\n", err)
	}

}
