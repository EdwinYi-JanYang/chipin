package splitwisecsv

import (
	"testing"

	"github.com/pl3lee/chipin/api/internal/domain/category"
)

func TestMapCategory(t *testing.T) {
	t.Parallel()

	cases := []struct {
		label string
		want  category.ID
	}{
		{"Dining out", category.Dining},
		{"Groceries", category.Groceries},
		{"Liquor", category.Drinks},
		{"Rent", category.Rent},
		{"Mortgage", category.Rent},
		{"Household supplies", category.Household},
		{"Furniture", category.Furniture},
		{"Maintenance", category.Maintenance},
		{"Pets", category.Pets},
		{"Services", category.Maintenance},
		{"Electronics", category.Household},
		{"Electricity", category.Utilities},
		{"Heat/gas", category.Utilities},
		{"Water", category.Utilities},
		{"TV/Phone/Internet", category.Internet},
		{"Trash", category.Utilities},
		{"Cleaning", category.Household},
		{"Bus/train", category.Transit},
		{"Car", category.Car},
		{"Gas/fuel", category.Fuel},
		{"Parking", category.Parking},
		{"Plane", category.Flights},
		{"Taxi", category.Taxi},
		{"Hotel", category.Lodging},
		{"Bicycle", category.Transit},
		{"Childcare", category.Childcare},
		{"Clothing", category.Clothing},
		{"Education", category.Education},
		{"Gifts", category.Gifts},
		{"Insurance", category.Insurance},
		{"Medical expenses", category.Medical},
		{"Taxes", category.General},
		{"Games", category.Games},
		{"Movies", category.Entertainment},
		{"Music", category.Music},
		{"Sports", category.Sports},
		{"Other", category.General},
		{"General", category.General},
		{"Payment", category.Payment},
		{"  heat/GAS  ", category.Utilities},
		{"", category.General},
		{"Vacation", category.General},
		{"Dining", category.General},
	}

	for _, tc := range cases {
		t.Run(tc.label, func(t *testing.T) {
			t.Parallel()

			if got := MapCategory(tc.label); got != tc.want {
				t.Errorf("MapCategory(%q) = %q, want %q", tc.label, got, tc.want)
			}
		})
	}
}

func TestMapCategoryValuesAreValid(t *testing.T) {
	t.Parallel()

	for label, id := range splitwiseCategories {
		if !category.IsValid(id) {
			t.Errorf("label %q maps to unknown category %q", label, id)
		}
	}
}
