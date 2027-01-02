package models

import (
	validators "github.com/go-rvq/rvq/admin/packages/validators/models"
	"github.com/go-rvq/rvq/thirdpart/gorm/datatypes"
	"gorm.io/gorm"
)

// Document-validator names, looked up in the validators registry.
const (
	CPFValidatorName  = "cpf"
	CNPJValidatorName = "cnpj"
)

// cpfAlgorithm validates a Brazilian CPF (11 digits, two check digits): a GAD
// module (validators/models: the contract) — its mask, its normalize (the
// digits alone) and its validation, which throws a message key for the engine to
// translate to the user's language: "cpf_format", it is not written by the
// mask; "cpf", it is not a CPF.
const cpfAlgorithm = `export mask = "###.###.###-##"

// Whether value is written as the mask: a document with no punctuation, or
// with another, is not accepted.
const formatted = func(value) {
    if len(value) != len(mask) {
        return false
    }

    for i, m in mask {
        c := value[i]

        if m == '#' ? (c < '0' || c > '9') : c != m {
            return false
        }
    }

    return true
}

// The digits alone: what is checked, and what two CPFs are compared by. The
// value is kept as it is written, with its punctuation.
export normalize(value) {
    out := ""

    for _, c in value {
        if !(c in ['.', '-', ' ']) {
            out += str(c)
        }
    }

    return out
}

export validation(value) {
    if !formatted(value) {
        throw error("cpf_format")
    }

    digits := []

    for _, c in normalize(value) {
        digits += int(c) - int('0')
    }

    // Reject sequences of a single repeated digit (e.g. 111.111.111-11), which
    // pass the check-digit math but are not valid CPFs.
    allEqual := true

    for i := 1; i < 11; i++ {
        if digits[i] != digits[0] {
            allEqual = false

            break
        }
    }

    if allEqual {
        throw error("cpf")
    }

    // Two check digits. For n in {9, 10}: sum digits[0..n) weighted by (n+1-i),
    // the check digit is (sum*10 % 11) % 10 and must equal digits[n].
    for _, n in [9, 10] {
        sum := 0

        for i := 0; i < n; i++ {
            sum += digits[i] * (n + 1 - i)
        }

        if (sum * 10) % 11 % 10 != digits[n] {
            throw error("cpf")
        }
    }

    return nil
}
`

// cnpjAlgorithm validates a Brazilian CNPJ: 12 digits or letters — the
// alphanumeric CNPJ, given since July 2026 — and two check digits. Same
// contract as cpfAlgorithm; its keys are "cnpj_format" and "cnpj".
const cnpjAlgorithm = `export mask = "**.***.***/****-##"

// Whether value is written as the mask: a document with no punctuation, or
// with another, is not accepted.
const formatted = func(value) {
    if len(value) != len(mask) {
        return false
    }

    for i, m in mask {
        c := value[i]

        if m == '#' {
            if c < '0' || c > '9' {
                return false
            }
        } else if m == '*' {
            if !((c >= '0' && c <= '9') || (c >= 'A' && c <= 'Z') || (c >= 'a' && c <= 'z')) {
                return false
            }
        } else if c != m {
            return false
        }
    }

    return true
}

// The digits and the letters alone, in upper case: what is checked, and what
// two CNPJs are compared by. The value is kept as it is written, with its
// punctuation.
export normalize(value) {
    out := ""

    for _, c in value {
        if c >= 'a' && c <= 'z' {
            c = char(int(c) - 32)
        }

        if !(c in ['.', '/', '-', ' ']) {
            out += str(c)
        }
    }

    return out
}

export validation(value) {
    if !formatted(value) {
        throw error("cnpj_format")
    }

    // Each character is worth its code less the one of '0': a digit itself, 'A'
    // 17, 'B' 18… The check digits are digits.
    values := []

    for _, c in normalize(value) {
        values += int(c) - int('0')
    }

    // Reject a single repeated digit.
    allEqual := true

    for i := 1; i < 14; i++ {
        if values[i] != values[0] {
            allEqual = false

            break
        }
    }

    if allEqual {
        throw error("cnpj")
    }

    // Two check digits, using the standard weight window. For n in {12, 13}: sum
    // values[0..n) times the trailing n weights; dv = 11 - (sum % 11), clamped to
    // 0 when sum % 11 < 2, and must equal values[n].
    weights := [6, 5, 4, 3, 2, 9, 8, 7, 6, 5, 4, 3, 2]

    for _, n in [12, 13] {
        sum := 0

        for i := 0; i < n; i++ {
            sum += values[i] * weights[len(weights) - n + i]
        }

        dv := sum % 11

        if dv < 2 {
            dv = 0
        } else {
            dv = 11 - dv
        }

        if dv != values[n] {
            throw error("cnpj")
        }
    }

    return nil
}
`

