import { PersonAvatar, type PersonAvatarSize } from "~/components/person-avatar"
import { cn } from "~/lib/utils"

export type AvatarStackPerson = {
  id: string
  name: string
  isPlaceholder?: boolean
}

export type AvatarStackProps = {
  people: AvatarStackPerson[]
  max?: number
  size?: PersonAvatarSize
  className?: string
}

const overflowSizeClassName: Record<PersonAvatarSize, string> = {
  lg: "size-11 text-sm",
  md: "size-8 text-[11px]",
  sm: "size-6 text-[10px]",
}

export function AvatarStack({
  people,
  max = 4,
  size = "md",
  className,
}: AvatarStackProps) {
  if (people.length === 0) {
    return null
  }

  const visible = people.slice(0, max)
  const overflowCount = people.length - visible.length

  return (
    <span className={cn("inline-flex items-center", className)}>
      {visible.map((person, index) => (
        <PersonAvatar
          className={cn(
            "ring-2 ring-background",
            index > 0 && "-ml-2 rounded-full"
          )}
          id={person.id}
          isPlaceholder={person.isPlaceholder}
          key={person.id}
          name={person.name}
          size={size}
        />
      ))}
      {overflowCount > 0 && (
        <span
          className={cn(
            "-ml-2 inline-flex items-center justify-center rounded-full bg-secondary font-medium text-secondary-foreground ring-2 ring-background",
            overflowSizeClassName[size]
          )}
        >
          +{overflowCount}
        </span>
      )}
    </span>
  )
}
