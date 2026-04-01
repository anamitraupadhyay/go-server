package main

import (
	"bytes"
	"encoding/binary"
	"log"
	"net"
	"os"
	"os/signal"
	"syscall"
	"time"
)

const (
	// ==================== CONFIGURE THESE ====================
	rtpPort         = 50000       // Even port for RTP
	rtcpPort        = 50001       // RTCP = RTP + 1
	serverIP        = "127.0.0.1" // Live555 server IP
	ourSSRC  uint32 = 0x12345678
)

var (
	packetCount uint32
	lastSeq     uint16
	lostPackets uint32
	lastRTPTime uint32
	lastNTP     uint64
	serverSSRC  uint32 = 0 // Learned from first Sender Report
)

func main() {
	// RTP socket
	rtpConn, err := net.ListenUDP("udp", &net.UDPAddr{IP: net.ParseIP("0.0.0.0"), Port: rtpPort})
	if err != nil {
		log.Fatal("RTP listen failed:", err)
	}
	defer rtpConn.Close()

	// RTCP socket
	rtcpConn, err := net.ListenUDP("udp", &net.UDPAddr{IP: net.ParseIP("0.0.0.0"), Port: rtcpPort})
	if err != nil {
		log.Fatal("RTCP listen failed:", err)
	}
	defer rtcpConn.Close()

	log.Printf("✅ Pure Go RTCP Monitor started")
	log.Printf("   Listening RTP  :%d", rtpPort)
	log.Printf("   Listening RTCP :%d", rtcpPort)
	log.Printf("   Sending RR to  %s:%d", serverIP, rtcpPort)

	go receiveRTP(rtpConn)
	go receiveRTCP(rtcpConn)
	go sendPeriodicRR(rtcpConn)

	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
	<-sig

	log.Println("👋 Shutting down...")
}

// ==================== RTP Receiver ====================
func receiveRTP(conn *net.UDPConn) {
	buf := make([]byte, 1500)
	for {
		n, _, err := conn.ReadFromUDP(buf)
		if err != nil {
			return
		}
		if n < 12 {
			continue
		}

		packetCount++
		seq := binary.BigEndian.Uint16(buf[2:4])
		ts := binary.BigEndian.Uint32(buf[4:8])

		// Basic packet loss detection
		if packetCount > 1 {
			if seq > lastSeq {
				lostPackets += uint32(seq - lastSeq - 1)
			} else if seq < lastSeq { // sequence wrap
				lostPackets += uint32(0xFFFF - lastSeq + seq)
			}
		}
		lastSeq = seq
		lastRTPTime = ts

		if packetCount%100 == 0 {
			log.Printf("📦 RTP  seq=%5d  ts=%10d  total=%d  lost=%d", seq, ts, packetCount, lostPackets)
		}
	}
}

// ==================== RTCP Receiver (Clean & Fixed) ====================
func receiveRTCP(conn *net.UDPConn) {
	buf := make([]byte, 1500)
	for {
		n, _, err := conn.ReadFromUDP(buf)
		if err != nil {
			return
		}

		offset := 0
		for offset+4 <= n {
			firstByte := buf[offset]
			version := (firstByte >> 6) & 0x03
			pt := buf[offset+1] // Payload Type is what we care about
			length := binary.BigEndian.Uint16(buf[offset+2 : offset+4])

			pktLen := int(length)*4 + 4
			if version != 2 || offset+pktLen > n || pktLen < 4 {
				break
			}

			switch pt {
			case 200: // Sender Report (SR) from Live555
				if pktLen >= 28 {
					senderSSRC := binary.BigEndian.Uint32(buf[offset+4 : offset+8])
					ntp := binary.BigEndian.Uint64(buf[offset+8 : offset+16])
					rtpTs := binary.BigEndian.Uint32(buf[offset+16 : offset+20])
					pktCnt := binary.BigEndian.Uint32(buf[offset+20 : offset+24])
					octCnt := binary.BigEndian.Uint32(buf[offset+24 : offset+28])

					if serverSSRC == 0 {
						serverSSRC = senderSSRC
						log.Printf("✅ Learned server SSRC: 0x%08X", serverSSRC)
					}
					lastNTP = ntp

					log.Printf("📡 RTCP SR | SSRC=0x%08X | NTP=0x%016X | RTP=%d | packets=%d | octets=%d",
						senderSSRC, ntp, rtpTs, pktCnt, octCnt)
				}

			case 201:
				log.Printf("📡 RTCP Receiver Report received")

			case 202:
				log.Printf("📡 RTCP SDES received")

			default:
				log.Printf("📡 RTCP PT=%d received", pt)
			}

			offset += pktLen
		}
	}
}

// ==================== Send Receiver Report periodically ====================
func sendPeriodicRR(conn *net.UDPConn) {
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	for range ticker.C {
		if serverSSRC == 0 {
			continue // Wait until we know the server's SSRC
		}

		rr := buildReceiverReport()
		addr := &net.UDPAddr{IP: net.ParseIP(serverIP), Port: rtcpPort}

		_, err := conn.WriteToUDP(rr, addr)
		if err != nil {
			log.Printf("❌ Failed to send RR: %v", err)
		} else {
			log.Printf("📤 Sent RR → %s:%d  (lost=%d)", serverIP, rtcpPort, lostPackets)
		}
	}
}

func buildReceiverReport() []byte {
	var buf bytes.Buffer

	// RTCP Header: Version=2, RC=1 (one report block), PT=201 (Receiver Report), length=7
	header := []byte{0x81, 201, 0x00, 0x07}
	buf.Write(header)

	// Our SSRC (the reporter)
	binary.Write(&buf, binary.BigEndian, ourSSRC)

	// Reception Report Block
	binary.Write(&buf, binary.BigEndian, serverSSRC)

	// Fraction lost (8 bits) + Cumulative packets lost (24 bits)
	fractionLost := byte(0)
	cumLost := lostPackets & 0x00FFFFFF
	binary.Write(&buf, binary.BigEndian, (uint32(fractionLost)<<24)|cumLost)

	// Extended highest sequence number
	binary.Write(&buf, binary.BigEndian, uint32(lastSeq))

	// Interarrival jitter (simple placeholder for now)
	binary.Write(&buf, binary.BigEndian, uint32(0))

	// Last SR timestamp (LSR) - middle 32 bits of last NTP
	lsr := uint32(lastNTP >> 16)
	binary.Write(&buf, binary.BigEndian, lsr)

	// Delay since last SR (DLSR) - placeholder
	binary.Write(&buf, binary.BigEndian, uint32(0))

	return buf.Bytes()
}
