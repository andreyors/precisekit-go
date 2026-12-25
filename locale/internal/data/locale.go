package data

// Locale is everything the package needs to know about one locale.
type Locale struct {
	Tag     string
	Numbers NumberData
	Dates   DateData
	Zones   ZoneData
}
