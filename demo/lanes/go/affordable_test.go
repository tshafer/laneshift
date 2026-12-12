package main

import "testing"

func TestAffordable(t *testing.T) {
	for h, want := range map[string]bool{
		"$argon2id$v=19$m=65536,t=4,p=1$c2FsdHNhbHQ$aGFzaGhhc2hoYXNoaGFzaA": true,
		"$argon2id$v=19$m=65536,m=262144,t=4,p=1$c2FsdA$aGFzaA":             false, // duplicate key
		"$argon2id$v=19$m=262144,t=4,p=1$c2FsdA$aGFzaA":                     false,
		"$argon2id$v=19$m=1,t=1,p=1$c2FsdA$aGFzaA,m=999999":                 true, // only the parameter segment counts
		"$2y$12$abcdefghijklmnopqrstuuabcdefghijklmnopqrstuvwxyz0123456":    true,
		"$2y$31$abcdefghijklmnopqrstuuabcdefghijklmnopqrstuvwxyz0123456":    false,
	} {
		if got := affordable(h); got != want {
			t.Errorf("affordable(%q) = %v, want %v", h, got, want)
		}
	}
}
