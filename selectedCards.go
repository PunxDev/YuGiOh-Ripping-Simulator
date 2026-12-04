package main

import "math/rand"

type RarityType int

const (
	UltraRare RarityType = iota
	UltraRareExtended
	StarlightRare
	StarlightRareExtended
	SecretRare
	GrandMasterRare
)

func (r RarityType) String() string {
	switch r {
	case UltraRare:
		return "Ultra Rare"
	case UltraRareExtended:
		return "Ultra Rare, Extended Art"
	case StarlightRare:
		return "Starlight Rare"
	case StarlightRareExtended:
		return "Starlight Rare, Extended Art"
	case SecretRare:
		return "Secret Rare"
	case GrandMasterRare:
		return "Grand Master Rare"
	default:
		return "ERROR"
	}
}

type Card struct {
	Name   string
	Rarity RarityType
	Value  float32
}

var MAMOCards = [...]Card{
	Card{Name: "A Bao", Rarity: UltraRare, Value: 0.34},
	Card{Name: "Ancient Warriors", Rarity: UltraRare, Value: 0.18},
	Card{Name: "Archfiend", Rarity: UltraRare, Value: 0.26},
	Card{Name: "Artmage Academic", Rarity: UltraRare, Value: 0.22},
	Card{Name: "Artmage Impasto", Rarity: UltraRare, Value: 0.27},
	Card{Name: "Kusanagi", Rarity: UltraRare, Value: 0.19},
	Card{Name: "Atrograph", Rarity: UltraRare, Value: 1.46},
	Card{Name: "Breakthrough", Rarity: UltraRare, Value: 0.25},
	Card{Name: "Chimera", Rarity: UltraRare, Value: 0.20},
	Card{Name: "Clown Crew", Rarity: UltraRare, Value: 0.21},
	Card{Name: "Crimson Call", Rarity: UltraRare, Value: 0.21},
	Card{Name: "Crowley", Rarity: UltraRare, Value: 0.36},
	Card{Name: "Cyberse Code", Rarity: UltraRare, Value: 0.47},
	Card{Name: "Cyberse Contract", Rarity: UltraRare, Value: 3.01},
	Card{Name: "DDD Alfred", Rarity: UltraRare, Value: 0.26},
	Card{Name: "Dark Cavalry", Rarity: UltraRare, Value: 0.25},
	Card{Name: "Dark Ceruvim", Rarity: UltraRare, Value: 0.34},
	Card{Name: "Dark Magical Curtain", Rarity: UltraRare, Value: 16.93},
	Card{Name: "Dark Magician the Magician of Black Magic", Rarity: UltraRare, Value: 0.39},
	Card{Name: "Dark Magician the Pharaoh's Servant", Rarity: UltraRare, Value: 7.76},
	Card{Name: "Dark Ruler No More", Rarity: UltraRare, Value: 0.36},
	Card{Name: "Darklord Gulgolet", Rarity: UltraRare, Value: 0.30},
	Card{Name: "Deception of Sinful", Rarity: UltraRare, Value: 0.60},
	Card{Name: "Decode Talker Int", Rarity: UltraRare, Value: 0.34},
	Card{Name: "Delinquent Duo", Rarity: UltraRare, Value: 1.25},
	Card{Name: "Diabellstar the Black Witch", Rarity: UltraRare, Value: 0.40},
	Card{Name: "Zeus", Rarity: UltraRare, Value: 0.38},
	Card{Name: "Dragluxion", Rarity: UltraRare, Value: 0.25},
	Card{Name: "DoomZ Charge", Rarity: UltraRare, Value: 0.24},
	Card{Name: "DoomZ Destruction", Rarity: UltraRare, Value: 0.21},
	Card{Name: "Lukias", Rarity: UltraRare, Value: 0.25},
	Card{Name: "Liquid Soldier", Rarity: UltraRare, Value: 0.24},
	Card{Name: "Elzette of the White Forest", Rarity: UltraRare, Value: 0.31},
	Card{Name: "Elzette Azamina", Rarity: UltraRare, Value: 0.24},
	Card{Name: "Evil Hero Neos Lord", Rarity: UltraRare, Value: 0.25},
	Card{Name: "Exosisters Magnifica", Rarity: UltraRare, Value: 0.20},
	Card{Name: "Findora the Flying Fortress", Rarity: UltraRare, Value: 0.19},
	Card{Name: "Favorite Hero Flame", Rarity: UltraRare, Value: 2.70},
	Card{Name: "Shining Flare", Rarity: UltraRare, Value: 1.30},
	Card{Name: "Filia", Rarity: UltraRare, Value: 0.33},
	Card{Name: "First Penguin", Rarity: UltraRare, Value: 0.42},
	Card{Name: "First Sonar", Rarity: UltraRare, Value: 0.26},
	Card{Name: "Fluffal Wings", Rarity: UltraRare, Value: 0.21},
	Card{Name: "GMX", Rarity: UltraRare, Value: 0.23},
	Card{Name: "GMX Associate Noma", Rarity: UltraRare, Value: 0.24},
	Card{Name: "Gagaga Girl", Rarity: UltraRare, Value: 0.66},
	Card{Name: "Gagaga Magician", Rarity: UltraRare, Value: 0.69},
	Card{Name: "Galatea", Rarity: UltraRare, Value: 0.45},
	Card{Name: "Nepyrim", Rarity: UltraRare, Value: 0.26},
	Card{Name: "Alucard", Rarity: UltraRare, Value: 0.23},
	Card{Name: "Dareios", Rarity: UltraRare, Value: 0.21},
	Card{Name: "Zlilofthonia", Rarity: UltraRare, Value: 0.37},
	Card{Name: "Guardian Slime", Rarity: UltraRare, Value: 0.36},
	Card{Name: "Horscope Sorceror", Rarity: UltraRare, Value: 0.72},
	Card{Name: "IP Masq", Rarity: UltraRare, Value: 0.30},
	Card{Name: "IB", Rarity: UltraRare, Value: 0.20},
	Card{Name: "Infernity Necro", Rarity: UltraRare, Value: 0.28},
	Card{Name: "Iron Chain Dragon", Rarity: UltraRare, Value: 0.96},
	Card{Name: "Izuna", Rarity: UltraRare, Value: 0.88},
	Card{Name: "Keel", Rarity: UltraRare, Value: 0.21},
	Card{Name: "King's Resonance", Rarity: UltraRare, Value: 0.24},
	Card{Name: "Kuriboh", Rarity: UltraRare, Value: 3.81},
	Card{Name: "Lightstorm Dragon", Rarity: UltraRare, Value: 0.60},
	Card{Name: "Malefic Force", Rarity: UltraRare, Value: 0.21},
	Card{Name: "Malefic Paradigm Spirit", Rarity: UltraRare, Value: 0.19},
	Card{Name: "Master Spirit", Rarity: UltraRare, Value: 0.24},
	Card{Name: "Master of Chaos", Rarity: UltraRare, Value: 0.35},
	Card{Name: "Medius the Pure", Rarity: UltraRare, Value: 0.65},
	Card{Name: "Avramax", Rarity: UltraRare, Value: 0.24},
	Card{Name: "Mischief", Rarity: UltraRare, Value: 0.26},
	Card{Name: "Neos Fusion", Rarity: UltraRare, Value: 0.23},
	Card{Name: "Nightmare Throne", Rarity: UltraRare, Value: 0.36},
	Card{Name: "Rising Scale", Rarity: UltraRare, Value: 0.29},
	Card{Name: "Number 39 Utopia", Rarity: UltraRare, Value: 0.51},
	Card{Name: "Odd-Eyes Pendulum", Rarity: UltraRare, Value: 1.27},
	Card{Name: "Onomatokage", Rarity: UltraRare, Value: 0.26},
	Card{Name: "Oricalchos", Rarity: UltraRare, Value: 0.28},
	Card{Name: "Paleozoic Olenoides", Rarity: UltraRare, Value: 0.25},
	Card{Name: "Hat Tricker", Rarity: UltraRare, Value: 0.23},
	Card{Name: "Plushfire", Rarity: UltraRare, Value: 0.25},
	Card{Name: "Yubel", Rarity: UltraRare, Value: 0.35},
	Card{Name: "Poseidra", Rarity: UltraRare, Value: 0.26},
	Card{Name: "Radiant Typhoon Ascendance", Rarity: UltraRare, Value: 0.26},
	Card{Name: "Radiant Typhoon Manifestation", Rarity: UltraRare, Value: 0.29},
	Card{Name: "Rainbow Bridge Bifrost", Rarity: UltraRare, Value: 0.50},
	Card{Name: "MREB Meteor Dragon", Rarity: UltraRare, Value: 0.26},
	Card{Name: "Regenesis Archfiend", Rarity: UltraRare, Value: 0.26},
	Card{Name: "SP Little Knight", Rarity: UltraRare, Value: 0.49},
	Card{Name: "Saint Azamina", Rarity: UltraRare, Value: 0.26},
	Card{Name: "Schwarzchild", Rarity: UltraRare, Value: 0.24},
	Card{Name: "Sea Monster of Theseus", Rarity: UltraRare, Value: 0.34},
	Card{Name: "Secreterion", Rarity: UltraRare, Value: 0.52},
	Card{Name: "Seraphim", Rarity: UltraRare, Value: 0.27},
	Card{Name: "Shining Sarc", Rarity: UltraRare, Value: 0.34},
	Card{Name: "Sinful Spoils of the White Forest", Rarity: UltraRare, Value: 0.34},
	Card{Name: "Sixth Sense", Rarity: UltraRare, Value: 0.69},
	Card{Name: "Engage", Rarity: UltraRare, Value: 0.27},
	Card{Name: "Solfachord Happiness", Rarity: UltraRare, Value: 0.24},
	Card{Name: "Primoa", Rarity: UltraRare, Value: 0.25},
	Card{Name: "Solfegia", Rarity: UltraRare, Value: 0.26},
	Card{Name: "Stardust", Rarity: UltraRare, Value: 1.65},
	Card{Name: "Starjunk Synchron", Rarity: UltraRare, Value: 1.55},
	Card{Name: "Subspace Battle", Rarity: UltraRare, Value: 0.35},
	Card{Name: "Synchro Emergency", Rarity: UltraRare, Value: 2.93},
	Card{Name: "Kashtira", Rarity: UltraRare, Value: 0.28},
	Card{Name: "Suruyna", Rarity: UltraRare, Value: 0.27},
	Card{Name: "Thunder King Kaiju", Rarity: UltraRare, Value: 0.24},
	Card{Name: "Toon Cyber Dragon", Rarity: UltraRare, Value: 0.63},
	Card{Name: "Trwacherous", Rarity: UltraRare, Value: 0.19},
	Card{Name: "Underworld Circle", Rarity: UltraRare, Value: 0.26},
	Card{Name: "Varudras", Rarity: UltraRare, Value: 0.47},
	Card{Name: "Visas Samsara", Rarity: UltraRare, Value: 0.21},
	Card{Name: "WP Fancy Ball", Rarity: UltraRare, Value: 1.80},
	Card{Name: "Waboku", Rarity: UltraRare, Value: 1.67},
	Card{Name: "Whirlwind Fur", Rarity: UltraRare, Value: 0.23},
	Card{Name: "Winged Kuriboh", Rarity: UltraRare, Value: 2.52},
	Card{Name: "Madame Verre", Rarity: UltraRare, Value: 0.18},
	Card{Name: "Dark Magician", Rarity: UltraRareExtended, Value: 200.00},
	Card{Name: "Dark Magical Curtain", Rarity: UltraRareExtended, Value: 154.00},
	Card{Name: "Widow Anchor", Rarity: UltraRareExtended, Value: 138.83},
	Card{Name: "Linkage", Rarity: UltraRareExtended, Value: 137.57},
	Card{Name: "Flame Wingman", Rarity: UltraRareExtended, Value: 56.47},
	Card{Name: "Stardust", Rarity: UltraRareExtended, Value: 68.00},
	Card{Name: "DarkMagician", Rarity: UltraRareExtended, Value: 200.00},
	Card{Name: "DarkMagician", Rarity: UltraRareExtended, Value: 200.00},
	Card{Name: "DarkMagician", Rarity: UltraRareExtended, Value: 200.00},
	Card{Name: "DarkMagician", Rarity: UltraRareExtended, Value: 200.00},
	Card{Name: "DarkMagician", Rarity: UltraRareExtended, Value: 200.00},
	Card{Name: "DarkMagician", Rarity: UltraRareExtended, Value: 200.00},
	Card{Name: "DarkMagician", Rarity: UltraRareExtended, Value: 200.00},
	Card{Name: "DarkMagician", Rarity: UltraRareExtended, Value: 200.00},
	Card{Name: "DarkMagician", Rarity: UltraRareExtended, Value: 200.00},
	Card{Name: "DarkMagician", Rarity: UltraRareExtended, Value: 200.00},
	Card{Name: "DarkMagician", Rarity: UltraRareExtended, Value: 200.00},
	Card{Name: "DarkMagician", Rarity: UltraRareExtended, Value: 200.00},
	Card{Name: "DarkMagician", Rarity: UltraRareExtended, Value: 200.00},
	Card{Name: "DarkMagician", Rarity: UltraRareExtended, Value: 200.00},
	Card{Name: "DarkMagician", Rarity: UltraRareExtended, Value: 200.00},
}

func GetCardsByRarity(cards []Card, r RarityType) []Card {
	var result []Card

	for _, c := range cards {
		if c.Rarity == r {
			result = append(result, c)
		}
	}

	return result
}

func randomRarityMAMOMPromoPack() RarityType {
	n := rand.Intn(100) // 0-99

	switch {
	case n < 85:
		return SecretRare
	default:
		return StarlightRare
	}
}

func randomRarityMAMOMainPack() RarityType {
	n := rand.Intn(10000) // 0-9999

	switch {
	case n < 9647:
		return UltraRare
	case n < 9937:
		return UltraRareExtended
	case n < 9999:
		return StarlightRareExtended
	default:
		return GrandMasterRare

	}
}
