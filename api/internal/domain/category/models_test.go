package category

import (
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestAll(t *testing.T) {
	t.Parallel()

	want := []Category{
		newCategory(Dining, "Dining", SectionFood, "Food & drink", "utensils"),
		newCategory(Groceries, "Groceries", SectionFood, "Food & drink", "shopping-basket"),
		newCategory(Drinks, "Drinks", SectionFood, "Food & drink", "wine"),
		newCategory(Coffee, "Coffee", SectionFood, "Food & drink", "coffee"),
		newCategory(Rent, "Rent", SectionHome, "Home", "house"),
		newCategory(Utilities, "Utilities", SectionHome, "Home", "plug"),
		newCategory(Internet, "Internet", SectionHome, "Home", "wifi"),
		newCategory(Household, "Household", SectionHome, "Home", "spray-can"),
		newCategory(Furniture, "Furniture", SectionHome, "Home", "sofa"),
		newCategory(Maintenance, "Maintenance", SectionHome, "Home", "wrench"),
		newCategory(Pets, "Pets", SectionHome, "Home", "paw-print"),
		newCategory(Fuel, "Fuel", SectionTransport, "Transport", "fuel"),
		newCategory(Parking, "Parking", SectionTransport, "Transport", "square-parking"),
		newCategory(Taxi, "Taxi", SectionTransport, "Transport", "car-taxi-front"),
		newCategory(Transit, "Transit", SectionTransport, "Transport", "train-front"),
		newCategory(Flights, "Flights", SectionTransport, "Transport", "plane"),
		newCategory(Car, "Car", SectionTransport, "Transport", "car"),
		newCategory(Lodging, "Lodging", SectionTravel, "Travel", "bed-double"),
		newCategory(Activities, "Activities", SectionTravel, "Travel", "ticket"),
		newCategory(Medical, "Medical", SectionLife, "Life", "stethoscope"),
		newCategory(Insurance, "Insurance", SectionLife, "Life", "shield"),
		newCategory(Clothing, "Clothing", SectionLife, "Life", "shirt"),
		newCategory(Gifts, "Gifts", SectionLife, "Life", "gift"),
		newCategory(Education, "Education", SectionLife, "Life", "graduation-cap"),
		newCategory(Childcare, "Childcare", SectionLife, "Life", "baby"),
		newCategory(Subscriptions, "Subscriptions", SectionLife, "Life", "repeat"),
		newCategory(Entertainment, "Entertainment", SectionEntertainment, "Entertainment", "clapperboard"),
		newCategory(Games, "Games", SectionEntertainment, "Entertainment", "gamepad-2"),
		newCategory(Sports, "Sports", SectionEntertainment, "Entertainment", "dumbbell"),
		newCategory(Music, "Music", SectionEntertainment, "Entertainment", "music"),
		newCategory(General, "General", SectionOther, "Other", "receipt"),
		newCategory(Payment, "Payment", SectionOther, "Other", "hand-coins"),
	}

	if diff := cmp.Diff(want, All()); diff != "" {
		t.Errorf("All() mismatch (-want +got):\n%s", diff)
	}
}

func TestAllIsUnique(t *testing.T) {
	t.Parallel()

	ids := make(map[ID]struct{}, len(All()))
	icons := make(map[string]ID, len(All()))
	for _, got := range All() {
		if _, ok := ids[got.ID]; ok {
			t.Errorf("duplicate category id %q", got.ID)
			continue
		}
		ids[got.ID] = struct{}{}
		if other, ok := icons[got.Icon]; ok {
			t.Errorf("categories %q and %q share icon %q", other, got.ID, got.Icon)
		}
		icons[got.Icon] = got.ID
	}
}

func TestAllReturnsCopy(t *testing.T) {
	t.Parallel()

	got := All()
	got[0] = Category{ID: "mutated"}

	if All()[0].ID != Dining {
		t.Errorf("All()[0].ID = %q after mutating the returned slice, want %q", All()[0].ID, Dining)
	}
}

func TestByID(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name string
		id   ID
		want Category
		ok   bool
	}{
		{
			name: "known",
			id:   Lodging,
			want: Category{Lodging, "Lodging", SectionTravel, "Travel", "bed-double"},
			ok:   true,
		},
		{
			name: "payment is a category",
			id:   Payment,
			want: Category{Payment, "Payment", SectionOther, "Other", "hand-coins"},
			ok:   true,
		},
		{name: "unknown", id: "vacation", ok: false},
		{name: "wrong case", id: "Lodging", ok: false},
		{name: "empty", id: "", ok: false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got, ok := ByID(tc.id)
			if ok != tc.ok {
				t.Fatalf("ByID(%q) ok = %t, want %t", tc.id, ok, tc.ok)
			}
			if diff := cmp.Diff(tc.want, got); diff != "" {
				t.Errorf("ByID(%q) mismatch (-want +got):\n%s", tc.id, diff)
			}
		})
	}
}

func TestIsValid(t *testing.T) {
	t.Parallel()

	cases := []struct {
		id   ID
		want bool
	}{
		{Dining, true},
		{Payment, true},
		{General, true},
		{"vacation", false},
		{"Dining", false},
		{"", false},
	}

	for _, tc := range cases {
		if got := IsValid(tc.id); got != tc.want {
			t.Errorf("IsValid(%q) = %t, want %t", tc.id, got, tc.want)
		}
	}
}

func TestSectionOf(t *testing.T) {
	t.Parallel()

	cases := []struct {
		id   ID
		want Section
		ok   bool
	}{
		{Dining, SectionFood, true},
		{Pets, SectionHome, true},
		{Flights, SectionTransport, true},
		{Activities, SectionTravel, true},
		{Childcare, SectionLife, true},
		{Music, SectionEntertainment, true},
		{Payment, SectionOther, true},
		{"vacation", "", false},
	}

	for _, tc := range cases {
		got, ok := SectionOf(tc.id)
		if ok != tc.ok {
			t.Fatalf("SectionOf(%q) ok = %t, want %t", tc.id, ok, tc.ok)
		}
		if got != tc.want {
			t.Errorf("SectionOf(%q) = %q, want %q", tc.id, got, tc.want)
		}
	}
}

func TestSectionLabel(t *testing.T) {
	t.Parallel()

	cases := []struct {
		section Section
		want    string
	}{
		{SectionFood, "Food & drink"},
		{SectionHome, "Home"},
		{SectionTransport, "Transport"},
		{SectionTravel, "Travel"},
		{SectionLife, "Life"},
		{SectionEntertainment, "Entertainment"},
		{SectionOther, "Other"},
		{"", ""},
		{"nope", ""},
	}

	for _, tc := range cases {
		if got := SectionLabel(tc.section); got != tc.want {
			t.Errorf("SectionLabel(%q) = %q, want %q", tc.section, got, tc.want)
		}
	}
}

func newCategory(id ID, label string, section Section, sectionLabel, icon string) Category {
	return Category{ID: id, Label: label, Section: section, SectionLabel: sectionLabel, Icon: icon}
}
