package hello

import "fmt"

type Locale int8

const (
	LocaleEnglish Locale = iota
	LocaleSpanish
	LocaleRussian
)

func Hello(name string, locale Locale) string {
	var (
		emptyName string
		greeting  string
	)

	switch locale {
	case LocaleEnglish:
		emptyName = "World"
		greeting = "Hello"
	case LocaleSpanish:
		emptyName = "Elodie"
		greeting = "Ola"
	case LocaleRussian:
		emptyName = "Мир"
		greeting = "Привет"
	}

	if name == "" {
		name = emptyName
	}

	return fmt.Sprintf("%s, %s!", greeting, name)
}
