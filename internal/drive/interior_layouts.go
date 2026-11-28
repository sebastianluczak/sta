package drive

import "image"

// DetailedBank creates a sophisticated bank interior with multiple security levels.
// Features: guard coverage, vault protection, escape challenges.
func DetailedBank(bounds image.Rectangle) *Interior {
	interior := NewInterior(InteriorBank, bounds)
	interior.Alarm = AlarmQuiet

	// Layout dimensions
	w := bounds.Dx()
	h := bounds.Dy()
	x0, y0 := bounds.Min.X, bounds.Min.Y

	// ENTRANCE ROOM (front lobby)
	entrance := NewRoom(
		image.Rect(x0, y0, x0+w/3, y0+h/3),
		RoomEntrance,
	)
	entranceDoor := NewDoor(image.Rect(x0, y0+h/6, x0+30, y0+h/6+32))
	entranceDoor.State = DoorOpen
	entrance.AddDoor(entranceDoor)
	interior.AddRoom(entrance)

	// MAIN HALL (customer area with teller counters)
	mainHall := NewRoom(
		image.Rect(x0, y0+h/3, x0+w/3, y0+2*h/3),
		RoomMainHall,
	)
	mainHallDoor := NewDoor(image.Rect(x0+w/6, y0+2*h/3, x0+w/6+30, y0+2*h/3+32))
	mainHall.AddDoor(mainHallDoor)
	mainHall.AddLoot(LootItem{
		Pos:      image.Pt(x0+w/8, y0+h/2),
		Kind:     "cash",
		Value:    1000,
		Weight:   30,
		Quantity: 1,
	})
	interior.AddRoom(mainHall)

	// SECURITY OFFICE (guard hub)
	secOffice := NewRoom(
		image.Rect(x0, y0+2*h/3, x0+w/3, y0+h),
		RoomSecurityOffice,
	)
	interior.AddRoom(secOffice)

	// BACK CORRIDOR (connects main areas)
	corridor := NewRoom(
		image.Rect(x0+w/3, y0+h/3, x0+w/3+40, y0+2*h/3),
		RoomCorridor,
	)
	interior.AddRoom(corridor)

	// VAULT ROOM (high-value target)
	vault := NewRoom(
		image.Rect(x0+w/3+40, y0+h/3, x0+2*w/3, y0+2*h/3),
		RoomVault,
	)
	vaultDoor := NewDoor(image.Rect(x0+w/3+40, y0+h/2-15, x0+w/3+70, y0+h/2+15))
	vaultDoor.State = DoorLocked // Vault door is locked
	vault.AddDoor(vaultDoor)
	vault.AddLoot(LootItem{
		Pos:      image.Pt(x0+w/2, y0+h/2),
		Kind:     "cash",
		Value:    5000,
		Weight:   100,
		Quantity: 1,
	})
	interior.AddRoom(vault)

	// BACK OFFICE (administrative)
	backOffice := NewRoom(
		image.Rect(x0+2*w/3, y0+h/3, x0+w, y0+2*h/3),
		RoomBackRoom,
	)
	interior.AddRoom(backOffice)

	// STORAGE ROOM (side loot)
	storage := NewRoom(
		image.Rect(x0+2*w/3, y0, x0+w, y0+h/3),
		RoomBackRoom,
	)
	storage.AddLoot(LootItem{
		Pos:      image.Pt(x0+5*w/6, y0+h/6),
		Kind:     "cash",
		Value:    500,
		Weight:   20,
		Quantity: 1,
	})
	interior.AddRoom(storage)

	// ROOFTOP ACCESS (potential escape)
	rooftop := NewRoom(
		image.Rect(x0+2*w/3, y0+2*h/3, x0+w, y0+h),
		RoomBackRoom,
	)
	interior.AddRoom(rooftop)

	// Guard placement: strategic coverage
	// Guard 1: Main hall (front-line defense)
	guard1 := NewGuard(float64(x0+w/8), float64(y0+h/2))
	guard1.FOV.Range = 150
	guard1.FOV.AngleStart = -1.047 // -60 degrees
	guard1.FOV.AngleEnd = 1.047    // +60 degrees
	guard1.SetPatrolRoute([]image.Point{
		image.Pt(x0+w/8, y0+h/2),
		image.Pt(x0+w/4, y0+h/2),
		image.Pt(x0+w/4, y0+h/3),
	})
	interior.AddGuard(guard1)

	// Guard 2: Vault entrance (high-priority)
	guard2 := NewGuard(float64(x0+w/2), float64(y0+h/2))
	guard2.FOV.Range = 140
	guard2.FOV.AngleStart = -0.785 // -45 degrees
	guard2.FOV.AngleEnd = 0.785    // +45 degrees
	guard2.SetPatrolRoute([]image.Point{
		image.Pt(x0+w/2, y0+h/2),
		image.Pt(x0+w/2+30, y0+h/2),
		image.Pt(x0+w/2, y0+h/2+30),
	})
	interior.AddGuard(guard2)

	// Guard 3: Security office (communication hub)
	guard3 := NewGuard(float64(x0+w/6), float64(y0+5*h/6))
	guard3.FOV.Range = 160
	guard3.FOV.AngleStart = -1.57 // -90 degrees
	guard3.FOV.AngleEnd = 1.57    // +90 degrees
	guard3.SetPatrolRoute([]image.Point{
		image.Pt(x0+w/6, y0+5*h/6),
		image.Pt(x0+w/6, y0+h),
		image.Pt(x0, y0+5*h/6),
	})
	interior.AddGuard(guard3)

	// Entrance position
	interior.Entrance = image.Rect(x0, y0+h/6, x0+30, y0+h/6+32)

	return interior
}

