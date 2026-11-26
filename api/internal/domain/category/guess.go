package category

import (
	"sort"
	"strings"
	"unicode"
)

// Guess returns the category a description most likely belongs to. Matching is
// case-insensitive and whole-word, simple plurals match too, and the most specific keyword
// wins, so "gas bill" is utilities while "gas" is fuel. Payment is never guessed: a
// description without a matching keyword is General.
func Guess(description string) ID {
	tokens := tokenize(description)
	for _, keyword := range guessKeywords {
		if containsPhrase(tokens, keyword.forms) {
			return keyword.id
		}
	}
	return General
}

type guessKeyword struct {
	phrase string
	forms  [][]string
	id     ID
}

// guessKeywordTable holds the words Guess matches, grouped by the category they suggest.
var guessKeywordTable = map[ID][]string{
	Dining: {
		"restaurant", "dinner", "lunch", "breakfast", "brunch", "pizza", "sushi", "pasta",
		"ramen", "burger", "taco", "sandwich", "takeout", "takeaway", "doordash", "grubhub",
		"dining out",
	},
	Groceries: {
		"groceries", "supermarket", "costco", "walmart", "safeway", "kroger", "tesco", "aldi",
		"lidl", "superstore", "produce", "farmers market", "whole foods",
	},
	Drinks: {
		"beer", "wine", "liquor", "whiskey", "whisky", "cocktail", "brewery", "pub", "bar",
		"drink", "booze",
	},
	Coffee: {
		"coffee", "cafe", "café", "espresso", "latte", "cappuccino", "starbucks", "barista",
		"coffee shop",
	},
	Rent: {
		"rent", "landlord", "lease", "tenancy", "mortgage", "sublet",
	},
	Utilities: {
		"utilities", "utility", "hydro", "electric", "electricity", "heating", "heat", "water",
		"sewer", "trash", "garbage", "recycling", "water bill", "electric bill",
		"electricity bill", "power bill", "gas bill", "energy bill", "heating bill",
	},
	Internet: {
		"internet", "wifi", "broadband", "fiber", "fibre", "comcast", "xfinity", "phone bill",
		"internet bill", "cable bill",
	},
	Household: {
		"household", "supplies", "soap", "detergent", "cleaning", "toiletries", "shampoo",
		"paper towels", "toilet paper", "trash bags", "dish soap", "vacuum",
	},
	Furniture: {
		"furniture", "sofa", "couch", "chair", "desk", "mattress", "ikea", "lamp", "wardrobe",
		"dresser",
	},
	Maintenance: {
		"maintenance", "repair", "handyman", "plumber", "plumbing", "tools", "paint",
		"renovation", "contractor", "home depot",
	},
	Pets: {
		"pet", "vet", "veterinary", "dog", "cat", "puppy", "kitten", "groomer", "litter",
		"kibble", "pet food", "dog food",
	},
	Fuel: {
		"fuel", "gas", "petrol", "gasoline", "diesel", "exxon", "chevron", "sunoco", "arco",
		"gas station", "petrol station",
	},
	Parking: {
		"parking", "garage", "parkade", "valet", "toll", "meter", "parking garage",
		"parking meter", "parking ticket", "airport parking",
	},
	Taxi: {
		"taxi", "uber", "lyft", "cab", "rideshare", "ride share", "didi",
	},
	Transit: {
		"transit", "bus", "train", "subway", "metro", "tram", "ferry", "amtrak", "bus ticket",
		"train ticket",
	},
	Flights: {
		"plane", "airplane", "airline", "airfare", "flight", "jetblue", "ryanair", "easyjet",
		"plane ticket",
	},
	Car: {
		"car", "auto", "mechanic", "tires", "tyres", "carwash", "dealership", "dmv",
		"oil change", "car wash", "car repair", "car lease",
	},
	Lodging: {
		"airbnb", "hotel", "hostel", "motel", "vrbo", "booking", "inn", "resort", "lodge",
		"camping", "campground", "bed and breakfast",
	},
	Activities: {
		"tour", "museum", "excursion", "sightseeing", "zoo", "aquarium", "attraction",
		"ticket", "theme park", "national park", "amusement park", "guided tour",
		"disneyland", "disney world",
	},
	Medical: {
		"medical", "doctor", "dentist", "dental", "pharmacy", "prescription", "hospital",
		"clinic", "optometrist", "therapist", "therapy", "copay", "urgent care",
	},
	Insurance: {
		"insurance", "deductible", "policy", "geico", "allstate", "progressive",
		"car insurance", "health insurance", "home insurance", "renters insurance",
		"insurance premium",
	},
	Clothing: {
		"clothing", "clothes", "shirt", "shoe", "sneakers", "jeans", "jacket", "sweater",
		"zara", "uniqlo", "dress",
	},
	Gifts: {
		"gift", "present", "birthday", "wedding", "donation", "charity", "flowers", "bouquet",
		"gift card",
	},
	Education: {
		"education", "tuition", "school", "university", "college", "course", "semester",
		"textbook", "tutor", "exam", "school supplies", "student loan",
	},
	Childcare: {
		"childcare", "daycare", "nanny", "babysitter", "babysitting", "sitter", "preschool",
		"kindergarten",
	},
	Subscriptions: {
		"subscription", "membership", "netflix", "spotify", "hulu", "disney", "icloud",
		"dropbox", "adobe", "patreon", "audible", "amazon prime", "youtube premium",
	},
	Entertainment: {
		"entertainment", "movie", "cinema", "theater", "theatre", "concert", "festival",
		"comedy", "broadway", "movie ticket",
	},
	Games: {
		"game", "steam", "playstation", "xbox", "nintendo", "arcade", "video game",
		"board game",
	},
	Sports: {
		"sport", "gym", "fitness", "yoga", "marathon", "soccer", "football", "basketball",
		"tennis", "climbing", "pilates", "gym membership",
	},
	Music: {
		"music", "album", "vinyl", "guitar", "piano", "deezer", "soundcloud", "apple music",
		"music lesson",
	},
}

