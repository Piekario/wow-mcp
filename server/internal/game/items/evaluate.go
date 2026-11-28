// SPDX-License-Identifier: GPL-3.0-or-later
// Copyright (C) 2026 Piekasz (GitHub: Piekario). Author attribution must be kept: see NOTICE.

package items

import "sort"

// Evaluation is the assessment of one item against what the character has equipped: for choosing a quest
// reward, but equally for any candidate (bags, vendor).
type Evaluation struct {
	Equippable    bool
	Usable        bool     // false when the addon marked the item as unusable for the character (usable = false)
	Bar           WieldBar // why a weapon cannot be wielded right now, though it may be later
	LevelOk       bool     // the character already has the required level
	RequiredLevel int64
	Slot          string             // the slot where the item does best ("" = cannot be equipped)
	SlotEmpty     bool               // nothing in this slot
	Replaced      []string           // names of the items the candidate would replace in Slot
	Delta         map[string]float64 // difference against what is equipped in this slot (positive = gain)
	Score         float64            // weighted difference (when weights exist), and without weights: item level difference + DPS
	Weighted      bool               // Score was computed from stat weights
	WeightsSilent bool               // weights exist but name none of the changed stats, so Score is item level + DPS
	Ignored       []string           // stats without a weight, skipped in Score
	SellValue     int64              // vendor value for the whole stack (sellPrice x units)
}

// Upgrade says whether the assessment indicates an upgrade: it can be equipped, the character can use it and the score is positive.
func (e Evaluation) Upgrade() bool { return e.Equippable && e.Usable && e.Score > 0 }

// slotRating is the score of one slot comparison. A gain beats no gain, then a score from stat weights beats one
// from item level and DPS, then the higher score wins.
type slotRating struct {
	score    float64
	weighted bool
	skipped  []string
}

func (r slotRating) beats(o slotRating) bool {
	if (r.score > 0) != (o.score > 0) {
		return r.score > 0
	}
	if r.weighted != o.weighted {
		return r.weighted
	}
	return r.score > o.score
}

// rate scores a comparison with the weights. Weights that name none of the changed stats (a weapon that only
// differs in DPS, for a player who weighs agility) say nothing, so item level and DPS decide instead.
func rate(c SlotComparison, w Weights) slotRating {
	if len(w) == 0 {
		return slotRating{score: c.UpgradeScore()}
	}
	score, skipped := w.score(c.Delta)
	if len(c.Delta) > 0 && len(skipped) == len(c.Delta) {
		return slotRating{score: c.UpgradeScore(), skipped: skipped}
	}
	return slotRating{score: score, weighted: true, skipped: skipped}
}

// UpgradeNow is an upgrade the character can also wield today: the weapon skill is trained and an off-hand weapon
// has Dual Wield behind it.
func (e Evaluation) UpgradeNow() bool { return e.Upgrade() && e.Bar == CanWield }

// Evaluate assesses an item against the buyer's equipment. Without weights (nil or empty) it counts the change in item
// level and DPS, like the hints in wow_vendor; with weights, the sum of stat differences times the weight. A weapon
// is only compared in the slots the character can hold it in.
func (b Buyer) Evaluate(it Item, w Weights) Evaluation {
	slots, bar := b.Arms.Fit(it, GearOf(b.Equipped).Compare(it))
	e := Evaluation{
		Equippable: it.Equippable(), Usable: !it.Unusable, Bar: bar,
		RequiredLevel: it.RequiredLevel, LevelOk: it.LevelOk(b.Level), SellValue: it.SellValue(),
	}
	var best slotRating
	unweighted := map[string]bool{}
	for i, c := range slots {
		r := rate(c, w)
		for _, stat := range r.skipped {
			unweighted[stat] = true
		}
		if i > 0 && !r.beats(best) {
			continue
		}
		best = r
		e.Slot, e.Delta, e.Score, e.SlotEmpty = c.Slot, c.Delta, r.score, c.Empty()
		e.Weighted, e.WeightsSilent = r.weighted, len(w) > 0 && !r.weighted
		e.Replaced = e.Replaced[:0]
		for _, worn := range c.Replaced {
			e.Replaced = append(e.Replaced, worn.nameLabel())
		}
	}
	for stat := range unweighted {
		e.Ignored = append(e.Ignored, stat)
	}
	sort.Strings(e.Ignored)
	return e
}
