package models

import "time"

// Zodiac wip
type Zodiac struct {
	date        time.Time
	Animal      string
	Element     string
	IsMasculine bool
	Color       string
}

func NewZodiac(date time.Time) *Zodiac {
	adjustedYear := date.Year() - getLunarYearOffset(date)
	return &Zodiac{
		date:        date,
		Animal:      getAnimal(adjustedYear),
		Element:     getElement(adjustedYear),
		Color:       getColor(adjustedYear),
		IsMasculine: isMasculine(adjustedYear),
	}
}

func (z *Zodiac) GetDate() time.Time {
	return z.date
}

// getTsagaanSarDate returns the Mongolian Lunar New Year date.
// TODO: wip
func getTsagaanSarDate(date time.Time) time.Time {
	return date
}

var mongolianEpochYear = 1747
var mongolianEpochMonth = 3

var colors = [5]string{"blue", "red", "yellow", "white", "black"}

var elements = [5]string{"wood", "fire", "earth", "iron", "water"}

var animals = [12]string{
	"mouse",
	"cattle",
	"tiger",
	"rabbit",
	"dragon",
	"snake",
	"horse",
	"sheep",
	"monkey",
	"chicken",
	"dog",
	"pig",
}

// mod simple modulo operation, returns always positive remainder
func mod(a, b int) int {
	remainder := a % b
	if remainder < 0 {
		remainder += b
	}

	return remainder
}

// IsMasculine calculates the year polarity
// Even numbers are mascuine, odd are female.
func isMasculine(year int) bool {
	if mod(year, 2) == 0 {
		return true
	}

	return false
}

// getLunarYearOffset returns the offset that has to be substracted
// from year to find element, animal, and color etc.
func getLunarYearOffset(date time.Time) int {
	tsagaanSar := getTsagaanSarDate(date)
	// Check if date is before Mongolian Lunar New Year
	if date.YearDay() < tsagaanSar.YearDay() {
		// date belongs to the year before thus return 4
		return 4
	}

	return 3
}

func getAnimal(adjustedYear int) string {
	index := mod(adjustedYear, 12)

	return animals[index]
}

func getElement(adjustedYear int) string {
	index := mod(adjustedYear, 10) / 2

	return elements[index]
}

func getColor(adjustedYear int) string {
	index := mod(adjustedYear, 10)

	return colors[index]
}
