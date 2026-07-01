package protocol

import "github.com/sandertv/gophertunnel/minecraft"

// PrepareGameData rewrites backend login data for the client-side protocol when needed.
func PrepareGameData(clientID, backendID ID, gd minecraft.GameData) minecraft.GameData {
	// The current 924 compatibility path still needs a conservative bootstrap profile.
	if clientID == 924 && backendID != clientID {
		gd.BaseGameVersion = ""
		gd.Dimensions = nil
		gd.Experiments = nil
		gd.PropertyData = nil
		gd.ServerBlockStateChecksum = 0
		gd.ChunkRadius = 8
		gd.PlayerPermissions = 1
	}
	return gd
}
