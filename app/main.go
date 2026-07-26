package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"log"
	"net"
)

type DnsHeader struct {
	ID      uint16 // Packet Identifier
	Flags   uint16 // QR | OPCODE | AA | TC | RD | RA | Z | RCODE
	QDCount uint16 // Question Count
	ANCount uint16 // Answer Record Count
	NSCount uint16 // Authority Record Count
	ARCount uint16 // Additional Record Count
}

func main() {
	fmt.Println("Starting DNS server...")

	udpAddr, err := net.ResolveUDPAddr("udp", "127.0.0.1:2053")
	if err != nil {
		fmt.Println("Failed to resolve UDP address:", err)
		return
	}

	udpConn, err := net.ListenUDP("udp", udpAddr)
	if err != nil {
		fmt.Println("Failed to bind to address:", err)
		return
	}
	defer udpConn.Close()

	buf := make([]byte, 512)

	for {
		size, source, err := udpConn.ReadFromUDP(buf)
		if err != nil {
			fmt.Println("Error receiving data:", err)
			break
		}

		receivedData := string(buf[:size])
		fmt.Printf("Received %d bytes from %s: %s\n", size, source, receivedData)

		var buf bytes.Buffer

		defaultHeader := DnsHeader{
			ID:    1234,
			Flags: 0x8000,
		}

        err = binary.Write(&buf, binary.BigEndian, defaultHeader)
        if err != nil {
            log.Fatal(err)
        }

		_, err = udpConn.WriteToUDP(buf.Bytes(), source)
		if err != nil {
			fmt.Println("Failed to send response:", err)
		}
	}
}
