package morse

import (
	"strings"
)

var morseCode = map[string]string{
	".-": "A", "-...": "B", "-.-.": "C", "-..": "D", ".": "E",
	"..-.": "F", "--.": "G", "....": "H", "..": "I", ".---": "J",
	"-.-": "K", ".-..": "L", "--": "M", "-.": "N", "---": "O",
	".--.": "P", "--.-": "Q", ".-.": "R", "...": "S", "-": "T",
	"..-": "U", "...-": "V", ".--": "W", "-..-": "X", "-.--": "Y",
	"--..": "Z", "-----": "0", ".----": "1", "..---": "2", "...--": "3",
	"....-": "4", ".....": "5", "-....": "6", "--...": "7", "---..": "8",
	"----.": "9",
}

// Traduz código Morse para texto
func ToText(input string) string {
	input = strings.TrimSpace(input)
	words := strings.Split(input, "   ")
	var result []string
	for _, word := range words {
		letters := strings.Fields(word) // Ignora espaços extras
		var decodedWord string
		for _, l := range letters {
			if val, ok := morseCode[l]; ok {
				decodedWord += val
			} else {
				decodedWord += "?" // Indica caractere desconhecido
			}
		}
		result = append(result, decodedWord)
	}
	return strings.Join(result, " ")
}
