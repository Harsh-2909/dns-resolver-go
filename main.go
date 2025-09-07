package main

import (
	"dns-resolver-go/dns"
	"dns-resolver-go/network"
	"fmt"
	"os"
	"strings"
)

func main() {
	argLen := len(os.Args)
	if argLen < 2 {
		fmt.Println("Usage: go run main.go <domain> [OPTIONS]")
		fmt.Println("OPTIONS:")
		fmt.Println("  --no-cache: Resolve the domain without using the cache.")
		fmt.Println("  --ipv4: Resolve only IPv4 addresses (default).")
		fmt.Println("  --ipv6: Resolve only IPv6 addresses.")
		fmt.Println("  --all: Resolve both IPv4 and IPv6 addresses.")
		os.Exit(1)
	}
	domain := os.Args[1]
	userOptions := strings.Join(os.Args[2:], ",")
	option := network.DefaultOption()

	// Handle cache option
	if strings.Contains(userOptions, "--no-cache") {
		option.UseCache = false
	}

	// Handle IP version options
	if strings.Contains(userOptions, "--ipv6") {
		fmt.Println("Resolving IPv6 addresses for", domain)
		network.Resolve(domain, dns.TypeAAAA, option)
	} else if strings.Contains(userOptions, "--all") {
		fmt.Println("Resolving IPv4 addresses for", domain)
		ipv4 := network.Resolve(domain, dns.TypeA, option)
		fmt.Println("\nResolving IPv6 addresses for", domain)
		ipv6 := network.Resolve(domain, dns.TypeAAAA, option)
		if ipv4 == "" && ipv6 == "" {
			fmt.Println("No IP addresses found for", domain)
		}
	} else {
		// Default to IPv4
		fmt.Println("Resolving IPv4 addresses for", domain)
		network.Resolve(domain, dns.TypeA, option)
	}
}
