package main

import (
	"fmt"
	"net"
	"log"
	"bufio"
	"os"
)

func main() {
	addr, err := net.ResolveUDPAddr("udp", "localhost:12345")
	if err != nil {
		log.Fatal("ResolveUDPAddr failed:", err)
	}

	conn, err := net.DialUDP("udp", nil, addr)
	if err != nil {
		log.Fatal("DialUDP failed:", err)
	}
	defer conn.Close()

	fmt.Println("UDP Client connected to localhost:12345")
	fmt.Println("Enter message (type 'exit' to quit):")

	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Print("> ")
		scanner.Scan()
		message := scanner.Text()

		if message == "exit" {
			break
		}

		_, err := conn.Write([]byte(message))
		if err != nil {
			log.Println("Write failed:", err)
			continue
		}

		buffer := make([]byte, 1024)
		n, _, err := conn.ReadFromUDP(buffer)
		if err != nil {
			log.Println("ReadFromUDP failed:", err)
			continue
		}

		fmt.Printf("Server response: %s\n", string(buffer[:n]))
	}
}