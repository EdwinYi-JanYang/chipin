package category

import "slices"

// ID identifies one category of the fixed list.
type ID string

// Section is the group a category is listed under in the picker.
type Section string

const (
	SectionFood          Section = "food"
	SectionHome          Section = "home"
	SectionTransport     Section = "transport"
	SectionTravel        Section = "travel"
	SectionLife          Section = "life"
	SectionEntertainment Section = "entertainment"
	SectionOther         Section = "other"
)

const (
	Dining        ID = "dining"
	Groceries     ID = "groceries"
	Drinks        ID = "drinks"
	Coffee        ID = "coffee"
	Rent          ID = "rent"
	Utilities     ID = "utilities"
	Internet      ID = "internet"
	Household     ID = "household"
	Furniture     ID = "furniture"
	Maintenance   ID = "maintenance"
	Pets          ID = "pets"
	Fuel          ID = "fuel"
	Parking       ID = "parking"
	Taxi          ID = "taxi"
	Transit       ID = "transit"
	Flights       ID = "flights"
	Car           ID = "car"
	Lodging       ID = "lodging"
	Activities    ID = "activities"
	Medical       ID = "medical"
	Insurance     ID = "insurance"
	Clothing      ID = "clothing"
	Gifts         ID = "gifts"
	Education     ID = "education"
	Childcare     ID = "childcare"
	Subscriptions ID = "subscriptions"
	Entertainment ID = "entertainment"
	Games         ID = "games"
	Sports        ID = "sports"
	Music         ID = "music"
	General       ID = "general"
	Payment       ID = "payment"
)

// Category is one entry of the fixed category list. Icon is a lucide icon name.
type Category struct {
	ID           ID
	Label        string
	Section      Section
	SectionLabel string
	Icon         string
}

var all = func() []Category {
	entries := []struct {
		id      ID
		label   string
		section Section
		icon    string
	}{
		{Dining, "Dining", SectionFood, "utensils"},
		{Groceries, "Groceries", SectionFood, "shopping-basket"},
		{Drinks, "Drinks", SectionFood, "wine"},
		{Coffee, "Coffee", SectionFood, "coffee"},
		{Rent, "Rent", SectionHome, "house"},
		{Utilities, "Utilities", SectionHome, "plug"},
		{Internet, "Internet", SectionHome, "wifi"},
		{Household, "Household", SectionHome, "spray-can"},
		{Furniture, "Furniture", SectionHome, "sofa"},
		{Maintenance, "Maintenance", SectionHome, "wrench"},
		{Pets, "Pets", SectionHome, "paw-print"},
		{Fuel, "Fuel", SectionTransport, "fuel"},
		{Parking, "Parking", SectionTransport, "square-parking"},
		{Taxi, "Taxi", SectionTransport, "car-taxi-front"},
		{Transit, "Transit", SectionTransport, "train-front"},
		{Flights, "Flights", SectionTransport, "plane"},
		{Car, "Car", SectionTransport, "car"},
		{Lodging, "Lodging", SectionTravel, "bed-double"},
		{Activities, "Activities", SectionTravel, "ticket"},
		{Medical, "Medical", SectionLife, "stethoscope"},
		{Insurance, "Insurance", SectionLife, "shield"},
		{Clothing, "Clothing", SectionLife, "shirt"},
		{Gifts, "Gifts", SectionLife, "gift"},
		{Education, "Education", SectionLife, "graduation-cap"},
		{Childcare, "Childcare", SectionLife, "baby"},
		{Subscriptions, "Subscriptions", SectionLife, "repeat"},
		{Entertainment, "Entertainment", SectionEntertainment, "clapperboard"},
		{Games, "Games", SectionEntertainment, "gamepad-2"},
		{Sports, "Sports", SectionEntertainment, "dumbbell"},
		{Music, "Music", SectionEntertainment, "music"},
		{General, "General", SectionOther, "receipt"},
		{Payment, "Payment", SectionOther, "hand-coins"},
	}

	categories := make([]Category, 0, len(entries))
	for _, entry := range entries {
		categories = append(categories, Category{
			ID:           entry.id,
			Label:        entry.label,
			Section:      entry.section,
			SectionLabel: SectionLabel(entry.section),
			Icon:         entry.icon,
		})
	}
	return categories
}()

var byID = func() map[ID]Category {
	index := make(map[ID]Category, len(all))
	for _, category := range all {
		index[category.ID] = category
	}
	return index
}()

// All returns a copy of the fixed category list in spec order.
func All() []Category {
	return slices.Clone(all)
}

// ByID returns the category with that id.
func ByID(id ID) (Category, bool) {
	category, ok := byID[id]
	return category, ok
}

// IsValid reports whether id is one of the fixed categories.
func IsValid(id ID) bool {
	_, ok := byID[id]
	return ok
}

// SectionOf returns the section a category id belongs to.
func SectionOf(id ID) (Section, bool) {
	category, ok := byID[id]
	if !ok {
		return "", false
	}
	return category.Section, true
}

// SectionLabel returns the human label of a section, or "" for an unknown section.
func SectionLabel(section Section) string {
	switch section {
	case SectionFood:
		return "Food & drink"
	case SectionHome:
		return "Home"
	case SectionTransport:
		return "Transport"
	case SectionTravel:
		return "Travel"
	case SectionLife:
		return "Life"
	case SectionEntertainment:
		return "Entertainment"
	case SectionOther:
		return "Other"
	default:
		return ""
	}
}
