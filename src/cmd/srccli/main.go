// Command conn is the gosync client.
//
// It dials an antena server and opens a secure encrypted tunnel,
// allowing read/write of remote files or upload/download from local.
package main

import (
	"flag"
	"log"
	"net"
)

func main() {
	server := flag.String("server", "localhost:7777", "antena server address")
	flag.Parse()

	conn, err := net.Dial("tcp", *server)
	if err != nil {
		log.Fatalf("conn: dial %s: %v", *server, err)
	}
	defer conn.Close()
	log.Printf("conn: connected to %s", conn.RemoteAddr())

	// Keep the tunnel open so the session stays observable.
	buf := make([]byte, 4096)
	for {
		n, err := conn.Read(buf)
		if n > 0 {
			log.Printf("conn: <- %q", buf[:n])
		}
		if err != nil {
			log.Printf("conn: tunnel closed: %v", err)
			return
		}
	}
	// TODO: handshake and tunnel logic.
}
