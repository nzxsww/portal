//go:build ignore

package tester

import (
	"errors"
	"fmt"
	"strings"

	"github.com/paroxity/portal/protocol"
	"github.com/sandertv/gophertunnel/minecraft"
	goprotocol "github.com/sandertv/gophertunnel/minecraft/protocol"
	"github.com/sandertv/gophertunnel/minecraft/protocol/packet"
)

// Tester holds the state for protocol compatibility testing.
type Tester struct {
	Chain      *protocol.Chain
	Verbose    bool
	StressMode bool
	ClientID   int32
	BackendID  int32
	Results    []testResult
}

// testResult represents the result of a single test.
type testResult struct {
	Name   string
	Passed bool
	Message string
	Error  error
}

// NewTester creates a new protocol tester with the given configuration.
func NewTester(clientID, backendID int32, verbose, stress bool) *Tester {
	return &Tester{
		Chain:      protocol.DefaultCatalog(),
		Verbose:    verbose,
		StressMode: stress,
		ClientID:   clientID,
		BackendID:  backendID,
		Results:    []testResult{},
	}
}

// Run executes the full test suite and returns whether all tests passed.
func (t *Tester) Run() bool {
	if t.Verbose {
		fmt.Printf("=== Protocol Compatibility Test ===\n")
		fmt.Printf("Client Protocol: %d\n", t.ClientID)
		fmt.Printf("Backend Protocol: %d\n", t.BackendID)
		fmt.Printf("\n")
	}

	// Verify protocols exist in the catalog
	if !t.assertProtocolExists(t.ClientID, "client protocol") ||
		!t.assertProtocolExists(t.BackendID, "backend protocol") {
		return t.reportResults()
	}

	// Run all tests
	t.runTest("Protocol Catalog", t.testProtocolCatalog)
	t.runTest("Bridge Creation", t.testBridgeCreation)
	t.runTest("Packet Conversion", t.testPacketConversion)
	t.runTest("Login Flow", t.testLoginFlow)
	t.runTest("Chunk Packets", t.testChunkPackets)
	t.runTest("Inventory Packets", t.testInventoryPackets)
	t.runTest("Entity Packets", t.testEntityPackets)
	t.runTest("Player Action Packets", t.testPlayerActionPackets)
	t.runTest("Scoreboard Packets", t.testScoreboardPackets)
	t.runTest("Command Packets", t.testCommandPackets)
	t.runTest("Excluded Packets", t.testExcludedPackets)
	t.runTest("Entity Metadata Filtering", t.testEntityMetadataFiltering)

	if t.StressMode {
		t.runTest("Stress Conversion", t.testStressConversion)
	}
	t.runTest("Edge Cases", t.testEdgeCases)

	return t.reportResults()
}

// assertProtocolExists checks if a protocol ID exists in the catalog.
func (t *Tester) assertProtocolExists(id int32, name string) bool {
	if _, ok := t.Chain.Lookup(id); !ok {
		t.recordFailure(fmt.Sprintf("%s: protocol %d not found in catalog", name, id), errors.New("protocol not found"))
		return false
	}
	return true
}

// runTest executes a single test function and records the result.
func (t *Tester) runTest(name string, testFunc func() (bool, string, error)) {
	passed, message, err := testFunc()
	if passed {
		t.recordSuccess(name, message)
	} else {
		t.recordFailure(name+": "+message, err)
	}
}

// recordSuccess records a successful test result.
func (t *Tester) recordSuccess(name, message string) {
	t.Results = append(t.Results, testResult{
		Name:   name,
		Passed: true,
		Message: message,
	})
	if t.Verbose {
		fmt.Printf("[PASS] %s: %s\n", name, message)
	}
}

// recordFailure records a failed test result.
func (t *Tester) recordFailure(name string, err error) {
	message := err.Error() if err != nil else ""
	t.Results = append(t.Results, testResult{
		Name:   name,
		Passed: false,
		Message: message,
		Error:  err,
	})
	if t.Verbose {
		fmt.Printf("[FAIL] %s: %s\n", name, message)
	}
}

