package models

import (
	"regexp"
	"strings"
)

var (
	documentPunctuation = regexp.MustCompile(`[.\-/\s]`)
	cpfDigits           = regexp.MustCompile(`^(\d{3})(\d{3})(\d{3})(\d{2})$`)
	cnpjCharacters      = regexp.MustCompile(`^([0-9A-Z]{2})([0-9A-Z]{3})([0-9A-Z]{3})([0-9A-Z]{4})(\d{2})$`)
)

// FormatDocument is doc written as the documents of its type are kept: a CPF,
// 529.982.247-25; a CNPJ, 12.ABC.345/01DE-35. What is not of the length of
// one, and a document of another type, is doc itself: whether it is valid, the
// validators say.
func FormatDocument(t DocumentType, doc string) string {
	s := documentPunctuation.ReplaceAllString(strings.ToUpper(doc), "")
	switch {
	case t == DocumentCPF && cpfDigits.MatchString(s):
		return cpfDigits.ReplaceAllString(s, "$1.$2.$3-$4")
	case t == DocumentCNPJ && cnpjCharacters.MatchString(s):
		return cnpjCharacters.ReplaceAllString(s, "$1.$2.$3/$4-$5")
	}
	return doc
}