// DetailedStore creates a sophisticated store/shop interior.
// Features: multiple aisles, back room, guard placement.
func DetailedStore(bounds image.Rectangle) *Interior {
	interior := NewInterior(InteriorStore, bounds)
	interior.Alarm = AlarmQuiet

	w := bounds.Dx()
	h := bounds.Dy()
	x0, y0 := bounds.Min.X, bounds.Min.Y

	// FRONT ENTRANCE
	entrance := NewRoom(
		image.Rect(x0, y0, x0+w/4, y0+h/4),
		RoomEntrance,
	)
	entranceDoor := NewDoor(image.Rect(x0, y0+h/8, x0+40, y0+h/8+32))
	entranceDoor.State = DoorOpen
	entrance.AddDoor(entranceDoor)
	interior.AddRoom(entrance)

	// MAIN SALES FLOOR (shopping area with shelves/fixtures)
	salesFloor := NewRoom(
		image.Rect(x0, y0+h/4, x0+3*w/4, y0+h),
		RoomMainHall,
	)
	interior.AddRoom(salesFloor)

	// CHECKOUT AREA
	checkout := NewRoom(
		image.Rect(x0+3*w/4, y0, x0+w, y0+h/3),
		RoomMainHall,
	)
	checkout.AddLoot(LootItem{
		Pos:      image.Pt(x0+7*w/8, y0+h/6),
		Kind:     "cash",
		Value:    800,
		Weight:   25,
		Quantity: 1,
	})
	interior.AddRoom(checkout)

	// OFFICE/MANAGER ROOM
	office := NewRoom(
		image.Rect(x0+3*w/4, y0+h/3, x0+w, y0+2*h/3),
		RoomBackRoom,
	)
	officeDoor := NewDoor(image.Rect(x0+3*w/4, y0+h/2-15, x0+3*w/4+30, y0+h/2+15))
	office.AddDoor(officeDoor)
	interior.AddRoom(office)

	// STORAGE/BACK ROOM
	storage := NewRoom(
		image.Rect(x0+3*w/4, y0+2*h/3, x0+w, y0+h),
		RoomBackRoom,
	)
	storageDoor := NewDoor(image.Rect(x0+3*w/4, y0+5*h/6-15, x0+3*w/4+30, y0+5*h/6+15))
	storage.AddDoor(storageDoor)
	storage.AddLoot(LootItem{
		Pos:      image.Pt(x0+7*w/8, y0+5*h/6),
		Kind:     "supplies",
		Value:    300,
		Weight:   15,
		Quantity: 1,
	})
	interior.AddRoom(storage)

	// Guard placement
	// Guard 1: Floor guard (patrols sales floor)
	guard1 := NewGuard(float64(x0+w/4), float64(y0+h/2))
	guard1.FOV.Range = 130
	guard1.FOV.AngleStart = -1.57 // -90 degrees
	guard1.FOV.AngleEnd = 1.57    // +90 degrees
	guard1.SetPatrolRoute([]image.Point{
		image.Pt(x0+w/4, y0+h/2),
		image.Pt(x0+w/2, y0+h/2),
		image.Pt(x0+w/4, y0+3*h/4),
		image.Pt(x0+w/4, y0+h/2),
	})
	interior.AddGuard(guard1)

	// Guard 2: Checkout guard (protects register area)
	guard2 := NewGuard(float64(x0+7*w/8), float64(y0+h/6))
	guard2.FOV.Range = 100
	guard2.FOV.AngleStart = -1.047 // -60 degrees
	guard2.FOV.AngleEnd = 1.047    // +60 degrees
	guard2.SetPatrolRoute([]image.Point{
		image.Pt(x0+7*w/8, y0+h/6),
		image.Pt(x0+7*w/8, y0+h/4),
	})
	interior.AddGuard(guard2)

	// Entrance position
	interior.Entrance = image.Rect(x0, y0+h/8, x0+40, y0+h/8+32)

	return interior
}