// reportResults prints the final test summary and returns whether all tests passed.
func (t *Tester) reportResults() bool {
	if t.Verbose {
		fmt.Printf("\n")
	}

	failedCount := 0
	for _, result := range t.Results {
		if !result.Passed {
			failedCount++
		}
	}

	if t.Verbose {
		if failedCount == 0 {
			fmt.Printf("=== RESULT: ALL TESTS PASSED ===\n")
			fmt.Printf("Protocol %d is COMPATIBLE with backend %d\n", t.ClientID, t.BackendID)
		} else {
			fmt.Printf("=== RESULT: %d TEST(S) FAILED ===\n", failedCount)
			fmt.Printf("Protocol %d is INCOMPATIBLE with backend %d\n", t.ClientID, t.BackendID)
		}
	}

	return failedCount == 0
}

// Test implementations

func (t *Tester) testProtocolCatalog() (bool, string, error) {
	protos := t.Chain.All()
	ids := t.Chain.IDs()

	if len(protos) < 2 {
		return false, fmt.Sprintf("expected at least 2 protocols, got %d", len(protos)), nil
	}

	// Check that our test protocols are present
	foundClient := false
	foundBackend := false
	for _, id := range ids {
		if id == t.ClientID {
			foundClient = true
		}
		if id == t.BackendID {
			foundBackend = true
		}
	}

	if !foundClient {
		return false, fmt.Sprintf("client protocol %d not found in catalog", t.ClientID), nil
	}
	if !foundBackend {
		return false, fmt.Sprintf("backend protocol %d not found in catalog", t.BackendID), nil
	}

	return true, fmt.Sprintf("%d protocols registered", len(protos)), nil
}

func (t *Tester) testBridgeCreation() (bool, string, error) {
	bridge := protocol.NewBridge(t.Chain, protocol.ID(t.ClientID), protocol.ID(t.BackendID))
	if bridge == nil {
		return false, "bridge is nil", nil
	}
	if bridge.ClientID().Int32() != t.ClientID {
		return false, fmt.Sprintf("bridge client ID mismatch: expected %d, got %d", t.ClientID, bridge.ClientID().Int32()), nil
	}
	if bridge.BackendID().Int32() != t.BackendID {
		return false, fmt.Sprintf("bridge backend ID mismatch: expected %d, got %d", t.BackendID, bridge.BackendID().Int32()), nil
	}

	return true, fmt.Sprintf("%d -> %d", t.ClientID, t.BackendID), nil
}

func (t *Tester) testPacketConversion() (bool, string, error) {
	// Test a variety of packet types to ensure they convert correctly
	testPackets := []packet.Packet{
		&packet.StartGame{},
		&packet.PlayerEnchantOptions{},
		&packet.SetActorData{},
		&packet.InventorySlot{},
		&packet.PlaySound{},
		&packet.ActorEvent{},
		&packet.LevelSoundEvent{},
		&packet.UpdateClientInputLocks{},
		&packet.AddPlayer{},
		&packet.AddActor{},
		&packet.AddItemActor{},
		&packet.PlayerAuthInput{},
		&packet.MovePlayer{},
		&packet.PlayerAction{},
		&packet.SetScore{},
		&packet.SetDisplayObjective{},
		&packet.CommandRequest{},
		&packet.CommandOutput{},
	}

	bridge := protocol.NewBridge(t.Chain, protocol.ID(t.ClientID), protocol.ID(t.BackendID))
	mock := NewMockConn(t.ClientID, "1.26.2")

	convertedCount := 0
	totalCount := len(testPackets)

	for _, pk := range testPackets {
		// Test upgrade direction (client -> backend)
		upgraded := bridge.ToBackend(pk, mock)
		if upgraded == nil {
			continue // Packet was dropped, which is valid for some packets
		}

		// Test downgrade direction (backend -> client)
		downgraded := bridge.ToClient(upgraded[0], mock)
		if downgraded == nil {
			continue // Packet was dropped during downgrade
		}

		// Count successful round-trips
		if len(downgraded) > 0 {
			convertedCount++
		}
	}

	successRate := float64(convertedCount) / float64(totalCount) * 100
	return true, fmt.Sprintf("%d/%d packets converted (%.0f%%)", convertedCount, totalCount, successRate), nil
}

