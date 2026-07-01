package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"

	"github.com/paroxity/portal/protocol"
	"github.com/paroxity/portal/protocol/proto924"
	"github.com/paroxity/portal/protocol/proto975"
	"github.com/sandertv/gophertunnel/minecraft"
	"github.com/sandertv/gophertunnel/minecraft/protocol/packet"
)

func main() {
	var (
		listProtocols = flag.Bool("list", false, "List all supported protocols")
		clientVer     = flag.String("client", "", "Client protocol version (e.g., 1.19.80 or 924)")
		backendVer    = flag.String("backend", "", "Backend protocol version (e.g., 1.20.80 or 975)")
		packetName    = flag.String("packet", "", "Packet name to test conversion (e.g., StartGame, PlayerAuthInput)")
		testAll       = flag.Bool("test-all", false, "Test all registered packets for round-trip compatibility")
		jsonOutput    = flag.Bool("json", false, "Output results as JSON")
		listPackets   = flag.Bool("list-packets", false, "List all available packets for the client protocol")
	)
	flag.Parse()

	catalog := protocol.DefaultCatalog()

	if *listProtocols {
		listSupportedProtocols(catalog, *jsonOutput)
		return
	}

	if *clientVer == "" || *backendVer == "" {
		fmt.Fprintln(os.Stderr, "Error: -client and -backend are required (use -list to see supported protocols)")
		flag.Usage()
		os.Exit(1)
	}

	clientID, ok := catalog.Resolve(*clientVer)
	if !ok {
		fmt.Fprintf(os.Stderr, "Error: unknown client protocol version %q\n", *clientVer)
		listSupportedProtocols(catalog, false)
		os.Exit(1)
	}

	backendID, ok := catalog.Resolve(*backendVer)
	if !ok {
		fmt.Fprintf(os.Stderr, "Error: unknown backend protocol version %q\n", *backendVer)
		listSupportedProtocols(catalog, false)
		os.Exit(1)
	}

	bridge := protocol.NewBridge(catalog, clientID, backendID)

	if *listPackets {
		listPacketsForProtocol(catalog, clientID.Int32(), *jsonOutput)
		return
	}

	if *testAll {
		testAllPackets(bridge, clientID.Int32(), backendID.Int32(), *jsonOutput)
		return
	}

	if *packetName != "" {
		testPacketConversion(bridge, clientID.Int32(), backendID.Int32(), *packetName, *jsonOutput)
		return
	}

	fmt.Println("Usage: protocol-tester -client <version> -backend <version> [-packet <name>] [-test-all] [-list-packets]")
	fmt.Println("       protocol-tester -list")
	flag.PrintDefaults()
}

func listSupportedProtocols(catalog *protocol.Chain, jsonOutput bool) {
	type ProtocolInfo struct {
		ID      int32  `json:"id"`
		Version string `json:"version"`
	}

	var protocols []ProtocolInfo
	for _, p := range catalog.All() {
		protocols = append(protocols, ProtocolInfo{
			ID:      p.ID(),
			Version: p.Ver(),
		})
	}

	if jsonOutput {
		json.NewEncoder(os.Stdout).Encode(protocols)
		return
	}

	fmt.Println("Supported protocols:")
	for _, p := range protocols {
		fmt.Printf("  ID: %d, Version: %s\n", p.ID, p.Version)
	}
}

func listPacketsForProtocol(catalog *protocol.Chain, protocolID int32, jsonOutput bool) {
	proto, ok := catalog.Lookup(protocolID)
	if !ok {
		fmt.Fprintf(os.Stderr, "Error: protocol %d not found\n", protocolID)
		os.Exit(1)
	}

	var packets []string
	for _, pk := range proto.Packets() {
		packets = append(packets, pk.Name())
	}

	if jsonOutput {
		json.NewEncoder(os.Stdout).Encode(packets)
		return
	}

	fmt.Printf("Packets for protocol %d (%s):\n", protocolID, proto.Ver())
	for _, name := range packets {
		fmt.Printf("  %s\n", name)
	}
}

