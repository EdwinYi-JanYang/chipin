package category

import "testing"

func TestGuess(t *testing.T) {
	t.Parallel()

	cases := []struct {
		description string
		want        ID
	}{
		{"Uber to the airport", Taxi},
		{"Lyft home", Taxi},
		{"Taxi", Taxi},
		{"Airbnb in Lisbon", Lodging},
		{"Hotel Ibis", Lodging},
		{"Hostel bunk bed", Lodging},
		{"Booking.com", Lodging},
		{"Costco run", Groceries},
		{"Weekly groceries", Groceries},
		{"Supermarket", Groceries},
		{"Netflix", Subscriptions},
		{"Spotify", Subscriptions},
		{"Amazon Prime", Subscriptions},
		{"Pizza night", Dining},
		{"Dinner at Lupa", Dining},
		{"Lunch", Dining},
		{"Restaurant", Dining},
		{"Sushi", Dining},
		{"Beer with Sam", Drinks},
		{"Bar tab", Drinks},
		{"Wine", Drinks},
		{"Gas", Fuel},
		{"Petrol", Fuel},
		{"Fuel", Fuel},
		{"Rent", Rent},
		{"Mortgage", Rent},
		{"Hydro", Utilities},
		{"Electricity bill", Utilities},
		{"Water bill", Utilities},
		{"Water bill for March", Utilities},
		{"Gas bill", Utilities},
		{"Phone bill", Internet},
		{"Car insurance", Insurance},
		{"Gym membership", Sports},
		{"Yoga class", Sports},
		{"Movie tickets", Entertainment},
		{"Plane tickets", Flights},
		{"Bus tickets", Transit},
		{"Parking ticket", Parking},
		{"Airport parking", Parking},
		{"Whole Foods", Groceries},
		{"Home Depot", Maintenance},
		{"School supplies", Education},
		{"Trash bags", Household},
		{"Dog food", Pets},
		{"Bed and breakfast", Lodging},
		{"Bar soap", Household},
		{"GROCERIES", Groceries},
		{"Two coffees", Coffee},
		{"Sneakers", Clothing},
		{"Diapers from the pharmacy", Medical},
		{"", General},
		{"Misc", General},
		{"Payment to Bob", General},
		{"Refund", General},
		{"Something odd", General},
	}

	for _, tc := range cases {
		t.Run(tc.description, func(t *testing.T) {
			t.Parallel()

			if got := Guess(tc.description); got != tc.want {
				t.Errorf("Guess(%q) = %q, want %q", tc.description, got, tc.want)
			}
		})
	}
}

func TestGuessKeywordsAreWellFormed(t *testing.T) {
	t.Parallel()

	seen := make(map[string]ID, len(guessKeywords))
	for _, keyword := range guessKeywords {
		if !IsValid(keyword.id) {
			t.Errorf("keyword %q maps to unknown category %q", keyword.phrase, keyword.id)
		}
		if keyword.id == Payment {
			t.Errorf("keyword %q maps to payment, which is never guessed", keyword.phrase)
		}
		if previous, ok := seen[keyword.phrase]; ok {
			t.Errorf("keyword %q maps to both %q and %q", keyword.phrase, previous, keyword.id)
		}
		seen[keyword.phrase] = keyword.id
	}
}

func TestGuessKeywordsCoverEveryCategory(t *testing.T) {
	t.Parallel()

	counts := make(map[ID]int, len(guessKeywordTable))
	for id, phrases := range guessKeywordTable {
		counts[id] += len(phrases)
	}
	for _, kind := range All() {
		if kind.ID == General || kind.ID == Payment {
			continue
		}
		if counts[kind.ID] < 6 {
			t.Errorf("category %q has %d keywords, want at least 6", kind.ID, counts[kind.ID])
		}
	}
}
