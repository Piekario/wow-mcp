// SPDX-License-Identifier: GPL-3.0-or-later
// Copyright (C) 2026 Piekasz (GitHub: Piekario). Author attribution must be kept: see NOTICE.

package items

import (
	"wowmcp/internal/game/itemkind"
	"wowmcp/internal/snapshot"
)

const (
	offHandSlot      = "offHand"
	dualWieldSpellID = 674
	// The addon does not ask the client for the Wands skill line, so its absence from the dump says nothing.
	wandSubclass = 19
)

// WieldBar is why the character cannot wield a weapon right now.
type WieldBar int

const (
	CanWield       WieldBar = iota
	NoWeaponSkill           // the character has not trained the weapon's skill
	NeedsDualWield          // an off-hand weapon without Dual Wield
)

// Arms is what the character can wield. A dump without weapon skills or without spells bars nothing, because then
// nothing is known.
type Arms struct {
	Skills      []SkillLine
	SkillsKnown bool
	DualWield   bool
	SpellsKnown bool
}

// readArms reads the weapon skills and Dual Wield; a weapon already worn in the off hand proves Dual Wield too.
func readArms(s snapshot.Snapshot, equipped []Item) Arms {
	a := Arms{Skills: readWeaponSkills(s)}
	if off, worn := GearOf(equipped)[offHandSlot]; worn && (off.offHandWeapon() || off.Weapon.HasDPS) {
		a.DualWield = true
	}
	for _, l := range a.Skills {
		if l.HasID && isWeaponSkillLine(l.ID) {
			a.SkillsKnown = true
			break
		}
	}
	spells := s.List("spells")
	a.SpellsKnown = len(spells) > 0
	for _, raw := range spells {
		if id, ok := snapshot.AsInt(snapshot.AsMap(raw)["id"]); ok && id == dualWieldSpellID {
			a.DualWield = true
			break
		}
	}
	return a
}

func isWeaponSkillLine(id int64) bool {
	for _, line := range weaponSkills {
		if line == id {
			return true
		}
	}
	return false
}

func (a Arms) lacksSkillFor(it Item) bool {
	if !a.SkillsKnown || !it.Is(itemkind.ClassWeapon) || !it.HasSubclass || it.Subclass == wandSubclass {
		return false
	}
	want, known := weaponSkills[it.Subclass]
	if !known {
		return false
	}
	for _, l := range a.Skills {
		if l.HasID && l.ID == want {
			return false
		}
	}
	return true
}

// offHandWeapon: a one-handed or off-hand weapon, as opposed to a shield or a held item.
func (i Item) offHandWeapon() bool {
	return i.EquipLoc == "INVTYPE_WEAPON" || i.EquipLoc == "INVTYPE_WEAPONOFFHAND"
}

func (a Arms) holdsInOffHand(it Item) bool {
	return !it.offHandWeapon() || !a.SpellsKnown || a.DualWield
}

// Fit drops the slots the character cannot use for the item and says why the item cannot be wielded at all.
// A barred item keeps its comparisons, so the answer can still show what it would replace.
func (a Arms) Fit(it Item, cmp []SlotComparison) ([]SlotComparison, WieldBar) {
	if a.lacksSkillFor(it) {
		return cmp, NoWeaponSkill
	}
	if a.holdsInOffHand(it) {
		return cmp, CanWield
	}
	var fit []SlotComparison
	for _, c := range cmp {
		if c.Slot != offHandSlot {
			fit = append(fit, c)
		}
	}
	if len(fit) == 0 && len(cmp) > 0 {
		return cmp, NeedsDualWield
	}
	return fit, CanWield
}
