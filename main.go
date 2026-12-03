package main

import (
	"fmt"
	"math/rand"
)

func main() {
	for _, c := range MAMOCards {
		fmt.Printf("%s, %s, %f\n", c.Name, c.Rarity.String(), c.Value)
	}
}

func simulateMAMOBox() []Card {
	var pulledCards []Card
	// 1 Promo Pack, 3 cards
	for i := 0; i < 3; i++ {
		randomRarity := randomRarityMAMOMPromoPack()

		rarityCards := GetCardsByRarity(MAMOCards[:], randomRarity)

		randIdx := rand.Intn(len(rarityCards))

		randCard := rarityCards[randIdx]

		pulledCards = append(pulledCards, randCard)

	}

	//3 Regular Pack, 5 cards each
	//-- 4 guaranteed ultras, 1 that can be ultra, ultra extended, starlight extended, or grandmaster

}
