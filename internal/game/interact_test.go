package game

import (
	"image"
	"image/color"
	"strings"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/sebastianluczak/sta/internal/drive"
)

func TestShopTitlesAreDistinct(t *testing.T) {
	t.Parallel()

	seen := map[string]bool{}
	for _, kind := range []drive.ShopKind{drive.ShopGuns, drive.ShopStore, drive.ShopCafe, drive.ShopBar} {
		title := shopTitle(kind)
		if title == "" || title == "SHOP" || seen[title] {
			t.Errorf("shop kind %v has title %q", kind, title)
		}
		seen[title] = true
	}
}

func TestInteractionLabels(t *testing.T) {
	t.Parallel()

	cases := []struct {
		act  drive.Interaction
		want string
	}{
		{drive.Interaction{Kind: drive.InteractShop, Shop: drive.ShopCafe}, "CAFE"},
		{drive.Interaction{Kind: drive.InteractShelf, Goods: drive.GoodsSnack, Price: 6}, "BUY SNACK 6"},
		{drive.Interaction{Kind: drive.InteractShelf, Goods: drive.GoodsAmmo}, "BUY AMMO"},
		{drive.Interaction{Kind: drive.InteractTalk}, "TALK"},
	}
	for _, tt := range cases {
		if got := interactionLabel(tt.act); got != tt.want {
			t.Errorf("interactionLabel(%+v) = %q, want %q", tt.act, got, tt.want)
		}
	}
}

func TestShopItemText(t *testing.T) {
	t.Parallel()

	name, detail := shopItemText(drive.ShopItem{Kind: drive.ItemWeapon, Weapon: drive.WeaponPistol, Rounds: 24}, 0)
	if name != "PISTOL" || !strings.Contains(detail, "24 ROUNDS") {
		t.Errorf("weapon line %q %q", name, detail)
	}
	name, detail = shopItemText(drive.ShopItem{Kind: drive.ItemAmmo, Weapon: drive.WeaponSMG, Rounds: 60}, 12)
	if name != "SMG AMMO" || !strings.Contains(detail, "YOU HAVE 12") {
		t.Errorf("ammunition line %q %q", name, detail)
	}
	name, detail = shopItemText(drive.ShopItem{Kind: drive.ItemGoods, Goods: drive.GoodsMedkit}, 0)
	if name != "MEDKIT" || detail != "+60 HEALTH" {
		t.Errorf("goods line %q %q", name, detail)
	}
}

func TestEveryUniformHasADistinctOutfit(t *testing.T) {
	t.Parallel()

	for uniform := drive.UniformApron; uniform < drive.UniformKinds; uniform++ {
		look := staffLooks[uniform]
		if look.shirt == (color.RGBA{}) || look.pants == (color.RGBA{}) || look.skin == (color.RGBA{}) {
			t.Errorf("uniform %d has no colours", uniform)
		}
		for other := uniform + 1; other < drive.UniformKinds; other++ {
			if n := differences(renderPed(look, 0), renderPed(staffLooks[other], 0)); n < 15 {
				t.Errorf("uniforms %d and %d differ in only %d pixels", uniform, other, n)
			}
		}
		for _, crowd := range pedLooks {
			if n := differences(renderPed(look, 0), renderPed(crowd, 0)); n < 10 {
				t.Errorf("uniform %d is hard to tell from a passer-by: %d pixels differ", uniform, n)
			}
		}
	}
}

func TestPurchasePopupsNameTheGoods(t *testing.T) {
	t.Parallel()

	var w walletDisplay
	w.spend(drive.Purchase{Item: drive.PurchaseGoods, Goods: drive.GoodsCake, Cost: 9})
	w.spend(drive.Purchase{Item: drive.PurchaseAmmo, Cost: 30})
	if got := purchaseText(w.popups[0]); got != "CAKE" {
		t.Errorf("goods popup says %q, want the goods by name", got)
	}
	if got := purchaseText(w.popups[1]); got != "AMMO" {
		t.Errorf("ammunition popup says %q", got)
	}
}