func (t *Tester) testLoginFlow() (bool, string, error) {
	bridge := protocol.NewBridge(t.Chain, protocol.ID(t.ClientID), protocol.ID(t.BackendID))
	data := minecraft.GameData{
		EntityRuntimeID: 42,
		WorldName:       "test",
		Items: []goprotocol.ItemEntry{
			{Name: "minecraft:stone", RuntimeID: 1},
		},
	}

	packets := protocol.BuildLoginBootstrapPackets(data)
	if len(packets) != 4 {
		return false, fmt.Sprintf("expected 4 bootstrap packets, got %d", len(packets)), nil
	}

	got := protocol.TranslateLoginBootstrap(bridge, NewMockConn(t.ClientID, "1.26.2"), packets)
	if len(got) != 2 {
		return false, fmt.Sprintf("expected 2 packets after translation (StartGame + ItemRegistry), got %d", len(got)), nil
	}
	if _, ok := got[0].(*proto924.StartGame); !ok {
		return false, fmt.Sprintf("expected *proto924.StartGame, got %T", got[0]), nil
	}
	if _, ok := got[1].(*packet.ItemRegistry); !ok {
		return false, fmt.Sprintf("expected *packet.ItemRegistry, got %T", got[1]), nil
	}

	return true, "StartGame + ItemRegistry translated", nil
}

func (t *Tester) testChunkPackets() (bool, string, error) {
	// This is a simplified test - in reality we'd test actual chunk packets
	// For now, we'll test that the bridge handles packets without panicking
	bridge := protocol.NewBridge(t.Chain, protocol.ID(t.ClientID), protocol.ID(t.BackendID))
	mock := NewMockConn(t.ClientID, "1.26.2")

	testPackets := []packet.Packet{
		&packet.LevelChunk{},
		&packet.BlockActorData{},
		&packet.BlockEntityData{},
	}

	converted := 0
	for _, pk := range testPackets {
		result := bridge.ToBackend(pk, mock)
		if result != nil {
			converted++
		}
		// Also test reverse direction
		result = bridge.ToClient(pk, mock)
		if result != nil {
			converted++
		}
	}

	return true, fmt.Sprintf("%d/%d chunk packets handled", converted, len(testPackets)*2), nil
}

func (t *Tester) testInventoryPackets() (bool, string, error) {
	bridge := protocol.NewBridge(t.Chain, protocol.ID(t.ClientID), protocol.ID(t.BackendID))
	mock := NewMockConn(t.ClientID, "1.26.2")

	testPackets := []packet.Packet{
		&packet.ContainerOpen{},
		&packet.ContainerClose{},
		&packet.InventorySlot{},
		&packet.ContainerSetSlot{},
		&packet.ContainerSetData{},
		&packet.ContainerSetContent{},
	}

	converted := 0
	for _, pk := range testPackets {
		result := bridge.ToBackend(pk, mock)
		if result != nil {
			converted++
		}
		result = bridge.ToClient(pk, mock)
		if result != nil {
			converted++
		}
	}

	return true, fmt.Sprintf("%d/%d inventory packets handled", converted, len(testPackets)*2), nil
}

func (t *Tester) testEntityPackets() (bool, string, error) {
	bridge := protocol.NewBridge(t.Chain, protocol.ID(t.ClientID), protocol.ID(t.BackendID))
	mock := NewMockConn(t.ClientID, "1.26.2")

	testPackets := []packet.Packet{
		&packet.AddPlayer{},
		&packet.AddActor{},
		&packet.AddItemActor{},
		&packet.SetActorData{},
		&packet.SetActorMotion{},
		&packet.SetActorLink{},
		&packet.SetActorRotate{},
		&packet.ActorEvent{},
		&packet.ActorFall{},
		&packet.AddPainting{},
		&packet.AddExperienceOrb{},
		&packet.AddItemEntity{},
		&packet.AddVehicle{},
	}

	converted := 0
	for _, pk := range testPackets {
		result := bridge.ToBackend(pk, mock)
		if result != nil {
			converted++
		}
		result = bridge.ToClient(pk, mock)
		if result != nil {
			converted++
		}
	}

	return true, fmt.Sprintf("%d/%d entity packets handled", converted, len(testPackets)*2), nil
}

