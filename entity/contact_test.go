package entity

import "testing"

func TestGlobalContactCooldown(t *testing.T) {
	player := NewPlayer(100, 100, Otter)
	first, _ := NewEnemy(100, 100, Larvae, player)
	first.ID = 1
	second, _ := NewEnemy(100, 100, Wolf, player)
	second.ID = 2
	if hit := player.ReceiveContact(first); hit.Amount != 6 || player.Health.Current() != 94 || !player.Invulnerable() {
		t.Fatal("initial contact must damage immediately")
	}
	if player.ReceiveContact(second).Amount != 0 {
		t.Fatal("another enemy must not bypass global cooldown")
	}
	player.TickInvulnerability(0.49)
	if player.ReceiveContact(second).Amount != 0 {
		t.Fatal("cooldown expired early")
	}
	player.TickInvulnerability(0.01)
	if player.ReceiveContact(second).Amount != 8 || player.Health.LastSource().EnemyID != 2 {
		t.Fatal("expiry or enemy attribution failed")
	}
	player.TickInvulnerability(1)
	second.Stats.ContactDamage = 200
	if !player.ReceiveContact(second).Killed || player.ReceiveContact(first).Amount != 0 {
		t.Fatal("death must stop further contact damage")
	}
}
