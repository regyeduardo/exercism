package blackjack

// ParseCard returns the integer value of a card following blackjack ruleset.
func ParseCard(card string) int {
	switch card {
		case "ace":
			return 11
		case "two":
			return 2
		case "three":
			return 3
		case "four":
			return 4
		case "five":
			return 5
		case "six":
			return 6
		case "seven":
			return 7
		case "eight":
			return 8
		case "nine":
			return 9
		case "ten":
			return 10
		case "jack", "queen", "king":
			return 10
		default:
			return 0
	}
}

// FirstTurn returns the decision for the first turn, given two cards of the
// player and one card of the dealer.
func FirstTurn(card1 string, card2 string, dealerCard string) string {
	first := ParseCard(card1)
	second := ParseCard(card2)
	enemy := ParseCard(dealerCard)
	dealerTenOrEleven := enemy >= 10 
	sumCards := first + second
	isBetween12_16 := sumCards >= 12 && sumCards <= 16 
	
	switch  {
		case card1 == "ace" && card2 == "ace":
			return "P"
		case sumCards == 21 && !dealerTenOrEleven:
			return "W"
		case sumCards == 21 && dealerTenOrEleven:
			return "S"
		case sumCards >= 17 && sumCards <= 20:
			return "S"
		case isBetween12_16 && enemy < 7:
			return "S"
		case isBetween12_16 && enemy >= 7:
			return "H"
		case sumCards <= 11:
			return "H"
		default:
			return "H"
	}
}