// BarInterior creates a bar/nightclub interior.
// Features: crowded space, multiple exits, dim lighting (harder to spot player).
func BarInterior(bounds image.Rectangle) *Interior {
	interior := NewInterior(InteriorStore, bounds)
	interior.Alarm = AlarmQuiet

	w := bounds.Dx()
	h := bounds.Dy()
	x0, y0 := bounds.Min.X, bounds.Min.Y

	// ENTRY
	entry := NewRoom(
		image.Rect(x0, y0, x0+w/5, y0+h/3),
		RoomEntrance,
	)
	entryDoor := NewDoor(image.Rect(x0, y0+h/6, x0+40, y0+h/6+32))
	entryDoor.State = DoorOpen
	entry.AddDoor(entryDoor)
	interior.AddRoom(entry)

	// MAIN BAR AREA
	bar := NewRoom(
		image.Rect(x0, y0+h/3, x0+3*w/5, y0+h),
		RoomMainHall,
	)
	bar.AddLoot(LootItem{
		Pos:      image.Pt(x0+w/4, y0+2*h/3),
		Kind:     "cash",
		Value:    600,
		Weight:   20,
		Quantity: 1,
	})
	interior.AddRoom(bar)

	// VIP ROOM (harder access, more loot)
	vipRoom := NewRoom(
		image.Rect(x0+3*w/5, y0, x0+w, y0+h/2),
		RoomBackRoom,
	)
	vipDoor := NewDoor(image.Rect(x0+3*w/5, y0+h/4, x0+3*w/5+30, y0+h/4+30))
	vipDoor.State = DoorLocked
	vipRoom.AddDoor(vipDoor)
	vipRoom.AddLoot(LootItem{
		Pos:      image.Pt(x0+4*w/5, y0+h/4),
		Kind:     "cash",
		Value:    1200,
		Weight:   40,
		Quantity: 1,
	})
	interior.AddRoom(vipRoom)

	// BACK OFFICE
	backOffice := NewRoom(
		image.Rect(x0+3*w/5, y0+h/2, x0+w, y0+h),
		RoomBackRoom,
	)
	interior.AddRoom(backOffice)

	// Guard: single bartender-turned-bouncer (less coverage than bank)
	guard1 := NewGuard(float64(x0+w/3), float64(y0+h/2))
	guard1.FOV.Range = 120
	guard1.FOV.AngleStart = -1.57
	guard1.FOV.AngleEnd = 1.57
	guard1.SetPatrolRoute([]image.Point{
		image.Pt(x0+w/3, y0+h/2),
		image.Pt(x0+w/4, y0+h/3),
		image.Pt(x0+w/3, y0+h/2),
	})
	interior.AddGuard(guard1)

	interior.Entrance = image.Rect(x0, y0+h/6, x0+40, y0+h/6+32)
	return interior
}

// OfficeInterior creates a corporate office interior.
// Features: cubicles, conference rooms, light security.
func OfficeInterior(bounds image.Rectangle) *Interior {
	interior := NewInterior(InteriorStore, bounds)
	interior.Alarm = AlarmQuiet

	w := bounds.Dx()
	h := bounds.Dy()
	x0, y0 := bounds.Min.X, bounds.Min.Y

	// ENTRY LOBBY
	lobby := NewRoom(
		image.Rect(x0, y0, x0+w/4, y0+h/2),
		RoomEntrance,
	)
	lobbyDoor := NewDoor(image.Rect(x0, y0+h/4, x0+40, y0+h/4+32))
	lobbyDoor.State = DoorOpen
	lobby.AddDoor(lobbyDoor)
	interior.AddRoom(lobby)

	// CUBICLE FARM (open workspace)
	cubicles := NewRoom(
		image.Rect(x0, y0+h/2, x0+3*w/4, y0+h),
		RoomMainHall,
	)
	interior.AddRoom(cubicles)

	// EXECUTIVE OFFICES
	executive := NewRoom(
		image.Rect(x0+3*w/4, y0, x0+w, y0+h/3),
		RoomBackRoom,
	)
	execDoor := NewDoor(image.Rect(x0+3*w/4, y0+h/6, x0+3*w/4+30, y0+h/6+30))
	executive.AddDoor(execDoor)
	executive.AddLoot(LootItem{
		Pos:      image.Pt(x0+7*w/8, y0+h/6),
		Kind:     "documents",
		Value:    400,
		Weight:   15,
		Quantity: 1,
	})
	interior.AddRoom(executive)

	// CONFERENCE ROOM
	conference := NewRoom(
		image.Rect(x0+3*w/4, y0+h/3, x0+w, y0+2*h/3),
		RoomMainHall,
	)
	interior.AddRoom(conference)

	// SERVER ROOM (secure)
	server := NewRoom(
		image.Rect(x0+3*w/4, y0+2*h/3, x0+w, y0+h),
		RoomBackRoom,
	)
	serverDoor := NewDoor(image.Rect(x0+3*w/4, y0+5*h/6, x0+3*w/4+30, y0+5*h/6+30))
	serverDoor.State = DoorLocked
	server.AddDoor(serverDoor)
	interior.AddRoom(server)

	// Light guard presence
	guard1 := NewGuard(float64(x0+w/4), float64(y0+h/4))
	guard1.FOV.Range = 110
	guard1.FOV.AngleStart = -1.57
	guard1.FOV.AngleEnd = 1.57
	guard1.SetPatrolRoute([]image.Point{
		image.Pt(x0+w/4, y0+h/4),
		image.Pt(x0+w/4, y0+h/2),
	})
	interior.AddGuard(guard1)

	interior.Entrance = image.Rect(x0, y0+h/4, x0+40, y0+h/4+32)
	return interior
}