var guessKeywords = func() []guessKeyword {
	var keywords []guessKeyword
	for id, phrases := range guessKeywordTable {
		for _, phrase := range phrases {
			words := strings.Fields(strings.ToLower(phrase))
			forms := make([][]string, 0, len(words))
			for _, word := range words {
				forms = append(forms, wordForms(word))
			}
			keywords = append(keywords, guessKeyword{phrase: phrase, forms: forms, id: id})
		}
	}
	sort.Slice(keywords, func(i, j int) bool {
		if len(keywords[i].forms) != len(keywords[j].forms) {
			return len(keywords[i].forms) > len(keywords[j].forms)
		}
		if len(keywords[i].phrase) != len(keywords[j].phrase) {
			return len(keywords[i].phrase) > len(keywords[j].phrase)
		}
		return keywords[i].phrase < keywords[j].phrase
	})
	return keywords
}()

func wordForms(word string) []string {
	forms := []string{word, word + "s", word + "es"}
	if strings.HasSuffix(word, "y") {
		forms = append(forms, strings.TrimSuffix(word, "y")+"ies")
	}
	if strings.HasSuffix(word, "ies") && len(word) > 3 {
		forms = append(forms, strings.TrimSuffix(word, "ies")+"y")
	}
	if strings.HasSuffix(word, "es") && len(word) > 2 {
		forms = append(forms, strings.TrimSuffix(word, "es"))
	}
	if strings.HasSuffix(word, "s") && len(word) > 1 {
		forms = append(forms, strings.TrimSuffix(word, "s"))
	}
	return forms
}

func containsPhrase(tokens []string, forms [][]string) bool {
	for start := 0; start+len(forms) <= len(tokens); start++ {
		matched := true
		for offset, word := range forms {
			if !containsWord(word, tokens[start+offset]) {
				matched = false
				break
			}
		}
		if matched {
			return true
		}
	}
	return false
}

func containsWord(forms []string, token string) bool {
	for _, form := range forms {
		if form == token {
			return true
		}
	}
	return false
}

func tokenize(description string) []string {
	return strings.FieldsFunc(strings.ToLower(description), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	})
}
