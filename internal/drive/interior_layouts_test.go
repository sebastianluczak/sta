package drive

import (
	"image"
	"testing"
)

func TestDetailedBankLayout(t *testing.T) {
	bounds := image.Rect(0, 0, 400, 400)
	bank := DetailedBank(bounds)

	if bank.Kind != InteriorBank {
		t.Errorf("Bank kind = %v, want %v", bank.Kind, InteriorBank)
	}

	// Should have multiple rooms
	if len(bank.Rooms) < 6 {
		t.Errorf("Bank should have at least 6 rooms, got %d", len(bank.Rooms))
	}

	// Should have guards
	if len(bank.Guards) < 3 {
		t.Errorf("Bank should have at least 3 guards, got %d", len(bank.Guards))
	}

	// All guards should have patrol routes
	for i, guard := range bank.Guards {
		if len(guard.Route) == 0 {
			t.Errorf("Guard %d has no patrol route", i)
		}
	}

	// Check vault exists and is locked
	vaultFound := false
	for _, room := range bank.Rooms {
		if room.Kind == RoomVault {
			vaultFound = true
			if len(room.Doors) == 0 {
				t.Error("Vault should have a door")
			}
			if len(room.Loot) == 0 {
				t.Error("Vault should have loot")
			}
			if room.Doors[0].State != DoorLocked {
				t.Errorf("Vault door should be locked, got %v", room.Doors[0].State)
			}
		}
	}
	if !vaultFound {
		t.Error("Bank should have a vault room")
	}

	// Check total loot value
	totalValue := 0
	for _, room := range bank.Rooms {
		for _, loot := range room.Loot {
			totalValue += loot.Value
		}
	}
	if totalValue < 6000 {
		t.Errorf("Bank total loot value = %d, expected >= 6000", totalValue)
	}
}

func TestDetailedStoreLayout(t *testing.T) {
	bounds := image.Rect(0, 0, 300, 300)
	store := DetailedStore(bounds)

	if store.Kind != InteriorStore {
		t.Errorf("Store kind = %v, want %v", store.Kind, InteriorStore)
	}

	// Should have multiple rooms
	if len(store.Rooms) < 5 {
		t.Errorf("Store should have at least 5 rooms, got %d", len(store.Rooms))
	}

	// Should have guards
	if len(store.Guards) < 2 {
		t.Errorf("Store should have at least 2 guards, got %d", len(store.Guards))
	}

	// Check checkout area has loot
	checkoutFound := false
	for _, room := range store.Rooms {
		for _, loot := range room.Loot {
			if loot.Value >= 800 {
				checkoutFound = true
			}
		}
	}
	if !checkoutFound {
		t.Error("Store should have checkout loot")
	}
}

func TestBarInteriorLayout(t *testing.T) {
	bounds := image.Rect(0, 0, 300, 250)
	bar := BarInterior(bounds)

	if bar.Kind != InteriorStore {
		t.Errorf("Bar kind should be Store type, got %v", bar.Kind)
	}

	// Should have fewer guards than bank
	if len(bar.Guards) != 1 {
		t.Errorf("Bar should have 1 guard, got %d", len(bar.Guards))
	}

	// Check for VIP room with locked door
	vipFound := false
	for _, room := range bar.Rooms {
		if room.Kind == RoomBackRoom {
			for _, door := range room.Doors {
				if door.State == DoorLocked {
					vipFound = true
				}
			}
		}
	}
	if !vipFound {
		t.Error("Bar should have a locked VIP room")
	}
}

func TestOfficeInteriorLayout(t *testing.T) {
	bounds := image.Rect(0, 0, 350, 300)
	office := OfficeInterior(bounds)

	if office.Kind != InteriorStore {
		t.Errorf("Office kind should be Store type, got %v", office.Kind)
	}

	// Should have minimal guards
	if len(office.Guards) < 1 {
		t.Errorf("Office should have at least 1 guard, got %d", len(office.Guards))
	}

	// Check server room exists
	serverFound := false
	for _, room := range office.Rooms {
		if room.Kind == RoomBackRoom {
			for _, door := range room.Doors {
				if door.State == DoorLocked {
					serverFound = true
				}
			}
		}
	}
	if !serverFound {
		t.Error("Office should have a locked server room")
	}
}

func TestBankGuardCoverage(t *testing.T) {
	bounds := image.Rect(0, 0, 400, 400)
	bank := DetailedBank(bounds)

	// All bank guards should have distinct patrol routes
	routeStarts := make(map[image.Point]int)
	for _, guard := range bank.Guards {
		if len(guard.Route) > 0 {
			start := guard.Route[0]
			routeStarts[start]++
		}
	}

	// Most routes should be unique (allowing some overlap)
	uniqueRoutes := len(routeStarts)
	if uniqueRoutes < 2 {
		t.Errorf("Bank guards should have diverse patrol routes, got %d unique starts", uniqueRoutes)
	}
}

