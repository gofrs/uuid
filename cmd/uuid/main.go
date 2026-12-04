package main

import (
	"flag"
	"fmt"
	"log"
	"math/big"
	"os"
	"strings"
	"time"

	"github.com/gofrs/uuid/v5"
)

var (
	version = flag.String("v", "4", "UUID version to generate: 1, 3, 4, 5, 6, 7")
	parse   = flag.String("d", "", "Parse given UUID. ('-' for STDIN)")
	name    = flag.String("n", "", "Name for v3/v5 (required)")
	space   = flag.String("ns", "dns", "Namespace for v3/v5: dns, url, oid, x500")
)

func namespace() uuid.UUID {
	switch strings.ToLower(*space) {
	case "dns":
		return uuid.NamespaceDNS
	case "url":
		return uuid.NamespaceURL
	case "oid":
		return uuid.NamespaceOID
	case "x500":
		return uuid.NamespaceX500
	default:
		log.Fatalf("unknown namespace: %s", *space)
	}
	return uuid.Nil
}

func generate() uuid.UUID {
	var u uuid.UUID
	var err error

	switch *version {
	case "1":
		u, err = uuid.NewV1()
	case "3":
		if *name == "" {
			log.Fatal("v3 requires -n <name>")
		}
		u = uuid.NewV3(namespace(), *name)
	case "4":
		u, err = uuid.NewV4()
	case "5":
		if *name == "" {
			log.Fatal("v5 requires -n <name>")
		}
		u = uuid.NewV5(namespace(), *name)
	case "6":
		u, err = uuid.NewV6()
	case "7":
		u, err = uuid.NewV7()
	default:
		log.Fatalf("unsupported version: %s", *version)
	}

	if err != nil {
		log.Fatal(err)
	}
	return u
}

func parseUUID(s string) {
	s = strings.TrimSpace(s)
	if s == "" {
		os.Exit(1)
	}

	u, err := uuid.FromString(s)
	if err != nil {
		log.Fatalf("invalid UUID: %v", err)
	}

	// SIV: 16 bytes interpreted as a big-endian integer
	siv := new(big.Int).SetBytes(u[:])

	fmt.Printf("encode: STR:     %s\n", u)
	fmt.Printf("        SIV:     %s\n", siv.String())

	variantStr := "DCE 1.1, ISO/IEC 11578:1996"
	if u.Variant() != uuid.VariantRFC4122 {
		variantStr = fmt.Sprintf("%v", u.Variant())
	}

	versionStr := ""
	switch u.Version() {
	case 1:
		versionStr = "1 (time and node based)"
	case 3:
		versionStr = "3 (name based, MD5)"
	case 4:
		versionStr = "4 (random data based)"
	case 5:
		versionStr = "5 (name based, SHA-1)"
	case 6:
		versionStr = "6 (time, reordered)"
	case 7:
		versionStr = "7 (UNIX time based)"
	default:
		versionStr = fmt.Sprintf("%d", u.Version())
	}

	fmt.Printf("decode: variant: %s\n", variantStr)
	fmt.Printf("        version: %s\n", versionStr)

	switch u.Version() {
	case 1, 6:
		// A biblioteca gofrs/uuid tem funções específicas para extrair o timestamp
		var ts uuid.Timestamp
		if u.Version() == 1 {
			ts, err = uuid.TimestampFromV1(u)
		} else {
			ts, err = uuid.TimestampFromV6(u)
		}
		if err != nil {
			log.Fatal(err)
		}
		t, err := ts.Time()
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("        content: time:  %s\n", t.UTC().Format("2006-01-02 15:04:05.000000"))

		// Clock e Node continuam nos mesmos offsets do v1/v6
		clock := (uint16(u[8])<<8 | uint16(u[9])) & 0x3FFF
		fmt.Printf("                 clock: %d (usually random)\n", clock)

		node := u[10:]
		global := (node[0] & 0x01) == 0
		nodeStr := fmt.Sprintf("%02x:%02x:%02x:%02x:%02x:%02x",
			node[0], node[1], node[2], node[3], node[4], node[5])
		if global {
			nodeStr += " (global unicast)"
		} else {
			nodeStr += " (local)"
		}
		fmt.Printf("                 node:  %s\n", nodeStr)

	case 7:
		// Timestamp: primeiros 48 bits (6 bytes), milissegundos Unix
		ms := int64(u[0])<<40 | int64(u[1])<<32 | int64(u[2])<<24 |
			int64(u[3])<<16 | int64(u[4])<<8 | int64(u[5])
		ts := time.UnixMilli(ms).UTC()
		fmt.Printf("        content: time:   %s\n", ts.Format("2006-01-02 15:04:05.000"))

		// Random: nibble baixo do byte 6 + bytes 7..15 (74 bits)
		randBytes := []byte{u[6] & 0x0F}
		randBytes = append(randBytes, u[7:]...)
		var randParts []string
		for _, b := range randBytes {
			randParts = append(randParts, fmt.Sprintf("%02X", b))
		}
		fmt.Printf("                 random: %s\n", strings.Join(randParts, ":"))

	default:
		contentHex := strings.ToUpper(strings.ReplaceAll(u.String(), "-", ""))
		var contentParts []string
		for i := 0; i < len(contentHex); i += 2 {
			contentParts = append(contentParts, contentHex[i:i+2])
		}
		fmt.Printf("        content: %s\n", strings.Join(contentParts, ":"))

		if u.Version() == 3 || u.Version() == 5 {
			alg := "MD5"
			if u.Version() == 5 {
				alg = "SHA-1"
			}
			fmt.Printf("                 (not decipherable: %s message digest only)\n", alg)
		}
	}
}

func main() {
	flag.Parse()

	if *parse != "" {
		var s string
		if *parse == "-" {
			b := make([]byte, 0, 64)
			buf := make([]byte, 64)
			for {
				n, err := os.Stdin.Read(buf)
				b = append(b, buf[:n]...)
				if err != nil {
					break
				}
			}
			s = string(b)
		} else {
			s = *parse
		}
		parseUUID(s)
		return
	}

	u := generate()
	fmt.Printf("%s\n", u)
}