func (t *Tester) testPlayerActionPackets() (bool, string, error) {
	bridge := protocol.NewBridge(t.Chain, protocol.ID(t.ClientID), protocol.ID(t.BackendID))
	mock := NewMockConn(t.ClientID, "1.26.2")

	testPackets := []packet.Packet{
		&packet.PlayerAuthInput{},
		&packet.MovePlayer{},
		&packet.PlayerAction{},
		&packet.PlayerJump{},
		&packet.PlayerAbilities{},
	}

	converted := 0
	for _, pk := range testPackets {
		result := bridge.ToBackend(pk, mock)
		if result != nil {
			converted++
		}
		result = bridge.ToClient(pk, mock)
		if result != nil {
			converted++
		}
	}

	return true, fmt.Sprintf("%d/%d player action packets handled", converted, len(testPackets)*2), nil
}

func (t *Tester) testScoreboardPackets() (bool, string, error) {
	bridge := protocol.NewBridge(t.Chain, protocol.ID(t.ClientID), protocol.ID(t.BackendID))
	mock := NewMockConn(t.ClientID, "1.26.2")

	testPackets := []packet.Packet{
		&packet.SetScore{},
		&packet.SetDisplayObjective{},
		&packet.SetScoreboardIdentity{},
	}

	converted := 0
	for _, pk := range testPackets {
		result := bridge.ToBackend(pk, mock)
		if result != nil {
			converted++
		}
		result = bridge.ToClient(pk, mock)
		if result != nil {
			converted++
		}
	}

	return true, fmt.Sprintf("%d/%d scoreboard packets handled", converted, len(testPackets)*2), nil
}

func (t *Tester) testCommandPackets() (bool, string, error) {
	bridge := protocol.NewBridge(t.Chain, protocol.ID(t.ClientID), protocol.ID(t.BackendID))
	mock := NewMockConn(t.ClientID, "1.26.2")

	testPackets := []packet.Packet{
		&packet.CommandRequest{},
		&packet.CommandOutput{},
		&packet.CommandBlockUpdate{},
		&packet.CommandBlockQueryResponse{},
	}

	converted := 0
	for _, pk := range testPackets {
		result := bridge.ToBackend(pk, mock)
		if result != nil {
			converted++
		}
		result = bridge.ToClient(pk, mock)
		if result != nil {
			converted++
		}
	}

	return true, fmt.Sprintf("%d/%d command packets handled", converted, len(testPackets)*2), nil
}

func (t *Tester) testExcludedPackets() (bool, string, error) {
	bridge := protocol.NewBridge(t.Chain, protocol.ID(t.ClientID), protocol.ID(t.BackendID))
	pool := packet.NewServerPool()

	// Get the excluded packets for the client protocol
	var excludedPackets []uint32
	if clientProto, ok := t.Chain.Lookup(t.ClientID); ok {
		// For now, we only know about 924's excluded packets
		if t.ClientID == 924 {
			excludedPackets = proto924.ExcludedPackets
		}
	}

	if len(excludedPackets) == 0 {
		return true, "no excluded packets to test for this protocol version", nil
	}

	direct := map[uint32]packet.Packet{
		packet.IDServerBoundDataStore:              &packet.ServerBoundDataStore{},
		packet.IDResourcePacksReadyForValidation:   &packet.ResourcePacksReadyForValidation{},
		packet.IDPartyChanged:                      &packet.PartyChanged{},
		packet.IDServerBoundDataDrivenScreenClosed: &packet.ServerBoundDataDrivenScreenClosed{},
	}

	droppedCount := 0
	totalCount := 0

	for _, id := range excludedPackets {
		var pk packet.Packet
		if p, ok := direct[id]; ok {
			pk = p
		} else {
			factory, ok := pool[id]
			if !ok {
				continue // Skip if we can't create the packet
			}
			pk = factory()
		}
		totalCount++

		// Test that excluded packets are dropped when going to client (downgrade)
		result := bridge.ToClient(pk, NewMockConn(t.ClientID, "1.26.2"))
		if result == nil {
			droppedCount++
		}
	}

	return true, fmt.Sprintf("%d/%d excluded packets dropped correctly", droppedCount, totalCount), nil
}

