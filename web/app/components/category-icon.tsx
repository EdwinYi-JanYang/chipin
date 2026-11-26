import {
  Baby,
  BedDouble,
  Car,
  CarTaxiFront,
  Clapperboard,
  Coffee,
  Dumbbell,
  Fuel,
  Gamepad2,
  Gift,
  GraduationCap,
  HandCoins,
  House,
  type LucideIcon,
  Music,
  PawPrint,
  Plane,
  Plug,
  Receipt,
  Repeat,
  Shield,
  Shirt,
  ShoppingBasket,
  Sofa,
  SprayCan,
  SquareParking,
  Stethoscope,
  Ticket,
  TrainFront,
  Utensils,
  Wifi,
  Wine,
  Wrench,
} from "lucide-react"

import { cn } from "~/lib/utils"

export type CategorySection =
  | "food"
  | "home"
  | "transport"
  | "travel"
  | "life"
  | "entertainment"
  | "other"

export type CategoryId =
  | "dining"
  | "groceries"
  | "drinks"
  | "coffee"
  | "rent"
  | "utilities"
  | "internet"
  | "household"
  | "furniture"
  | "maintenance"
  | "pets"
  | "fuel"
  | "parking"
  | "taxi"
  | "transit"
  | "flights"
  | "car"
  | "lodging"
  | "activities"
  | "medical"
  | "insurance"
  | "clothing"
  | "gifts"
  | "education"
  | "childcare"
  | "subscriptions"
  | "entertainment"
  | "games"
  | "sports"
  | "music"
  | "general"
  | "payment"

export type CategoryDefinition = {
  id: CategoryId
  label: string
  section: CategorySection
  icon: LucideIcon
}

export const CATEGORY_SECTION_LABELS: Record<CategorySection, string> = {
  entertainment: "Entertainment",
  food: "Food & drink",
  home: "Home",
  life: "Life",
  other: "Other",
  transport: "Transport",
  travel: "Travel",
}

export const CATEGORIES: readonly CategoryDefinition[] = [
  { icon: Utensils, id: "dining", label: "Dining", section: "food" },
  {
    icon: ShoppingBasket,
    id: "groceries",
    label: "Groceries",
    section: "food",
  },
  { icon: Wine, id: "drinks", label: "Drinks", section: "food" },
  { icon: Coffee, id: "coffee", label: "Coffee", section: "food" },
  { icon: House, id: "rent", label: "Rent", section: "home" },
  { icon: Plug, id: "utilities", label: "Utilities", section: "home" },
  { icon: Wifi, id: "internet", label: "Internet", section: "home" },
  { icon: SprayCan, id: "household", label: "Household", section: "home" },
  { icon: Sofa, id: "furniture", label: "Furniture", section: "home" },
  { icon: Wrench, id: "maintenance", label: "Maintenance", section: "home" },
  { icon: PawPrint, id: "pets", label: "Pets", section: "home" },
  { icon: Fuel, id: "fuel", label: "Fuel", section: "transport" },
  {
    icon: SquareParking,
    id: "parking",
    label: "Parking",
    section: "transport",
  },
  { icon: CarTaxiFront, id: "taxi", label: "Taxi", section: "transport" },
  { icon: TrainFront, id: "transit", label: "Transit", section: "transport" },
  { icon: Plane, id: "flights", label: "Flights", section: "transport" },
  { icon: Car, id: "car", label: "Car", section: "transport" },
  { icon: BedDouble, id: "lodging", label: "Lodging", section: "travel" },
  { icon: Ticket, id: "activities", label: "Activities", section: "travel" },
  { icon: Stethoscope, id: "medical", label: "Medical", section: "life" },
  { icon: Shield, id: "insurance", label: "Insurance", section: "life" },
  { icon: Shirt, id: "clothing", label: "Clothing", section: "life" },
  { icon: Gift, id: "gifts", label: "Gifts", section: "life" },
  {
    icon: GraduationCap,
    id: "education",
    label: "Education",
    section: "life",
  },
  { icon: Baby, id: "childcare", label: "Childcare", section: "life" },
  {
    icon: Repeat,
    id: "subscriptions",
    label: "Subscriptions",
    section: "life",
  },
  {
    icon: Clapperboard,
    id: "entertainment",
    label: "Entertainment",
    section: "entertainment",
  },
  { icon: Gamepad2, id: "games", label: "Games", section: "entertainment" },
  { icon: Dumbbell, id: "sports", label: "Sports", section: "entertainment" },
  { icon: Music, id: "music", label: "Music", section: "entertainment" },
  { icon: Receipt, id: "general", label: "General", section: "other" },
  { icon: HandCoins, id: "payment", label: "Payment", section: "other" },
]

export const CATEGORY_BY_ID = new Map<string, CategoryDefinition>(
  CATEGORIES.map((category) => [category.id, category])
)

export const categoryDefinition = (id: string): CategoryDefinition =>
  CATEGORY_BY_ID.get(id) ?? CATEGORY_BY_ID.get("general") ?? CATEGORIES[30]

const sectionTintClassName: Record<CategorySection, string> = {
  entertainment: "bg-tint-entertainment text-tint-entertainment-ink",
  food: "bg-tint-food text-tint-food-ink",
  home: "bg-tint-home text-tint-home-ink",
  life: "bg-tint-life text-tint-life-ink",
  other: "bg-tint-other text-tint-other-ink",
  transport: "bg-tint-transport text-tint-transport-ink",
  travel: "bg-tint-travel text-tint-travel-ink",
}

export type CategoryIconProps = {
  category: string
  className?: string
  size?: "sm" | "md"
}

export function CategoryIcon({
  category,
  className,
  size = "md",
}: CategoryIconProps) {
  const definition = categoryDefinition(category)
  const Icon = definition.icon

  return (
    <span
      aria-label={definition.label}
      className={cn(
        "inline-flex shrink-0 items-center justify-center rounded-[9px]",
        size === "md" ? "size-8" : "size-7",
        sectionTintClassName[definition.section],
        className
      )}
      role="img"
    >
      <Icon className={size === "md" ? "size-4" : "size-3.5"} />
    </span>
  )
}
