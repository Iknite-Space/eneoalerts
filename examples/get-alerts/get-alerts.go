package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/Iknite-Space/eneoalerts"
)

func main() {
	ctx := context.Background()
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	err := run(ctx)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		os.Exit(1)
	}
}

func run(ctx context.Context) error {
	client := eneoalerts.DefaultClient()

	resp, err := client.GetAlerts(ctx, eneoalerts.GetAlertsRequest{
		RegionID: eneoalerts.RegionIDLittoral,
	})
	if err != nil {
		return err
	}

	for _, alert := range resp.Data {
		fmt.Println("Alert ID:", alert)
	}

	resp, err = client.GetAlerts(ctx, eneoalerts.GetAlertsRequest{
		Locality: "Maroua",
	})
	if err != nil {
		return err
	}

	for _, alert := range resp.Data {
		fmt.Println("Alert ID:", alert)
	}

	return nil
}
