package main

import (
	"reflect"
	"testing"
)

func TestFindCardsByName(t *testing.T) {
	// GIVEN a database with cards named in English, Japanese and Korean
	names := []cardName{
		{cardID: 4007, name: "Blue-Eyes White Dragon"},
		{cardID: 4007, name: "青眼の白龍"},
		{cardID: 4007, name: "푸른 눈의 백룡"},
		{cardID: 4841, name: "Raimei"},
		{cardID: 8082, name: "Rai-Mei"},
		{cardID: 9455, name: "Malefic Blue-Eyes White Dragon"},
		{cardID: 15150, name: "青眼の白龍", isRushDuel: true},
		{cardID: 17784, name: "The Bystial Lubellion"},
		{cardID: 17788, name: "Lubellion the Searing Dragon"},
		{cardID: 19188, name: "S:P Little Knight"},
		{cardID: 19188, name: "S：Pリトルナイト"},
		{cardID: 20001, name: "Señor Capybara"},
		{cardID: 20002, name: "ガード"},
		{cardID: 20003, name: "カード"},
		{cardID: 20004, name: "☆"},
	}

	for _, c := range []struct {
		desc  string
		query string
		want  []int
	}{
		{"official name", "S:P Little Knight", []int{19188}},
		{"upper case and punctuation do not matter", "sp little knight", []int{19188}},
		{"file name of a card image", "s_p_little_knight", []int{19188}},
		{"accents do not matter", "senor capybara", []int{20001}},
		{"Japanese name in half-width letters", "S:Pリトルナイト", []int{19188}},
		{"Japanese voiced sound marks matter", "ガード", []int{20002}},
		{"Korean name without spaces", "푸른눈의백룡", []int{4007}},
		{"whole name wins over a longer name containing it", "Blue-Eyes White Dragon", []int{4007}},
		{"part of one name", "little knight", []int{19188}},
		{"part of several names", "lubellion", []int{17784, 17788}},
		{"different cards with almost the same name", "raimei", []int{4841, 8082}},
		{"name shared by a Standard and a Rush Duel card", "青眼の白龍", []int{4007, 15150}},
		{"spelling mistake", "little night", nil},
		{"only punctuation", "?!", nil},
		{"nothing", "", nil},
	} {
		// WHEN the user looks for a card by that name
		var got []int
		for _, card := range findCardsByName(names, c.query) {
			got = append(got, card.cardID)
		}

		// THEN every card the name can mean is found, once
		if !reflect.DeepEqual(got, c.want) {
			t.Errorf("%v: findCardsByName(%q) = %v, want %v", c.desc, c.query, got, c.want)
		}
	}
}