func TestStoreGuardSpacing(t *testing.T) {
	bounds := image.Rect(0, 0, 300, 300)
	store := DetailedStore(bounds)

	// Guards should be in different areas
	guard1X := store.Guards[0].X
	guard2X := store.Guards[1].X
	diff := guard1X - guard2X
	if diff < 0 {
		diff = -diff
	}

	// Should have horizontal spacing
	if diff < 20 {
		t.Errorf("Store guards should be spaced apart, diff = %f", diff)
	}
}

func TestLayoutsHaveEntrances(t *testing.T) {
	tests := []struct {
		name     string
		interior *Interior
	}{
		{"DetailedBank", DetailedBank(image.Rect(0, 0, 400, 400))},
		{"DetailedStore", DetailedStore(image.Rect(0, 0, 300, 300))},
		{"Bar", BarInterior(image.Rect(0, 0, 300, 250))},
		{"Office", OfficeInterior(image.Rect(0, 0, 350, 300))},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.interior.Entrance.Empty() {
				t.Error("Interior should have entrance defined")
			}
			if tt.interior.Entrance.Dx() == 0 || tt.interior.Entrance.Dy() == 0 {
				t.Error("Entrance should have valid dimensions")
			}
		})
	}
}

func TestLayoutsHaveVariedLoot(t *testing.T) {
	layouts := []*Interior{
		DetailedBank(image.Rect(0, 0, 400, 400)),
		DetailedStore(image.Rect(0, 0, 300, 300)),
		BarInterior(image.Rect(0, 0, 300, 250)),
		OfficeInterior(image.Rect(0, 0, 350, 300)),
	}

	for _, interior := range layouts {
		totalLoot := 0
		for _, room := range interior.Rooms {
			totalLoot += len(room.Loot)
		}

		if totalLoot == 0 {
			t.Errorf("%v should have loot", interior.Kind)
		}
	}
}

func TestBankVaultIsHardToAccess(t *testing.T) {
	bounds := image.Rect(0, 0, 400, 400)
	bank := DetailedBank(bounds)

	// Find vault
	var vault *Room
	for i := range bank.Rooms {
		if bank.Rooms[i].Kind == RoomVault {
			vault = &bank.Rooms[i]
			break
		}
	}

	if vault == nil {
		t.Fatal("Bank should have a vault")
	}

	// Vault should be locked
	if len(vault.Doors) == 0 {
		t.Fatal("Vault should have a door")
	}

	if vault.Doors[0].State != DoorLocked {
		t.Error("Vault door should be locked")
	}

	// Vault should have high-value loot
	if len(vault.Loot) == 0 {
		t.Fatal("Vault should have loot")
	}

	if vault.Loot[0].Value < 4000 {
		t.Errorf("Vault loot value = %d, expected >= 4000", vault.Loot[0].Value)
	}
}

func TestLayoutRoomKindsAreValid(t *testing.T) {
	layouts := []*Interior{
		DetailedBank(image.Rect(0, 0, 400, 400)),
		DetailedStore(image.Rect(0, 0, 300, 300)),
		BarInterior(image.Rect(0, 0, 300, 250)),
		OfficeInterior(image.Rect(0, 0, 350, 300)),
	}

	validKinds := map[RoomKind]bool{
		RoomEntrance:        true,
		RoomMainHall:        true,
		RoomCorridor:        true,
		RoomVault:           true,
		RoomBackRoom:        true,
		RoomSecurityOffice:  true,
	}

	for _, interior := range layouts {
		for _, room := range interior.Rooms {
			if !validKinds[room.Kind] {
				t.Errorf("Invalid room kind: %v", room.Kind)
			}
		}
	}
}

func TestGuardFOVRangesAreRealistic(t *testing.T) {
	layouts := []*Interior{
		DetailedBank(image.Rect(0, 0, 400, 400)),
		DetailedStore(image.Rect(0, 0, 300, 300)),
		BarInterior(image.Rect(0, 0, 300, 250)),
		OfficeInterior(image.Rect(0, 0, 350, 300)),
	}

	for _, interior := range layouts {
		for _, guard := range interior.Guards {
			// FOV range should be realistic (80-200 pixels)
			if guard.FOV.Range < 80 || guard.FOV.Range > 200 {
				t.Errorf("Guard FOV range = %f, expected 80-200", guard.FOV.Range)
			}

			// FOV angle should be reasonable
			angleDiff := guard.FOV.AngleEnd - guard.FOV.AngleStart
			if angleDiff < 0.5 || angleDiff > 3.15 { // ~0.5 to 180 degrees
				t.Errorf("Guard FOV angle range = %f, expected 0.5-3.15", angleDiff)
			}
		}
	}
}
