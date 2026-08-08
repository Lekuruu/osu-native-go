package osunative

import (
	"math"
	"testing"
)

func TestOsuDifficulty(t *testing.T) {
	ruleset, err := NewRulesetFromID(0)
	if err != nil {
		t.Fatal(err)
	}
	defer ruleset.Close()

	beatmap, err := NewBeatmapFromFile("tests/5438072.osu")
	if err != nil {
		t.Fatal(err)
	}
	defer beatmap.Close()

	modDT, err := NewMod("DT")
	if err != nil {
		t.Fatal(err)
	}
	defer modDT.Close()

	mods, err := NewModsCollection()
	if err != nil {
		t.Fatal(err)
	}
	defer mods.Close()
	mods.Add(modDT)

	calc, err := NewOsuDifficultyCalculator(ruleset, beatmap)
	if err != nil {
		t.Fatal(err)
	}
	defer calc.Close()

	da, err := calc.Calculate(mods)
	if err != nil {
		t.Fatal(err)
	}
	d := da.(*OsuDifficultyAttributes)

	if math.Abs(d.StarRating-7.416097891594974) > 1e-6 {
		t.Errorf("expected star rating 7.416097891594974, got %.15f", d.StarRating)
	}
}

func TestTaikoDifficulty(t *testing.T) {
	ruleset, err := NewRulesetFromID(1)
	if err != nil {
		t.Fatal(err)
	}
	defer ruleset.Close()

	beatmap, err := NewBeatmapFromFile("tests/221923.osu")
	if err != nil {
		t.Fatal(err)
	}
	defer beatmap.Close()

	modDT, err := NewMod("DT")
	if err != nil {
		t.Fatal(err)
	}
	defer modDT.Close()

	mods, err := NewModsCollection()
	if err != nil {
		t.Fatal(err)
	}
	defer mods.Close()
	mods.Add(modDT)

	calc, err := NewTaikoDifficultyCalculator(ruleset, beatmap)
	if err != nil {
		t.Fatal(err)
	}
	defer calc.Close()

	da, err := calc.Calculate(mods)
	if err != nil {
		t.Fatal(err)
	}
	d := da.(*TaikoDifficultyAttributes)

	if math.Abs(d.StarRating-5.776751574977793) > 1e-6 {
		t.Errorf("expected star rating 5.776751574977793, got %.15f", d.StarRating)
	}
}

func TestCatchDifficulty(t *testing.T) {
	ruleset, err := NewRulesetFromID(2)
	if err != nil {
		t.Fatal(err)
	}
	defer ruleset.Close()

	beatmap, err := NewBeatmapFromFile("tests/4289411.osu")
	if err != nil {
		t.Fatal(err)
	}
	defer beatmap.Close()

	mods, err := NewModsCollection()
	if err != nil {
		t.Fatal(err)
	}
	defer mods.Close()

	calc, err := NewCatchDifficultyCalculator(ruleset, beatmap)
	if err != nil {
		t.Fatal(err)
	}
	defer calc.Close()

	da, err := calc.Calculate(mods)
	if err != nil {
		t.Fatal(err)
	}
	d := da.(*CatchDifficultyAttributes)

	if math.Abs(d.StarRating-7.919885068520697) > 1e-6 {
		t.Errorf("expected star rating 7.919885068520697, got %.15f", d.StarRating)
	}
}

func TestManiaDifficulty(t *testing.T) {
	ruleset, err := NewRulesetFromID(3)
	if err != nil {
		t.Fatal(err)
	}
	defer ruleset.Close()

	beatmap, err := NewBeatmapFromFile("tests/5107047.osu")
	if err != nil {
		t.Fatal(err)
	}
	defer beatmap.Close()

	mods, err := NewModsCollection()
	if err != nil {
		t.Fatal(err)
	}
	defer mods.Close()

	calc, err := NewManiaDifficultyCalculator(ruleset, beatmap)
	if err != nil {
		t.Fatal(err)
	}
	defer calc.Close()

	da, err := calc.Calculate(mods)
	if err != nil {
		t.Fatal(err)
	}
	d := da.(*ManiaDifficultyAttributes)

	if math.Abs(d.StarRating-11.627630733008322) > 1e-6 {
		t.Errorf("expected star rating 11.627630733008322, got %.15f", d.StarRating)
	}
}
