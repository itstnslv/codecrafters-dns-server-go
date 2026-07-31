package main

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"log"
	"net"
	"strings"
)

type DNSHeader struct {
	ID      uint16 // Packet Identifier
	Flags   uint16 // QR (1 bit) | OPCODE (4 bits) | AA (1 bit) | TC (1 bit) | RD (1 bit) | RA (1 bit) | Z (3 bits) | RCODE (4 bits)
	QDCount uint16 // Question Count
	ANCount uint16 // Answer Record Count
	NSCount uint16 // Authority Record Count
	ARCount uint16 // Additional Record Count
}

type DNSQuestion struct {
	Name  string
	Type  uint16
	Class uint16
}

type DNSMessage struct {
    Header DNSHeader
	Question DNSQuestion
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

		defaultMsg := createMsg()

        resp := bytes.NewBuffer([]byte{})

        if err := writeResponse(resp, defaultMsg); err != nil {
			fmt.Println("Failed to build response: %v", err)
			continue
		}

		_, err = udpConn.WriteToUDP(resp.Bytes(), source)
		if err != nil {
			fmt.Println("Failed to send response:", err)
		}
	}
}

func writeResponse(resp *bytes.Buffer, defaultMsg DNSMessage) error {
	if err := binary.Write(resp, binary.BigEndian, defaultMsg.Header); err != nil {
		return fmt.Errorf("write header: %w", err)
	}
	
	if err := writeDomainName(resp, defaultMsg.Question.Name); err != nil {
		return fmt.Errorf("write question name: %w", err)
	}
	
	if err := binary.Write(resp, binary.BigEndian, defaultMsg.Question.Type); err != nil {
		return fmt.Errorf("write question type: %w", err)
	}

	if err := binary.Write(resp, binary.BigEndian, defaultMsg.Question.Class); err != nil {
		return fmt.Errorf("write question class: %w", err)
	}

	return nil
}

func writeDomainName(buf *bytes.Buffer, domain string) error {
	if domain == "" {
		return buf.WriteByte(0)
	}

	for _, label := range strings.Split(domain, ".") {
		if len(label) == 0 {
			return fmt.Errorf("invalid empty DNS label in %q", domain)
		}

		if err := buf.WriteByte(byte(len(label))); err != nil {
			return err
		}

		if _, err := buf.WriteString(label); err != nil {
			return err
		}
	}

	return buf.WriteByte(0)
}

func createMsg() DNSMessage {
	return DNSMessage{
		Header: DNSHeader{
			ID:      1234,
			Flags:   1 << 15,
			QDCount: 1,
		},
		Question: DNSQuestion{
			Name:  "codecrafters.io",
			Type:  1,
			Class: 1,
		},
	}
}