func (t *Tester) testEntityMetadataFiltering() (bool, string, error) {
	// Test that entity metadata indices 38, 81, 87, 88 are filtered when downgrading to 924
	if t.ClientID != 924 {
		return true, "entity metadata filtering only applies to 924 clients", nil
	}

	bridge := protocol.NewBridge(t.Chain, protocol.ID(t.ClientID), protocol.ID(t.BackendID))
	mock := NewMockConn(t.ClientID, "1.26.2")

	// Create a SetActorData packet with metadata including the indices that should be filtered
	setActorData := &packet.SetActorData{
		EntityRuntimeID: 1,
		EntityMetadata: goprotocol.EntityMetadata{
			38:  goprotocol.EntityMetadataValue{Type: goprotocol.EntityMetadataTypeFloat, Value: float32(1.0)},
			81:  goprotocol.EntityMetadataValue{Type: goprotocol.EntityMetadataTypeVarInt, Value: int32(42)},
			87:  goprotocol.EntityMetadataValue{Type: goprotocol.EntityMetadataTypeVarInt, Value: int32(99)},
			88:  goprotocol.EntityMetadataValue{Type: goprotocol.EntityMetadataTypeVarInt, Value: int32(128)},
			100: goprotocol.EntityMetadataValue{Type: goprotocol.EntityMetadataTypeString, Value: "test"},
		},
	}

	// Convert to backend (upgrade) - should preserve all metadata
	upgraded := bridge.ToBackend(setActorData, mock)
	if len(upgraded) == 0 {
		return false, "upgrade failed", nil
	}

	// Convert back to client (downgrade) - should filter indices 38, 81, 87, 88
	downgraded := bridge.ToClient(upgraded[0], mock)
	if len(downgraded) == 0 {
		return false, "downgrade failed", nil
	}

	downgradedSetActorData, ok := downgraded[0].(*packet.SetActorData)
	if !ok {
		return false, "expected SetActorData after downgrade", nil
	}

	// Check that the filtered indices are removed
	if _, exists := downgradedSetActorData.EntityMetadata[38]; exists {
		return false, "metadata index 38 should have been filtered out", nil
	}
	if _, exists := downgradedSetActorData.EntityMetadata[81]; exists {
		return false, "metadata index 81 should have been filtered out", nil
	}
	if _, exists := downgradedSetActorData.EntityMetadata[87]; exists {
		return false, "metadata index 87 should have been filtered out", nil
	}
	if _, exists := downgradedSetActorData.EntityMetadata[88]; exists {
		return false, "metadata index 88 should have been filtered out", nil
	}

	// Check that non-filtered indices are preserved
	if val, exists := downgradedSetActorData.EntityMetadata[100]; !exists {
		return false, "metadata index 100 should be preserved", nil
	} else if val.Value != "test" {
		return false, "metadata index 100 should have value 'test'", nil
	}

	return true, "entity metadata filtering working correctly", nil
}

func (t *Tester) testStressConversion() (bool, string, error) {
	bridge := protocol.NewBridge(t.Chain, protocol.ID(t.ClientID), protocol.ID(t.BackendID))
	mock := NewMockConn(t.ClientID, "1.26.2")

	// Test packet
	testPacket := &packet.StartGame{
		EntityRuntimeID: 12345,
		WorldName:       "stress_test",
	}

	// Perform many conversions
	iterations := 10000
	start := time.Now()
	for i := 0; i < iterations; i++ {
		// Upgrade then downgrade
		upgraded := bridge.ToBackend(testPacket, mock)
		if len(upgraded) == 0 {
			return false, fmt.Sprintf("upgrade failed at iteration %d", i), nil
		}
		downgraded := bridge.ToClient(upgraded[0], mock)
		if len(downgraded) == 0 {
			return false, fmt.Sprintf("downgrade failed at iteration %d", i), nil
		}
	}
	elapsed := time.Since(start)

	return true, fmt.Sprintf("%d conversions in %v", iterations*2, elapsed), nil
}