func testPacketConversion(bridge *protocol.Bridge, clientID, backendID int32, packetName string, jsonOutput bool) {
	clientProto, _ := bridge.ClientID().Int32(), bridge.BackendID().Int32()
	_ = clientProto

	pool := packet.Pool{}
	clientProtoImpl, _ := protocol.DefaultCatalog().Lookup(clientID)
	if clientProtoImpl == nil {
		fmt.Fprintf(os.Stderr, "Error: client protocol %d not found\n", clientID)
		os.Exit(1)
	}

	pkFactory, ok := pool[packetIDByName(packetName)]
	if !ok {
		fmt.Fprintf(os.Stderr, "Error: packet %q not found in server pool\n", packetName)
		os.Exit(1)
	}

	pk := pkFactory()

	result := struct {
		PacketName    string   `json:"packet_name"`
		ClientID      int32    `json:"client_id"`
		BackendID     int32    `json:"backend_id"`
		ToBackend     []string `json:"to_backend"`
		ToClient      []string `json:"to_client"`
		RoundTripOK   bool     `json:"round_trip_ok"`
		Error         string   `json:"error,omitempty"`
	}{
		PacketName: packetName,
		ClientID:   clientID,
		BackendID:  backendID,
	}

	toBackend := bridge.ToBackend(pk, nil)
	if toBackend == nil {
		result.Error = "conversion to backend returned nil"
	} else {
		for _, p := range toBackend {
			result.ToBackend = append(result.ToBackend, fmt.Sprintf("%T", p))
		}

		toClient := bridge.ToClient(toBackend[0], nil)
		if toClient == nil {
			result.Error = "conversion to client returned nil"
		} else {
			for _, p := range toClient {
				result.ToClient = append(result.ToClient, fmt.Sprintf("%T", p))
			}

			if len(toClient) == 1 {
				result.RoundTripOK = true
			} else {
				result.Error = fmt.Sprintf("round-trip produced %d packets (expected 1)", len(toClient))
			}
		}
	}

	if jsonOutput {
		json.NewEncoder(os.Stdout).Encode(result)
		return
	}

	fmt.Printf("Packet: %s\n", packetName)
	fmt.Printf("  Client -> Backend (%d -> %d): %v\n", clientID, backendID, result.ToBackend)
	fmt.Printf("  Backend -> Client (%d -> %d): %v\n", backendID, clientID, result.ToClient)
	if result.RoundTripOK {
		fmt.Println("  Round-trip: OK")
	} else {
		fmt.Printf("  Round-trip: FAILED - %s\n", result.Error)
	}
}

func testAllPackets(bridge *protocol.Bridge, clientID, backendID int32, jsonOutput bool) {
	pool := packet.Pool{}
	clientProto, ok := protocol.DefaultCatalog().Lookup(clientID)
	if !ok {
		fmt.Fprintf(os.Stderr, "Error: client protocol %d not found\n", clientID)
		os.Exit(1)
	}

	type Result struct {
		PacketName  string `json:"packet_name"`
		RoundTripOK bool   `json:"round_trip_ok"`
		Error       string `json:"error,omitempty"`
	}

	var results []Result
	passed := 0
	failed := 0

	for id, factory := range pool {
		if id > 0xFF {
			continue
		}
		pk := factory()

		toBackend := bridge.ToBackend(pk, nil)
		if toBackend == nil || len(toBackend) == 0 {
			results = append(results, Result{
				PacketName:  fmt.Sprintf("%T", pk),
				RoundTripOK: false,
				Error:       "conversion to backend returned nil/empty",
			})
			failed++
			continue
		}

		toClient := bridge.ToClient(toBackend[0], nil)
		if toClient == nil || len(toClient) != 1 {
			results = append(results, Result{
				PacketName:  fmt.Sprintf("%T", pk),
				RoundTripOK: false,
				Error:       fmt.Sprintf("round-trip produced %d packets (expected 1)", len(toClient)),
			})
			failed++
			continue
		}

		results = append(results, Result{
			PacketName:  fmt.Sprintf("%T", pk),
			RoundTripOK: true,
		})
		passed++
	}

	if jsonOutput {
		type Summary struct {
			Total  int     `json:"total"`
			Passed int     `json:"passed"`
			Failed int     `json:"failed"`
			Results []Result `json:"results"`
		}
		json.NewEncoder(os.Stdout).Encode(Summary{
			Total:   len(results),
			Passed:  passed,
			Failed:  failed,
			Results: results,
		})
		return
	}

	fmt.Printf("Protocol Compatibility Test: %d -> %d\n", clientID, backendID)
	fmt.Printf("Total packets tested: %d\n", len(results))
	fmt.Printf("Passed: %d\n", passed)
	fmt.Printf("Failed: %d\n", failed)
	fmt.Println()

	for _, r := range results {
		status := "PASS"
		if !r.RoundTripOK {
			status = "FAIL"
		}
		fmt.Printf("  [%s] %s", status, r.PacketName)
		if r.Error != "" {
			fmt.Printf(" - %s", r.Error)
		}
		fmt.Println()
	}
}

func packetIDByName(name string) packet.ID {
	for id, factory := range packet.Pool() {
		pk := factory()
		if fmt.Sprintf("%T", pk) == "*packet."+name || pk.Name() == name {
			return id
		}
	}
	return 0
}

func init() {
	proto924.Protocol{}
	proto975.Protocol{}
	_ = minecraft.Protocol{}
}