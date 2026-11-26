package splitwisecsv

import (
	"strings"

	"github.com/pl3lee/chipin/api/internal/domain/category"
)

// splitwiseCategories maps a Splitwise category label, lowercased, to our category id. The
// labels are Splitwise's own and some of them have no exact ChipIn equivalent: services and
// cleaning and electronics are home costs, taxes fall back to general, and a bicycle counts
// as transit.
var splitwiseCategories = map[string]category.ID{
	"dining out":         category.Dining,
	"groceries":          category.Groceries,
	"liquor":             category.Drinks,
	"rent":               category.Rent,
	"mortgage":           category.Rent,
	"household supplies": category.Household,
	"furniture":          category.Furniture,
	"maintenance":        category.Maintenance,
	"pets":               category.Pets,
	"services":           category.Maintenance,
	"electronics":        category.Household,
	"electricity":        category.Utilities,
	"heat/gas":           category.Utilities,
	"water":              category.Utilities,
	"tv/phone/internet":  category.Internet,
	"trash":              category.Utilities,
	"cleaning":           category.Household,
	"bus/train":          category.Transit,
	"car":                category.Car,
	"gas/fuel":           category.Fuel,
	"parking":            category.Parking,
	"plane":              category.Flights,
	"taxi":               category.Taxi,
	"hotel":              category.Lodging,
	"bicycle":            category.Transit,
	"childcare":          category.Childcare,
	"clothing":           category.Clothing,
	"education":          category.Education,
	"gifts":              category.Gifts,
	"insurance":          category.Insurance,
	"medical expenses":   category.Medical,
	"taxes":              category.General,
	"games":              category.Games,
	"movies":             category.Entertainment,
	"music":              category.Music,
	"sports":             category.Sports,
	"other":              category.General,
	"general":            category.General,
	"payment":            category.Payment,
}

// MapCategory maps a Splitwise category label to a ChipIn category id. Labels are matched
// ignoring case and extra spaces, and an unknown label maps to General.
func MapCategory(splitwiseLabel string) category.ID {
	if id, ok := splitwiseCategories[normalizeLabel(splitwiseLabel)]; ok {
		return id
	}
	return category.General
}

func normalizeLabel(label string) string {
	return strings.Join(strings.Fields(strings.ToLower(label)), " ")
}