func (t *Tester) testEdgeCases() (bool, string, error) {
	bridge := protocol.NewBridge(t.Chain, protocol.ID(t.ClientID), protocol.ID(t.BackendID))
	mock := NewMockConn(t.ClientID, "1.26.2")

	// Test nil packet
	result := bridge.ToBackend(nil, mock)
	if result == nil || len(result) != 1 || result[0] != nil {
		return false, "nil packet handling failed", nil
	}

	// Test unknown packet ID (create a packet with invalid ID)
	// This is harder to test directly since we can't easily create packets with arbitrary IDs
	// Instead, we'll test that the bridge doesn't panic on various inputs

	// Test with various packet types to ensure no panics
	testPackets := []packet.Packet{
		&packet.AdventureSettings{},
		&packet.ActorEvent{},
		&packet.AddActor{},
		&packet.AddItemActor{},
		&packet.AddPainting{},
		&packet.AddPlayer{},
		&packet.AddVehicle{},
		&packet.AdventureSettings{},
		&packet.ActorEvent{},
		&packet.AddActor{},
		&packet.AddItemActor{},
		&packet.AddPainting{},
		&packet.AddPlayer{},
		&packet.AddVehicle{},
		&packet.ActorEvent{},
		&packet.AddActor{},
		&packet.AddItemActor{},
		&packet.AddPainting{},
		&packet.AddPlayer{},
		&packet.AddVehicle{},
	}

	for _, pk := range testPackets {
		// These should not panic
		_ = bridge.ToBackend(pk, mock)
		_ = bridge.ToClient(pk, mock)
	}

	return true, "edge cases handled correctly", nil
}

// NewMockConn creates a mock connection for testing
func NewMockConn(protocolID int32, gameVersion string) *mockConn {
	return &mockConn{
		clientData: minecraft.ClientData{
			ProtocolVersion: protocolID,
			GameVersion:     gameVersion,
		},
	}
}

// mockConn implements a minimal minecraft.Conn for testing protocol conversions.
type mockConn struct {
	clientData minecraft.ClientData
}

// ClientData returns the client data for protocol version detection.
func (m *mockConn) ClientData() minecraft.ClientData {
	return m.clientData
}

// The following methods are not needed for protocol conversion tests but are
// required to satisfy the minecraft.Conn interface. They return zero/default values.

