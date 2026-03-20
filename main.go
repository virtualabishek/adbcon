package main

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/grandcat/zeroconf"
)

func main() {
	fmt.Println("Scanning the local network for wireless adb connection")

	resolver, err := zeroconf.NewResolver()
	if err != nil {
		log.Fatalln("Failed to initialize resolver:", err)
	}

	entries := make(chan *zeroconf.ServiceEntry, 10)
	var foundCount int

	go func() {
		for entry := range entries {
			fmt.Printf("DEBUG: Found %s\n", entry.ServiceRecord.Instance)
			ip := entry.AddrIPv4
			if len(ip) > 0 {
				fmt.Printf("Found Device!\n")
				fmt.Printf("Name: %s\n", entry.Instance)
				fmt.Printf("IP Address: %s\n", ip[0])
				fmt.Printf("Port: %d\n", entry.Port)
				fmt.Printf("-> adb connect %s:%d\n\n", ip[0], entry.Port)
				foundCount++
			}
		}
		fmt.Printf("Total devices found: %d\n", foundCount)
	}()

	ctx, cancel := context.WithTimeout(context.Background(), time.Second*10)
	defer cancel()

	err = resolver.Browse(ctx, "_adb-tls-connect._tcp", "local", entries)
	if err != nil {
		log.Fatalln("Failed to browse:", err)
	}

	<-ctx.Done()
	fmt.Println("Scanned Finished!")
}