func TestHandsUpPoseShowsBothArmsInTheAir(t *testing.T) {
	t.Parallel()

	looks := append([]pedLook{}, pedLooks[:drive.PedLooks]...)
	looks = append(looks, staffLooks[drive.UniformApron:]...)
	for i, look := range looks {
		up := renderPed(look, frameHandsUp)
		for frame := range 2 {
			if n := differences(up, renderPed(look, frame)); n < 6 {
				t.Errorf("outfit %d: the hands-up pose differs from walking frame %d in only %d pixels", i, frame, n)
			}
		}
		skin := scale(look.skin, 1)
		for _, y := range [...]int{0, 8} {
			if got := up.NRGBAAt(7, y); got != skin {
				t.Errorf("outfit %d: pixel (7, %d) is %v, want a raised hand coloured %v", i, y, got, skin)
			}
		}
	}
}

func TestOccupantSpritesFollowTheirMood(t *testing.T) {
	t.Parallel()

	g := &Game{peds: newPedSprites()}
	crowd := drive.Occupant{Look: 2}
	staff := drive.Occupant{Uniform: drive.UniformBartender}
	if g.occupantSprite(crowd) != g.peds.walk[2][0] || g.occupantSprite(staff) != g.peds.staff[drive.UniformBartender][0] {
		t.Error("calm people should stand in their ordinary frame")
	}
	crowd.Mood, staff.Mood = drive.MoodHandsUp, drive.MoodHandsUp
	if g.occupantSprite(crowd) != g.peds.handsUp[2] || g.occupantSprite(staff) != g.peds.staffHandsUp[drive.UniformBartender] {
		t.Error("frightened people should put their hands up")
	}
	crowd.Mood, crowd.Stride = drive.MoodFleeing, pedStepLength*1.2
	if g.occupantSprite(crowd) != g.peds.walk[2][1] {
		t.Error("someone running should use the walking frame for how far they have gone")
	}
	crowd.Seated = true
	if g.occupantSprite(crowd) != g.peds.walk[2][0] {
		t.Error("someone sitting down does not swing their legs")
	}
	crowd.Mood = drive.MoodStartled
	if g.occupantSprite(crowd) != g.peds.walk[2][0] {
		t.Error("someone only startled has not raised their hands yet")
	}
}

func TestSpeechIsOnlyShownNearTheScreen(t *testing.T) {
	t.Parallel()

	screen := image.Rect(0, 0, 1000, 600)
	cases := []struct {
		name   string
		sx, sy float64
		want   bool
	}{
		{"middle", 500, 300, true},
		{"just off the left, box still partly visible", -50, 300, true},
		{"far off the left", -800, 300, false},
		{"far off the right", 2000, 300, false},
		{"far above", 500, -400, false},
		{"far below", 500, 1500, false},
	}
	for _, tt := range cases {
		if got := saidOnScreen(tt.sx, tt.sy, 200, 40, screen); got != tt.want {
			t.Errorf("%s: saidOnScreen(%v, %v) = %v, want %v", tt.name, tt.sx, tt.sy, got, tt.want)
		}
	}
}

func TestLootLabelsAndPayouts(t *testing.T) {
	t.Parallel()

	if got := interactionLabel(drive.Interaction{Kind: drive.InteractLoot, Loot: drive.LootWatches, Price: 120}); got != "TAKE WATCHES 120" {
		t.Errorf("loot prompt %q", got)
	}
	if got := interactionLabel(drive.Interaction{Kind: drive.InteractSell, Price: 305}); got != "SELL LOOT 305" {
		t.Errorf("sell prompt %q", got)
	}
	if payoutLabel(drive.PayoutLoot) != "LOOT" {
		t.Errorf("loot payout label %q", payoutLabel(drive.PayoutLoot))
	}
	if got := interactionLabel(drive.Interaction{Kind: drive.InteractVault, Price: 1000}); got != "ROB VAULT 1000" {
		t.Errorf("vault prompt %q", got)
	}
	if payoutLabel(drive.PayoutBank) != "BANK" {
		t.Errorf("bank payout label %q", payoutLabel(drive.PayoutBank))
	}
}