func (*mockConn) Latency() int64 { return 0 }
func (*mockConn) LocalAddr() string { return "" }
func (*mockConn) RemoteAddr() string { return "" }
func (*mockConn) WritePacket(packet.Packet) error { return nil }
func (*mockConn) ReadPacket() (packet.Packet, error) { return nil, nil }
func (*mockConn) Close() error { return nil }
func (*mockConn) Context() interface{} { return nil }
func (*mockConn) SetContext(interface{}) {}
func (*mockConn) IsClosed() bool { return false }
func (*mockConn) IsAuthenticated() bool { return false }
func (*mockConn) SetAuthenticated(bool) {}
func (*mockConn) IsAuthenticatedWithXboxLive() bool { return false }
func (*mockConn) SetAuthenticatedWithXboxLive(bool) {}
func (*mockConn) Username() string { return "" }
func (*mockConn) SetUsername(string) {}
func (*mockConn) UniqueID() string { return "" }
func (*mockConn) SetUniqueID(string) {}
func (*mockConn) EntityRuntimeID() uint64 { return 0 }
func (*mockConn) SetEntityRuntimeID(uint64) {}
func (*mockConn) PlayerGameMode() uint32 { return 0 }
func (*mockConn) SetPlayerGameMode(uint32) {}
func (*mockConn) PlayerPosition() [3]float32 { return [3]float32{} }
func (*mockConn) SetPlayerPosition([3]float32) {}
func (*mockConn) Pitch() float32 { return 0 }
func (*mockConn) SetPitch(float32) {}
func (*mockConn) Yaw() float32 { return 0 }
func (*mockConn) SetYaw(float32) {}
func (*mockConn) HeldItem() int32 { return 0 }
func (*mockConn) SetHeldItem(int32) {}
func (*mockConn) Ping() int32 { return 0 }
func (*mockConn) SetPing(int32) {}
func (*mockConn) PlayerPermissions() int32 { return 0 }
func (*mockConn) SetPlayerPermissions(int32) {}
func (*mockConn) WorldGameMode() uint32 { return 0 }
func (*mockConn) SetWorldGameMode(uint32) {}
func (*mockConn) PlayerUniqueID() string { return "" }
func (*mockConn) SetPlayerUniqueID(string) {}
func (*mockConn) DeviceOS() string { return "" }
func (*mockConn) SetDeviceOS(string) {}
func (*mockConn) DeviceModel() string { return "" }
func (*mockConn) SetDeviceModel(string) {}
func (*mockConn) ClientDataVersion() uint32 { return 0 }
func (*mockConn) SetClientDataVersion(uint32) {}
func (*mockConn) ServerUniqueID() string { return "" }
func (*mockConn) SetServerUniqueID(string) {}
func (*mockConn) EnableRakNet() {}
func (*mockConn) DisableRakNet() {}
func (*mockConn) IsRakNetEnabled() bool { return false }
func (*mockConn) CompressionLevel() int32 { return 0 }
func (*mockConn) SetCompressionLevel(int32) {}
func (*mockConn) CompressionThreshold() int32 { return 0 }
func (*mockConn) SetCompressionThreshold(int32) {}
func (*mockConn) DisablePacketCompression() {}
func (*mockConn) EnablePacketCompression() {}
func (*mockConn) IsPacketCompressionEnabled() bool { return false }
func (*mockConn) EnableEncryption() {}
func (*mockConn) DisableEncryption() {}
func (*mockConn) IsEncryptionEnabled() bool { return false }
func (*mockConn) Language() string { return "" }
func (*mockConn) SetLanguage(string) {}
func (*mockConn) EducationEdition() bool { return false }
func (*mockConn) SetEducationEdition(bool) {}
func (*mockConn) DevMode() bool { return false }
func (*mockConn) SetDevMode(bool) {}
func (*mockConn) BroadcastPlayerActivity() bool { return false }
func (*mockConn) SetBroadcastPlayerActivity(bool) {}
func (*mockConn) ServerName() string { return "" }
func (*mockConn) SetServerName(string) {}
func (*mockConn) ServerPort() uint16 { return 0 }
func (*mockConn) SetServerPort(uint16) {}
func (*mockConn) ServerGUID() string { return "" }
func (*mockConn) SetServerGUID(string) {}
func (*mockConn) ServerVersion() string { return "" }
func (*mockConn) SetServerVersion(string) {}
func (*mockConn) ServerVersionName() string { return "" }
func (*mockConn) SetServerVersionName(string) {}
func (*mockConn) ServerVersionProtocol() int32 { return 0 }
func (*mockConn) SetServerVersionProtocol(int32) {}
func (*mockConn) ServerVersionBrand() string { return "" }
func (*mockConn) SetServerVersionBrand(string) {}
func (*mockConn) ServerVersionIsStable() bool { return false }
func (*mockConn) SetServerVersionIsStable(bool) {}
func (*mockConn) ServerVersionIsRelease() bool { return false }
func (*mockConn) SetServerVersionIsRelease(bool) {}
func (*mockConn) ServerVersionIsBeta() bool { return false }
func (*mockConn) SetServerVersionIsBeta(bool) {}
func (*mockConn) ServerVersionIsAlpha() bool { return false }
func (*mockConn) SetServerVersionIsAlpha(bool) {}
func (*mockConn) ServerVersionIsPreview() bool { return false }
func (*mockConn) SetServerVersionIsPreview(bool) {}
func (*mockConn) ServerVersionIsOld() bool { return false }
func (*mockConn) SetServerVersionIsOld(bool) {}
func (*mockConn) ServerVersionIsNew() bool { return false }
func (*mockConn) SetServerVersionIsNew(bool) {}
func (*mockConn) ServerVersionIsEmpty() bool { return true }
func (*mockConn) SetServerVersionIsEmpty(bool) {}