const cpfDoc = "# CPF\n\n" +
	"Validates a Brazilian **CPF** (Cadastro de Pessoas Físicas).\n\n" +
	"- `mask`: `###.###.###-##`. The value must be **written by it** — `529.982.247-25`, never `52998224725` —, and is kept so.\n" +
	"- `normalize`: the digits alone, what is checked.\n" +
	"- Rejects sequences of a single repeated digit (e.g. `111.111.111-11`).\n" +
	"- Verifies the **two check digits**: for `n` in {9,10}, `dv = (sum*10 % 11) % 10` " +
	"where `sum` weights `digits[0..n)` by `n+1-i`.\n\n" +
	"`validation` throws the message key `cpf_format` when it is not written by the mask, `cpf` when it is not a CPF."

const cnpjDoc = "# CNPJ\n\n" +
	"Validates a Brazilian **CNPJ** (Cadastro Nacional da Pessoa Jurídica), " +
	"the numeric and the **alphanumeric** one (given since July 2026).\n\n" +
	"- `mask`: `**.***.***/****-##`, 12 digits or letters and 2 check digits. The value must be **written by it** — " +
	"`12.ABC.345/01DE-35`, never `12ABC34501DE35` —, and is kept so.\n" +
	"- `normalize`: the digits and the letters alone, in upper case, what is checked.\n" +
	"- Rejects a single repeated digit.\n" +
	"- A character is worth its ASCII code less 48: `0`–`9` themselves, `A` 17 … `Z` 42.\n" +
	"- Verifies the **two check digits** with the standard weight window `[6,5,4,3,2,9,8,7,6,5,4,3,2]`; " +
	"`dv = 11 - (sum % 11)`, clamped to 0 when `sum % 11 < 2`.\n\n" +
	"`validation` throws the message key `cnpj_format` when it is not written by the mask, `cnpj` when it is not a CNPJ."

// DocumentValidators returns the CPF and CNPJ validator registrations (their
// GAD algorithm, documentation and per-language messages). The application seeds
// them so they are editable in the validators admin and used to validate person
// documents (see SeedDocumentValidators).
func DocumentValidators() []*validators.Validator {
	return []*validators.Validator{
		{
			Name:         CPFValidatorName,
			Description:  "Brazilian CPF (individual taxpayer registry)",
			DefaultLang:  "pt-BR",
			InitialValue: cpfAlgorithm,
			InitialDoc:   cpfDoc,
			InitialMessages: datatypes.NullJSONMap{
				"pt-BR": map[string]interface{}{"cpf": "CPF inválido.", "cpf_format": "Escreva o CPF no formato 000.000.000-00."},
				"en-US": map[string]interface{}{"cpf": "Invalid CPF.", "cpf_format": "Write the CPF in the format 000.000.000-00."},
			},
		},
		{
			Name:         CNPJValidatorName,
			Description:  "Brazilian CNPJ (company taxpayer registry)",
			DefaultLang:  "pt-BR",
			InitialValue: cnpjAlgorithm,
			InitialDoc:   cnpjDoc,
			InitialMessages: datatypes.NullJSONMap{
				"pt-BR": map[string]interface{}{"cnpj": "CNPJ inválido.", "cnpj_format": "Escreva o CNPJ no formato 00.000.000/0000-00."},
				"en-US": map[string]interface{}{"cnpj": "Invalid CNPJ.", "cnpj_format": "Write the CNPJ in the format 00.000.000/0000-00."},
			},
		},
	}
}

// SeedDocumentValidators migrates the validators table and (re)registers the CPF
// and CNPJ validators, preserving any user overrides (see validators.Seed).
func SeedDocumentValidators(db *gorm.DB) error {
	if err := validators.AutoMigrate(db); err != nil {
		return err
	}
	for _, v := range DocumentValidators() {
		if err := validators.Seed(db, v); err != nil {
			return err
		}
	}
	return nil
}

// ValidatorNameForDocumentType returns the validator name for a document type,
// or "" when the type has no document validation (Other).
func ValidatorNameForDocumentType(t DocumentType) string {
	switch t {
	case DocumentCPF:
		return CPFValidatorName
	case DocumentCNPJ:
		return CNPJValidatorName
	}
	return ""
}
