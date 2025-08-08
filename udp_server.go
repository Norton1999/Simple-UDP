package main

import (
	"fmt"
	"net"
	"log"
)

func main() {
	addr, err := net.ResolveUDPAddr("udp", ":12345")
	if err != nil {
		log.Fatal("ResolveUDPAddr failed:", err)
	}

	conn, err := net.ListenUDP("udp", addr)
	if err != nil {
		log.Fatal("ListenUDP failed:", err)
	}
	defer conn.Close()

	fmt.Println("UDP Server listening on :12345")

	buffer := make([]byte, 1024)

	for {
		n, clientAddr, err := conn.ReadFromUDP(buffer)
		if err != nil {
			log.Println("ReadFromUDP failed:", err)
			continue
		}

		fmt.Printf("Received from %s: %s\n", clientAddr.String(), string(buffer[:n]))

		response := []byte("Server received: " + string(buffer[:n]))
		_, err = conn.WriteToUDP(response, clientAddr)
		if err != nil {
			log.Println("WriteToUDP failed:", err)
			continue
		}
	}
}