func TestGuardSpritesShowTheirStateAndLieDownWhenShot(t *testing.T) {
	t.Parallel()

	g := &Game{peds: newPedSprites()}
	guard := drive.Occupant{Role: drive.RoleGuard, Uniform: drive.UniformGuard, Stride: pedStepLength * 1.2}
	if g.occupantSprite(guard) != g.peds.staff[drive.UniformGuard][1] {
		t.Error("a guard on patrol should use the walking frame for how far they have gone")
	}
	guard.Mood = drive.MoodAlert
	if g.occupantSprite(guard) != g.peds.staff[drive.UniformGuard][1] {
		t.Error("a hunting guard should run")
	}
	guard.Mood = drive.MoodDown
	if g.occupantSprite(guard) != g.peds.staffDown[drive.UniformGuard] {
		t.Error("a guard who has been shot should lie flat")
	}
	for uniform := drive.UniformApron; uniform < drive.UniformKinds; uniform++ {
		if g.peds.staffDown[uniform] == nil || g.peds.staff[uniform][0] == nil || g.peds.staffHandsUp[uniform] == nil {
			t.Errorf("uniform %d is missing a picture", uniform)
		}
	}
	crowd := drive.Occupant{Look: 1, Mood: drive.MoodDown}
	if g.occupantSprite(crowd) != g.peds.down[1] {
		t.Error("an ordinary person who is down should lie flat")
	}
}

func TestPalletsShowWhatIsOnThemUntilTheyAreTaken(t *testing.T) {
	t.Parallel()

	city := drive.New().City()
	var in drive.Interior
	for _, candidate := range city.Interiors {
		if candidate.Kind == drive.InteriorWarehouse {
			in = candidate
			break
		}
	}
	pallet, rack := -1, -1
	for i, f := range in.Furniture {
		if f.Kind == drive.FurnitureLootCrate && pallet < 0 {
			pallet = i
		}
		if f.Kind == drive.FurnitureShelf && rack < 0 {
			rack = i
		}
	}
	if pallet < 0 || rack < 0 {
		t.Fatal("a warehouse needs a pallet and a rack")
	}
	var view ebiten.GeoM
	fresh := interiorUniforms(in, view, skyAt(12), 1, nil)["Goods"].([]float32)
	if fresh[pallet] != float32(in.Furniture[pallet].Loot) || fresh[pallet] < 1 || fresh[pallet] > 4 {
		t.Errorf("a full pallet reports %v, want the kind of loot on it", fresh[pallet])
	}
	if fresh[rack] != float32(drive.GoodsCargo) {
		t.Errorf("a rack reports %v, want the cargo colour %v", fresh[rack], drive.GoodsCargo)
	}
	taken := interiorUniforms(in, view, skyAt(12), 1, func(piece int) bool { return piece == pallet })["Goods"].([]float32)
	if taken[pallet] != 0 {
		t.Errorf("an emptied pallet reports %v, want 0", taken[pallet])
	}
	if taken[rack] != fresh[rack] {
		t.Error("emptying a pallet changed a rack")
	}
}

func TestVaultAppearanceChangesAfterRobbery(t *testing.T) {
	t.Parallel()

	for _, in := range drive.New().City().Interiors {
		if in.Kind != drive.InteriorBank {
			continue
		}
		for i, piece := range in.Furniture {
			if piece.Kind != drive.FurnitureVault {
				continue
			}
			fresh := interiorUniforms(in, ebiten.GeoM{}, skyAt(12), 1, nil)["Goods"].([]float32)
			empty := interiorUniforms(in, ebiten.GeoM{}, skyAt(12), 1, func(n int) bool { return n == i })["Goods"].([]float32)
			if fresh[i] != 1 || empty[i] != 0 {
				t.Fatalf("vault appearance: fresh=%v empty=%v", fresh[i], empty[i])
			}
			return
		}
	}
	t.Fatal("no bank vault found")
}
